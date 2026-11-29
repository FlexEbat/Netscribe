package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/FlexEbat/Netscribe/internal/model"
	dbgen "github.com/FlexEbat/Netscribe/internal/store/db"
)

// CreateDevice stores a device a person added. A MAC or an IP that another record
// already uses is ErrConflict. A kind given by the person is locked against scans.
func (s *Store) CreateDevice(ctx context.Context, in model.ManualDevice, userID int64) (model.Device, error) {
	row, err := s.createManual(ctx, s.q, in, nil, userID)
	if err != nil {
		return model.Device{}, err
	}
	d, err := toDevice(row)
	if err != nil {
		return model.Device{}, err
	}
	d, err = s.withGroup(ctx, d)
	if err != nil {
		return model.Device{}, err
	}
	return s.withDetails(ctx, d)
}

// createManual inserts one manual device through q, which may belong to a transaction.
func (s *Store) createManual(ctx context.Context, q *dbgen.Queries, in model.ManualDevice, group *int64, userID int64) (dbgen.Device, error) {
	kind := in.Kind
	locked := kind != "" && kind != model.KindUnknown
	if kind == "" {
		kind = model.KindUnknown
	}
	mac, ip := strings.ToLower(strings.TrimSpace(in.MAC)), strings.TrimSpace(in.IP)
	ip6 := normalizeIP6(in.IP6)
	if mac == "" && ip != "" {
		// An address that a discovered device already uses is that device, not a new one.
		if _, err := q.GetDeviceByIP(ctx, ip); err == nil {
			return dbgen.Device{}, ErrConflict
		} else if !errors.Is(err, sql.ErrNoRows) {
			return dbgen.Device{}, fmt.Errorf("create device: %w", err)
		}
	}
	if ip6 != "" {
		// An address another device already carries is that device, not a new one.
		if _, err := q.GetDeviceByIP6(ctx, ip6); err == nil {
			return dbgen.Device{}, ErrConflict
		} else if !errors.Is(err, sql.ErrNoRows) {
			return dbgen.Device{}, fmt.Errorf("create device: %w", err)
		}
	}
	ts := formatTime(s.now())
	row, err := q.InsertManualDevice(ctx, dbgen.InsertManualDeviceParams{
		Mac:         mac,
		Ip:          ip,
		Ip6:         ip6,
		Hostname:    cleanText(in.Hostname),
		Kind:        string(kind),
		Label:       in.Label,
		Notes:       in.Notes,
		KindLocked:  boolToInt(locked),
		UpdatedBy:   sql.NullInt64{Int64: userID, Valid: userID > 0},
		FirstSeenAt: ts,
		LastSeenAt:  ts,
		GroupID:     groupArg(group),

		Owner:         in.Details.Owner,
		Location:      in.Details.Location,
		Serial:        in.Details.Serial,
		WarrantyUntil: in.Details.WarrantyUntil,
	})
	if isUniqueViolation(err) {
		return dbgen.Device{}, ErrConflict
	}
	if err != nil {
		return dbgen.Device{}, fmt.Errorf("create device: %w", err)
	}
	if err := replaceTags(ctx, q, row.ID, in.Details.Tags); err != nil {
		return dbgen.Device{}, err
	}
	if err := replaceFields(ctx, q, row.ID, in.Details.Fields); err != nil {
		return dbgen.Device{}, err
	}
	return row, nil
}

// UpdateDevice applies an edit if the editor saw the current version. A stale version is
// ErrVersionConflict and changes nothing, tags and fields included.
func (s *Store) UpdateDevice(ctx context.Context, id int64, e model.DeviceEdit, userID int64) (model.Device, error) {
	cur, err := s.GetDevice(ctx, id)
	if err != nil {
		return model.Device{}, err
	}
	label, notes, kind, locked, trusted := cur.Label, cur.Notes, cur.Kind, cur.KindLocked, cur.Trusted
	owner, location, serial, warranty := cur.Owner, cur.Location, cur.Serial, cur.WarrantyUntil
	group := cur.GroupID
	if e.GroupID != nil {
		group = nil
		if *e.GroupID != 0 {
			if _, err := s.q.GetGroup(ctx, *e.GroupID); errors.Is(err, sql.ErrNoRows) {
				return model.Device{}, ErrNoSuchGroup
			} else if err != nil {
				return model.Device{}, fmt.Errorf("update device: %w", err)
			}
			group = e.GroupID
		}
	}
	if e.Trusted != nil {
		trusted = *e.Trusted
	}
	if e.Label != nil {
		label = *e.Label
	}
	if e.Notes != nil {
		notes = *e.Notes
	}
	if e.Owner != nil {
		owner = *e.Owner
	}
	if e.Location != nil {
		location = *e.Location
	}
	if e.Serial != nil {
		serial = *e.Serial
	}
	if e.WarrantyUntil != nil {
		warranty = *e.WarrantyUntil
	}
	if e.Kind != nil {
		if *e.Kind == "" {
			locked = false
		} else {
			kind, locked = *e.Kind, true
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Device{}, fmt.Errorf("update device: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // after Commit this is a no-op
	q := s.q.WithTx(tx)
	n, err := q.UpdateDeviceEdit(ctx, dbgen.UpdateDeviceEditParams{
		Label:         label,
		Notes:         notes,
		Kind:          string(kind),
		KindLocked:    boolToInt(locked),
		Trusted:       boolToInt(trusted),
		GroupID:       groupArg(group),
		Owner:         owner,
		Location:      location,
		Serial:        serial,
		WarrantyUntil: warranty,
		UpdatedBy:     sql.NullInt64{Int64: userID, Valid: userID > 0},
		ID:            id,
		Version:       e.Version,
	})
	if err != nil {
		return model.Device{}, fmt.Errorf("update device: %w", err)
	}
	if n == 0 {
		// Nothing was written. Give the connection back before reading: the in-memory
		// database has exactly one, and GetDevice would wait for it for ever.
		if err := tx.Rollback(); err != nil {
			return model.Device{}, fmt.Errorf("update device: %w", err)
		}
		// The row is there (it was read above), so the version is what did not match.
		if _, err := s.GetDevice(ctx, id); err != nil {
			return model.Device{}, err
		}
		return model.Device{}, ErrVersionConflict
	}
	if e.Tags != nil {
		if err := replaceTags(ctx, q, id, *e.Tags); err != nil {
			return model.Device{}, err
		}
	}
	if e.Fields != nil {
		if err := replaceFields(ctx, q, id, *e.Fields); err != nil {
			return model.Device{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return model.Device{}, fmt.Errorf("update device: %w", err)
	}
	return s.GetDevice(ctx, id)
}

// DeleteDevice removes a device. Its links go with it.
func (s *Store) DeleteDevice(ctx context.Context, id int64) error {
	n, err := s.q.DeleteDevice(ctx, id)
	if err != nil {
		return fmt.Errorf("delete device: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// CreateLink stores a link drawn by a person. Both devices must exist. The pair is kept
// in id order, so the same link drawn from either end is one link (ErrConflict).
func (s *Store) CreateLink(ctx context.Context, in model.ManualLink) (model.Link, error) {
	a, b := in.ADeviceID, in.BDeviceID
	aPort, bPort := in.APort, in.BPort
	if a > b {
		a, b = b, a
		aPort, bPort = bPort, aPort
	}
	for _, id := range []int64{a, b} {
		if _, err := s.q.GetDeviceByID(ctx, id); errors.Is(err, sql.ErrNoRows) {
			return model.Link{}, ErrNotFound
		} else if err != nil {
			return model.Link{}, fmt.Errorf("create link: %w", err)
		}
	}
	row, err := s.q.InsertLink(ctx, dbgen.InsertLinkParams{
		ADeviceID: a, APort: aPort, BDeviceID: b, BPort: bPort,
		Source: "manual", LastSeenAt: formatTime(s.now()),
	})
	if isUniqueViolation(err) {
		return model.Link{}, ErrConflict
	}
	if err != nil {
		return model.Link{}, fmt.Errorf("create link: %w", err)
	}
	return toLink(row)
}

// DeleteLink removes a link drawn by a person. A link found by a scan is ErrNotManual.
func (s *Store) DeleteLink(ctx context.Context, id int64) error {
	row, err := s.q.GetLink(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete link: %w", err)
	}
	if row.Source != "manual" {
		return ErrNotManual
	}
	if _, err := s.q.DeleteLink(ctx, id); err != nil {
		return fmt.Errorf("delete link: %w", err)
	}
	return nil
}

// UpdateLink changes the ports of a link drawn by a person. A nil port stays as it is. The
// devices cannot change: aDeviceID and bDeviceID, when given, must be the ones the link
// has (ErrLinkDevices). A link a scan found is ErrNotManual, the same ports as another link
// of those devices are ErrConflict.
func (s *Store) UpdateLink(ctx context.Context, id int64, aDeviceID, bDeviceID *int64, aPort, bPort *string) (model.Link, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Link{}, fmt.Errorf("update link: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // after Commit this is a no-op
	q := s.q.WithTx(tx)
	row, err := q.GetLink(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Link{}, ErrNotFound
	}
	if err != nil {
		return model.Link{}, fmt.Errorf("update link: %w", err)
	}
	if row.Source != "manual" {
		return model.Link{}, ErrNotManual
	}
	if (aDeviceID != nil && *aDeviceID != row.ADeviceID) || (bDeviceID != nil && *bDeviceID != row.BDeviceID) {
		return model.Link{}, model.ErrLinkDevices
	}
	newA, newB := row.APort, row.BPort
	if aPort != nil {
		newA = *aPort
	}
	if bPort != nil {
		newB = *bPort
	}
	if _, err := tx.ExecContext(ctx, `UPDATE links SET a_port = ?, b_port = ? WHERE id = ?`, newA, newB, id); err != nil {
		if isUniqueViolation(err) {
			return model.Link{}, ErrConflict
		}
		return model.Link{}, fmt.Errorf("update link: %w", err)
	}
	row, err = q.GetLink(ctx, id)
	if err != nil {
		return model.Link{}, fmt.Errorf("update link: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return model.Link{}, fmt.Errorf("update link: %w", err)
	}
	return toLink(row)
}

// ListLinks returns all links, never nil.
func (s *Store) ListLinks(ctx context.Context) ([]model.Link, error) {
	rows, err := s.q.ListLinks(ctx)
	if err != nil {
		return nil, fmt.Errorf("list links: %w", err)
	}
	out := make([]model.Link, 0, len(rows))
	for _, r := range rows {
		l, err := toLink(r)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

func toLink(r dbgen.Link) (model.Link, error) {
	seen, err := parseTime(r.LastSeenAt)
	if err != nil {
		return model.Link{}, fmt.Errorf("link %d: last_seen_at: %w", r.ID, err)
	}
	return model.Link{
		ID: r.ID, ADeviceID: r.ADeviceID, APort: r.APort, BDeviceID: r.BDeviceID, BPort: r.BPort,
		Source: r.Source, LastSeenAt: seen,
	}, nil
}

// ApplyIdentity records what nmap found out about one device. A guess that is not empty
// replaces the old OS guess. The kind changes only while it is unknown and was not set by
// hand, so a person's choice is never overwritten.
//
// A change is written to the feed of the last completed scan, because the feed is kept
// per scan: "Nmap: <device> changed: kind unknown -> router". With no completed scan yet
// there is nothing to attach it to, and nothing is written.
func (s *Store) ApplyIdentity(ctx context.Context, id int64, osGuess string, kind model.DeviceKind) (model.Device, error) {
	osGuess = cleanText(osGuess)
	if utf8.RuneCountInString(osGuess) > maxOSGuessRunes {
		osGuess = string([]rune(osGuess)[:maxOSGuessRunes])
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Device{}, fmt.Errorf("apply identity: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // after Commit this is a no-op
	q := s.q.WithTx(tx)

	before, err := q.GetDeviceByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Device{}, model.ErrNotFound
	}
	if err != nil {
		return model.Device{}, fmt.Errorf("apply identity: %w", err)
	}
	if _, err := q.ApplyDeviceIdentity(ctx, dbgen.ApplyDeviceIdentityParams{OsGuess: osGuess, Kind: string(kind), ID: id}); err != nil {
		return model.Device{}, fmt.Errorf("apply identity: %w", err)
	}
	after, err := q.GetDeviceByID(ctx, id)
	if err != nil {
		return model.Device{}, fmt.Errorf("apply identity: %w", err)
	}

	if parts := deviceParts(before, after); len(parts) > 0 {
		scan, err := q.LatestDoneScan(ctx)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			// No completed scan: the feed has no place for it.
		case err != nil:
			return model.Device{}, fmt.Errorf("apply identity: %w", err)
		default:
			c := change{ChangeDeviceChanged, strconv.FormatInt(id, 10), "Nmap: " + deviceName(after) + " changed: " + strings.Join(parts, "; ")}
			if err := writeChanges(ctx, q, scan.ID, formatTime(s.now()), []change{c}); err != nil {
				return model.Device{}, fmt.Errorf("apply identity: %w", err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return model.Device{}, fmt.Errorf("apply identity: %w", err)
	}
	return toDevice(after)
}

func groupArg(g *int64) sql.NullInt64 {
	if g == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *g, Valid: true}
}
