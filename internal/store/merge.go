package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"github.com/FlexEbat/Netscribe/internal/model"
)

// MergeDevices makes the device id part of the device intoID and removes it (slice 49).
// Everything happens in one transaction: the services, interfaces, links, containers, the
// history, the tags and the fields move to the target; what the target leaves empty is
// filled from the device that disappears; and its MAC and addresses are kept as aliases,
// so a scan that meets them finds the target. There is no undo.
//
// Both versions must be the current ones (ErrVersionConflict). A device cannot be merged
// into itself (ErrMergeSelf), into a device that does not exist (ErrMergeTarget) or into
// one that hosts containers (ErrMergeHost); the device id itself must exist (ErrNotFound).
// More tags or fields together than a device may have is ErrTooManyTags or
// ErrTooManyFields, and nothing is changed.
func (s *Store) MergeDevices(ctx context.Context, id, intoID, version, intoVersion, userID int64) (model.Device, error) {
	if id == intoID {
		return model.Device{}, model.ErrMergeSelf
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Device{}, fmt.Errorf("merge devices: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // after Commit this is a no-op
	q := s.q.WithTx(tx)

	src, err := q.GetDeviceByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Device{}, ErrNotFound
	}
	if err != nil {
		return model.Device{}, fmt.Errorf("merge devices: %w", err)
	}
	dst, err := q.GetDeviceByID(ctx, intoID)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Device{}, model.ErrMergeTarget
	}
	if err != nil {
		return model.Device{}, fmt.Errorf("merge devices: %w", err)
	}
	if src.Version != version || dst.Version != intoVersion {
		return model.Device{}, ErrVersionConflict
	}
	var hosted int64
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM containers WHERE device_id = ?`, intoID).Scan(&hosted); err != nil {
		return model.Device{}, fmt.Errorf("merge devices: %w", err)
	}
	if hosted > 0 {
		return model.Device{}, model.ErrMergeHost
	}

	// The tags and the fields of both, the target's first.
	srcTags, err := q.ListDeviceTags(ctx, id)
	if err != nil {
		return model.Device{}, fmt.Errorf("merge devices: %w", err)
	}
	dstTags, err := q.ListDeviceTags(ctx, intoID)
	if err != nil {
		return model.Device{}, fmt.Errorf("merge devices: %w", err)
	}
	tags := mergeTags(dstTags, srcTags)
	if len(tags) > model.MaxTags {
		return model.Device{}, model.ErrTooManyTags
	}
	srcFields, err := q.ListDeviceFields(ctx, id)
	if err != nil {
		return model.Device{}, fmt.Errorf("merge devices: %w", err)
	}
	dstFields, err := q.ListDeviceFields(ctx, intoID)
	if err != nil {
		return model.Device{}, fmt.Errorf("merge devices: %w", err)
	}
	fields := make([]model.DeviceField, 0, len(dstFields)+len(srcFields))
	seen := map[string]bool{}
	for _, f := range dstFields {
		fields = append(fields, model.DeviceField{Name: f.Name, Value: f.Value})
		seen[f.Name] = true
	}
	for _, f := range srcFields {
		if !seen[f.Name] {
			fields = append(fields, model.DeviceField{Name: f.Name, Value: f.Value})
		}
	}
	if len(fields) > model.MaxFields {
		return model.Device{}, model.ErrTooManyFields
	}

	// What the target will be called on the network afterwards, and what it was told about.
	mac, ip, ip6 := firstNonEmpty(dst.Mac, src.Mac), firstNonEmpty(dst.Ip, src.Ip), firstNonEmpty(dst.Ip6, src.Ip6)
	first, last := dst.FirstSeenAt, dst.LastSeenAt
	if a, errA := parseTime(src.FirstSeenAt); errA == nil {
		if b, errB := parseTime(dst.FirstSeenAt); errB != nil || a.Before(b) {
			first = src.FirstSeenAt
		}
	}
	if a, errA := parseTime(src.LastSeenAt); errA == nil {
		if b, errB := parseTime(dst.LastSeenAt); errB != nil || a.After(b) {
			last = src.LastSeenAt
		}
	}
	kind, locked, score, reasons := dst.Kind, dst.KindLocked, dst.KindScore, dst.KindReasons
	if dst.Kind == string(model.KindUnknown) && src.Kind != string(model.KindUnknown) {
		kind, locked, score, reasons = src.Kind, src.KindLocked, src.KindScore, src.KindReasons
	}
	group := dst.GroupID
	if !group.Valid {
		group = src.GroupID
	}
	x, y := dst.X, dst.Y
	if !x.Valid || !y.Valid {
		x, y = src.X, src.Y
	}

	// The aliases: what the device that disappears was called, and what it had taken over.
	for _, v := range []string{src.Mac, src.Ip, src.Ip6} {
		if v == "" || v == mac || v == ip || v == ip6 {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO device_aliases (value, device_id) VALUES (?, ?)
			 ON CONFLICT(value) DO UPDATE SET device_id = excluded.device_id`, v, intoID); err != nil {
			return model.Device{}, fmt.Errorf("merge devices: aliases: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE device_aliases SET device_id = ? WHERE device_id = ?`, intoID, id); err != nil {
		return model.Device{}, fmt.Errorf("merge devices: aliases: %w", err)
	}

	// What hangs on the device. A row the target already has is left where it is and goes
	// with the device that disappears.
	for _, move := range []struct{ table, query string }{
		{"interfaces", `UPDATE OR IGNORE interfaces SET device_id = ? WHERE device_id = ?`},
		{"services", `UPDATE OR IGNORE services SET device_id = ? WHERE device_id = ?`},
		{"device_presence", `UPDATE OR IGNORE device_presence SET device_id = ? WHERE device_id = ?`},
		{"containers", `UPDATE containers SET device_id = ? WHERE device_id = ?`},
	} {
		if _, err := tx.ExecContext(ctx, move.query, intoID, id); err != nil {
			return model.Device{}, fmt.Errorf("merge devices: %s: %w", move.table, err)
		}
	}
	if err := moveLinks(ctx, tx, id, intoID); err != nil {
		return model.Device{}, err
	}

	// The device goes first, so that its MAC and addresses are free for the target.
	if n, err := q.DeleteDevice(ctx, id); err != nil {
		return model.Device{}, fmt.Errorf("merge devices: %w", err)
	} else if n == 0 {
		return model.Device{}, ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `UPDATE devices SET
			mac = ?, ip = ?, ip6 = ?, hostname = ?, vendor = ?, kind = ?, kind_locked = ?, kind_score = ?, kind_reasons = ?,
			description = ?, os_guess = ?, label = ?, notes = ?, owner = ?, location = ?, serial = ?, warranty_until = ?,
			group_id = ?, first_seen_at = ?, last_seen_at = ?, x = ?, y = ?, version = version + 1, updated_by = ?
		WHERE id = ?`,
		mac, ip, ip6, firstNonEmpty(dst.Hostname, src.Hostname), firstNonEmpty(dst.Vendor, src.Vendor), kind, locked, score, reasons,
		firstNonEmpty(dst.Description, src.Description), firstNonEmpty(dst.OsGuess, src.OsGuess),
		firstNonEmpty(dst.Label, src.Label), firstNonEmpty(dst.Notes, src.Notes), firstNonEmpty(dst.Owner, src.Owner),
		firstNonEmpty(dst.Location, src.Location), firstNonEmpty(dst.Serial, src.Serial),
		firstNonEmpty(dst.WarrantyUntil, src.WarrantyUntil),
		group, first, last, x, y, sql.NullInt64{Int64: userID, Valid: userID > 0}, intoID); err != nil {
		return model.Device{}, fmt.Errorf("merge devices: %w", err)
	}
	if err := replaceTags(ctx, q, intoID, tags); err != nil {
		return model.Device{}, err
	}
	if err := replaceFields(ctx, q, intoID, fields); err != nil {
		return model.Device{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.Device{}, fmt.Errorf("merge devices: %w", err)
	}
	return s.GetDevice(ctx, intoID)
}

// mergeTags is the tags of both lists once each, in order.
func mergeTags(a, b []string) []string {
	set := map[string]bool{}
	var out []string
	for _, t := range append(append([]string{}, a...), b...) {
		if !set[t] {
			set[t] = true
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}

// moveLinks points the links of the device id at the device intoID. A link between the two
// disappears with the device, and a link the target already has is not made twice. The
// ends of a link are kept in id order.
func moveLinks(ctx context.Context, tx *sql.Tx, id, intoID int64) error {
	type link struct {
		id           int64
		a, b         int64
		aPort, bPort string
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, a_device_id, a_port, b_device_id, b_port FROM links WHERE a_device_id = ? OR b_device_id = ?`, id, id)
	if err != nil {
		return fmt.Errorf("merge devices: links: %w", err)
	}
	var links []link
	for rows.Next() {
		var l link
		if err := rows.Scan(&l.id, &l.a, &l.aPort, &l.b, &l.bPort); err != nil {
			_ = rows.Close()
			return fmt.Errorf("merge devices: links: %w", err)
		}
		links = append(links, l)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("merge devices: links: %w", err)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("merge devices: links: %w", err)
	}
	for _, l := range links {
		other, otherPort, myPort := l.b, l.bPort, l.aPort
		if l.b == id {
			other, otherPort, myPort = l.a, l.aPort, l.bPort
		}
		if other == intoID {
			continue
		}
		a, aPort, b, bPort := intoID, myPort, other, otherPort
		if other < intoID {
			a, aPort, b, bPort = other, otherPort, intoID, myPort
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE OR IGNORE links SET a_device_id = ?, a_port = ?, b_device_id = ?, b_port = ? WHERE id = ?`,
			a, aPort, b, bPort, l.id); err != nil {
			return fmt.Errorf("merge devices: links: %w", err)
		}
	}
	return nil
}
