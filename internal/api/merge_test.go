package api

import (
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/FlexEbat/Netscribe/internal/model"
)

func postMerge(e *env, s session, id int64, body map[string]any) *http.Response {
	rec := e.as(s, http.MethodPost, "/api/devices/"+strconv.FormatInt(id, 10)+"/merge", body)
	return rec.Result()
}

func TestMergeTakesOverTheDeviceAndRemovesIt(t *testing.T) {
	e := newEnv(t)
	e.addUser("olga", model.RoleOperator)
	s := e.mustLogin("olga")
	a := createManual(t, e, s, map[string]any{"label": "Old", "owner": "Ana", "tags": []string{"core"}})
	b := createManual(t, e, s, map[string]any{"label": "New", "tags": []string{"lab"}})

	rec := e.as(s, http.MethodPost, "/api/devices/"+strconv.FormatInt(a.ID, 10)+"/merge",
		map[string]any{"intoId": b.ID, "version": a.Version, "intoVersion": b.Version})
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	got := decodeDevice(t, rec)
	if got.ID != b.ID || got.Label != "New" || got.Owner != "Ana" || !slices.Equal(got.Tags, []string{"core", "lab"}) || got.Version != b.Version+1 {
		t.Errorf("merged = %+v", got)
	}
	if rec := e.as(s, http.MethodGet, "/api/devices/"+strconv.FormatInt(a.ID, 10), nil); rec.Code != http.StatusNotFound {
		t.Errorf("the merged device: %d, want 404", rec.Code)
	}
	if n := len(listDevices(t, e, s, "")); n != 1 {
		t.Errorf("%d devices, want 1", n)
	}
}

func TestMergeRefusesWhatCannotBeMerged(t *testing.T) {
	e := newEnv(t)
	e.addUser("olga", model.RoleOperator)
	s := e.mustLogin("olga")
	a := createManual(t, e, s, map[string]any{"label": "A"})
	b := createManual(t, e, s, map[string]any{"label": "B"})
	ok := map[string]any{"intoId": b.ID, "version": a.Version, "intoVersion": b.Version}

	for name, tc := range map[string]struct {
		id   int64
		body map[string]any
		want int
	}{
		"into itself":        {a.ID, map[string]any{"intoId": a.ID, "version": a.Version, "intoVersion": a.Version}, http.StatusBadRequest},
		"into a missing one": {a.ID, map[string]any{"intoId": 9999, "version": a.Version, "intoVersion": 1}, http.StatusBadRequest},
		"a missing device":   {9999, ok, http.StatusNotFound},
		"no versions":        {a.ID, map[string]any{"intoId": b.ID}, http.StatusBadRequest},
		"a stale version":    {a.ID, map[string]any{"intoId": b.ID, "version": a.Version + 1, "intoVersion": b.Version}, http.StatusConflict},
		"a stale target":     {a.ID, map[string]any{"intoId": b.ID, "version": a.Version, "intoVersion": b.Version + 1}, http.StatusConflict},
	} {
		if got := postMerge(e, s, tc.id, tc.body).StatusCode; got != tc.want {
			t.Errorf("%s: %d, want %d", name, got, tc.want)
		}
	}
	if n := len(listDevices(t, e, s, "")); n != 2 {
		t.Errorf("%d devices after the refusals, want 2", n)
	}
}

func TestMergeNeedsTheRightToWriteDevices(t *testing.T) {
	e := newEnv(t)
	e.addUser("olga", model.RoleOperator)
	e.addUser("vera", model.RoleViewer)
	op := e.mustLogin("olga")
	a := createManual(t, e, op, map[string]any{"label": "A"})
	b := createManual(t, e, op, map[string]any{"label": "B"})
	viewer := e.mustLogin("vera")
	if got := postMerge(e, viewer, a.ID, map[string]any{"intoId": b.ID, "version": a.Version, "intoVersion": b.Version}).StatusCode; got != http.StatusForbidden {
		t.Errorf("a viewer: %d, want 403", got)
	}
}
