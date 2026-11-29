package store

import (
	"errors"
	"slices"
	"testing"

	"github.com/FlexEbat/Netscribe/internal/model"
)

const mergeStamp = "2026-01-01T00:00:00.000Z"

func countRows(t *testing.T, s *Store, query string, args ...any) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestMergeMovesWhatHangsOnTheDeviceAndFillsTheEmptyDetails(t *testing.T) {
	s := newTestStore(t)
	src := mustCreate(t, s, model.ManualDevice{Label: "Old name", Details: model.Details{
		Owner: "Ana", Location: "Rack 4", Tags: []string{"core", "lab"},
		Fields: []model.DeviceField{{Name: "VLAN", Value: "20"}, {Name: "Asset", Value: "A-1"}},
	}})
	dst := mustCreate(t, s, model.ManualDevice{Label: "New name", Details: model.Details{
		Owner: "Boris", Tags: []string{"lab", "edge"},
		Fields: []model.DeviceField{{Name: "VLAN", Value: "30"}},
	}})
	other := mustCreate(t, s, model.ManualDevice{Label: "Other"})
	for _, q := range []string{
		`INSERT INTO services (device_id, ip, port, proto, name, banner, first_seen_at, last_seen_at) VALUES (?, '', 22, 'tcp', 'ssh', '', '` + mergeStamp + `', '` + mergeStamp + `')`,
		`INSERT INTO services (device_id, ip, port, proto, name, banner, first_seen_at, last_seen_at) VALUES (?, '', 80, 'tcp', 'http', '', '` + mergeStamp + `', '` + mergeStamp + `')`,
	} {
		if _, err := s.db.Exec(q, src.ID); err != nil {
			t.Fatal(err)
		}
	}
	// The target has the same service on port 22 already: its row stays.
	if _, err := s.db.Exec(`INSERT INTO services (device_id, ip, port, proto, name, banner, first_seen_at, last_seen_at) VALUES (?, '', 22, 'tcp', 'target-ssh', '', '`+mergeStamp+`', '`+mergeStamp+`')`, dst.ID); err != nil {
		t.Fatal(err)
	}
	// A link from the source to a third device, and one between the two that merge.
	a, b := min(src.ID, other.ID), max(src.ID, other.ID)
	if _, err := s.db.Exec(`INSERT INTO links (a_device_id, a_port, b_device_id, b_port, source, last_seen_at) VALUES (?, 'p1', ?, 'p2', 'manual', ?)`, a, b, mergeStamp); err != nil {
		t.Fatal(err)
	}
	a, b = min(src.ID, dst.ID), max(src.ID, dst.ID)
	if _, err := s.db.Exec(`INSERT INTO links (a_device_id, a_port, b_device_id, b_port, source, last_seen_at) VALUES (?, 'x', ?, 'y', 'manual', ?)`, a, b, mergeStamp); err != nil {
		t.Fatal(err)
	}

	got, err := s.MergeDevices(bg, src.ID, dst.ID, src.Version, dst.Version, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != dst.ID || got.Version != dst.Version+1 {
		t.Errorf("merged = %+v, want the target with the next version", got)
	}
	if got.Label != "New name" || got.Owner != "Boris" || got.Location != "Rack 4" {
		t.Errorf("label %q, owner %q, location %q: the target's own values stay, its empty ones are filled", got.Label, got.Owner, got.Location)
	}
	if !slices.Equal(got.Tags, []string{"core", "edge", "lab"}) {
		t.Errorf("tags = %v, want core, edge and lab", got.Tags)
	}
	if len(got.Fields) != 2 || got.Fields[0] != (model.DeviceField{Name: "VLAN", Value: "30"}) || got.Fields[1].Name != "Asset" {
		t.Errorf("fields = %v, want the target's VLAN first and the Asset of the other", got.Fields)
	}
	if _, err := s.GetDevice(bg, src.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("the merged device is still there: %v", err)
	}
	if n := countRows(t, s, `SELECT COUNT(*) FROM services WHERE device_id = ?`, dst.ID); n != 2 {
		t.Errorf("the target has %d services, want 2 (22 and 80)", n)
	}
	if n := countRows(t, s, `SELECT COUNT(*) FROM services WHERE device_id = ? AND port = 22 AND name = 'target-ssh'`, dst.ID); n != 1 {
		t.Error("the service on port 22 of the target was replaced")
	}
	if n := countRows(t, s, `SELECT COUNT(*) FROM links`); n != 1 {
		t.Errorf("%d links left, want only the one to the third device", n)
	}
	var aID, bID int64
	if err := s.db.QueryRow(`SELECT a_device_id, b_device_id FROM links`).Scan(&aID, &bID); err != nil || aID >= bID || (aID != dst.ID && bID != dst.ID) {
		t.Errorf("the link ends are %d and %d (%v), want the target and the third device in id order", aID, bID, err)
	}
}

func TestMergeKeepsTheMACAndTheAddressesAsAliases(t *testing.T) {
	s := newTestStore(t)
	scanOnce(t, s, "192.168.1.0/24", dev("aa:bb:cc:dd:ee:01", "192.168.1.5"), dev("aa:bb:cc:dd:ee:02", "192.168.1.6"))
	src, dst := byMAC(t, s, "aa:bb:cc:dd:ee:01"), byMAC(t, s, "aa:bb:cc:dd:ee:02")

	got, err := s.MergeDevices(bg, src.ID, dst.ID, src.Version, dst.Version, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.MAC != "aa:bb:cc:dd:ee:02" || got.IP != "192.168.1.6" {
		t.Errorf("merged = %s %s, want the target's own MAC and address", got.MAC, got.IP)
	}
	for _, v := range []string{"aa:bb:cc:dd:ee:01", "192.168.1.5"} {
		if n := countRows(t, s, `SELECT COUNT(*) FROM device_aliases WHERE value = ? AND device_id = ?`, v, dst.ID); n != 1 {
			t.Errorf("%s is not an alias of the target", v)
		}
	}

	// The next scan meets the old MAC: it is the target, not a new device, and the target
	// keeps its identity.
	scanOnce(t, s, "192.168.1.0/24", dev("aa:bb:cc:dd:ee:01", "192.168.1.5"), dev("aa:bb:cc:dd:ee:02", "192.168.1.6"))
	all := list(t, s, DeviceFilter{})
	if len(all) != 1 {
		t.Fatalf("%d devices after the scan, want 1", len(all))
	}
	if all[0].ID != dst.ID || all[0].MAC != "aa:bb:cc:dd:ee:02" || all[0].IP != "192.168.1.6" {
		t.Errorf("device = %+v, want the target with its own MAC and address", all[0])
	}
}

func TestMergeFillsAnEmptyMACAndAddressFromTheOtherDevice(t *testing.T) {
	s := newTestStore(t)
	scanOnce(t, s, "192.168.1.0/24", dev("aa:bb:cc:dd:ee:01", "192.168.1.5"))
	src := byMAC(t, s, "aa:bb:cc:dd:ee:01")
	dst := mustCreate(t, s, model.ManualDevice{Label: "By hand"})

	got, err := s.MergeDevices(bg, src.ID, dst.ID, src.Version, dst.Version, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.MAC != "aa:bb:cc:dd:ee:01" || got.IP != "192.168.1.5" || got.Label != "By hand" {
		t.Errorf("merged = %+v, want the MAC and address of the scanned device and the name typed by hand", got)
	}
	if n := countRows(t, s, `SELECT COUNT(*) FROM device_aliases`); n != 0 {
		t.Errorf("%d aliases, want none: what the target took over is its own now", n)
	}
}

func TestMergeRefusals(t *testing.T) {
	s := newTestStore(t)
	a := mustCreate(t, s, model.ManualDevice{Label: "A"})
	b := mustCreate(t, s, model.ManualDevice{Label: "B"})

	if _, err := s.MergeDevices(bg, a.ID, a.ID, a.Version, a.Version, 0); !errors.Is(err, model.ErrMergeSelf) {
		t.Errorf("into itself: %v", err)
	}
	if _, err := s.MergeDevices(bg, a.ID, 9999, a.Version, 1, 0); !errors.Is(err, model.ErrMergeTarget) {
		t.Errorf("into a missing device: %v", err)
	}
	if _, err := s.MergeDevices(bg, 9999, a.ID, 1, a.Version, 0); !errors.Is(err, ErrNotFound) {
		t.Errorf("a missing device: %v", err)
	}
	if _, err := s.MergeDevices(bg, a.ID, b.ID, a.Version+1, b.Version, 0); !errors.Is(err, ErrVersionConflict) {
		t.Errorf("a stale version of the device: %v", err)
	}
	if _, err := s.MergeDevices(bg, a.ID, b.ID, a.Version, b.Version+1, 0); !errors.Is(err, ErrVersionConflict) {
		t.Errorf("a stale version of the target: %v", err)
	}
	if _, err := s.db.Exec(`INSERT INTO containers (id, device_id, name, image, state, first_seen_at, last_seen_at) VALUES ('c1', ?, 'web', 'nginx', 'running', ?, ?)`, b.ID, mergeStamp, mergeStamp); err != nil {
		t.Fatal(err)
	}
	if _, err := s.MergeDevices(bg, a.ID, b.ID, a.Version, b.Version, 0); !errors.Is(err, model.ErrMergeHost) {
		t.Errorf("into a device that hosts containers: %v", err)
	}
	if n := len(list(t, s, DeviceFilter{})); n != 2 {
		t.Errorf("%d devices after the refusals, want both", n)
	}
}

func TestMergeRefusesMoreTagsThanADeviceMayHave(t *testing.T) {
	s := newTestStore(t)
	var tagsA, tagsB []string
	for i := 0; i < 7; i++ {
		tagsA = append(tagsA, "a"+string(rune('a'+i)))
		tagsB = append(tagsB, "b"+string(rune('a'+i)))
	}
	a := mustCreate(t, s, model.ManualDevice{Label: "A", Details: model.Details{Tags: tagsA}})
	b := mustCreate(t, s, model.ManualDevice{Label: "B", Details: model.Details{Tags: tagsB}})
	if _, err := s.MergeDevices(bg, a.ID, b.ID, a.Version, b.Version, 0); !errors.Is(err, model.ErrTooManyTags) {
		t.Fatalf("14 tags: %v", err)
	}
	if got, err := s.GetDevice(bg, b.ID); err != nil || len(got.Tags) != 7 || got.Version != b.Version {
		t.Errorf("the target changed: %+v, %v", got, err)
	}
	if _, err := s.GetDevice(bg, a.ID); err != nil {
		t.Errorf("the device is gone: %v", err)
	}
}

func TestUpdateLinkChangesThePortsOfAHandDrawnLinkOnly(t *testing.T) {
	s := newTestStore(t)
	a := mustCreate(t, s, model.ManualDevice{Label: "A"})
	b := mustCreate(t, s, model.ManualDevice{Label: "B"})
	c := mustCreate(t, s, model.ManualDevice{Label: "C"})
	l, err := s.CreateLink(bg, model.ManualLink{ADeviceID: a.ID, APort: "p1", BDeviceID: b.ID, BPort: "q1"})
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.CreateLink(bg, model.ManualLink{ADeviceID: a.ID, APort: "p2", BDeviceID: b.ID, BPort: "q2"})
	if err != nil {
		t.Fatal(err)
	}
	port := "p9"
	got, err := s.UpdateLink(bg, l.ID, &a.ID, &b.ID, &port, nil)
	if err != nil || got.APort != "p9" || got.BPort != "q1" {
		t.Fatalf("got %+v, %v, want the first port changed and the second kept", got, err)
	}
	if _, err := s.UpdateLink(bg, l.ID, nil, &c.ID, nil, nil); !errors.Is(err, model.ErrLinkDevices) {
		t.Errorf("another device: %v", err)
	}
	same, same2 := "p2", "q2"
	if _, err := s.UpdateLink(bg, l.ID, nil, nil, &same, &same2); !errors.Is(err, ErrConflict) {
		t.Errorf("the ports of another link: %v", err)
	}
	if _, err := s.UpdateLink(bg, 9999, nil, nil, &port, nil); !errors.Is(err, ErrNotFound) {
		t.Errorf("a missing link: %v", err)
	}
	if _, err := s.db.Exec(`UPDATE links SET source = 'lldp' WHERE id = ?`, other.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateLink(bg, other.ID, nil, nil, &port, nil); !errors.Is(err, ErrNotManual) {
		t.Errorf("a link a scan found: %v", err)
	}
}
