package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/FlexEbat/Netscribe/internal/model"
	"github.com/FlexEbat/Netscribe/internal/store"
)

func drawLink(t *testing.T, e *env, s session, a, b model.Device, aPort, bPort string) model.Link {
	t.Helper()
	rec := e.as(s, http.MethodPost, "/api/links", map[string]any{"aDeviceId": a.ID, "aPort": aPort, "bDeviceId": b.ID, "bPort": bPort})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/links: %d %s", rec.Code, rec.Body)
	}
	var out struct{ Link model.Link }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Link
}

func TestAHandDrawnLinkCanChangeItsPortsButNotItsDevices(t *testing.T) {
	e := newEnv(t)
	e.addUser("olga", model.RoleOperator)
	s := e.mustLogin("olga")
	a := createManual(t, e, s, map[string]any{"label": "A"})
	b := createManual(t, e, s, map[string]any{"label": "B"})
	c := createManual(t, e, s, map[string]any{"label": "C"})
	l := drawLink(t, e, s, a, b, "eth0", "eth1")
	path := "/api/links/" + strconv.FormatInt(l.ID, 10)

	rec := e.as(s, http.MethodPatch, path, map[string]any{"aPort": " Gi1/0/2 "})
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var out struct{ Link model.Link }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Link.APort != "Gi1/0/2" || out.Link.BPort != "eth1" || out.Link.ADeviceID != a.ID || out.Link.BDeviceID != b.ID {
		t.Errorf("link = %+v, want the first port changed and the rest as it was", out.Link)
	}
	if rec := e.as(s, http.MethodPatch, path, map[string]any{"bPort": ""}); rec.Code != http.StatusOK {
		t.Errorf("an empty port: %d, want 200", rec.Code)
	}
	if rec := e.as(s, http.MethodPatch, path, map[string]any{"aDeviceId": a.ID, "bDeviceId": b.ID, "aPort": "x"}); rec.Code != http.StatusOK {
		t.Errorf("the same devices: %d, want 200", rec.Code)
	}
	if rec := e.as(s, http.MethodPatch, path, map[string]any{"bDeviceId": c.ID}); rec.Code != http.StatusBadRequest {
		t.Errorf("another device: %d, want 400", rec.Code)
	}
	long := make([]byte, 200)
	for i := range long {
		long[i] = 'x'
	}
	if rec := e.as(s, http.MethodPatch, path, map[string]any{"aPort": string(long)}); rec.Code != http.StatusBadRequest {
		t.Errorf("a long port: %d, want 400", rec.Code)
	}
	if rec := e.as(s, http.MethodPatch, "/api/links/9999", map[string]any{"aPort": "x"}); rec.Code != http.StatusNotFound {
		t.Errorf("a missing link: %d, want 404", rec.Code)
	}
	if got := auditActions(t, e, "link_update"); len(got) != 3 {
		t.Errorf("link_update audit = %d rows, want 3", len(got))
	}
}

func TestAHandDrawnLinkCannotTakeThePortsOfAnother(t *testing.T) {
	e := newEnv(t)
	s := e.mustLogin("admin")
	a := createManual(t, e, s, map[string]any{"label": "A"})
	b := createManual(t, e, s, map[string]any{"label": "B"})
	drawLink(t, e, s, a, b, "p1", "q1")
	second := drawLink(t, e, s, a, b, "p2", "q2")
	rec := e.as(s, http.MethodPatch, "/api/links/"+strconv.FormatInt(second.ID, 10), map[string]any{"aPort": "p1", "bPort": "q1"})
	if rec.Code != http.StatusConflict {
		t.Errorf("%d %s, want 409", rec.Code, rec.Body)
	}
}

// foundLinkEditRepo behaves as if every link had been found by a scan.
type foundLinkEditRepo struct{ store.Repo }

func (foundLinkEditRepo) UpdateLink(_ context.Context, _ int64, _, _ *int64, _, _ *string) (model.Link, error) {
	return model.Link{}, model.ErrNotManual
}

func TestEditingALinkFoundByAScanIsAConflict(t *testing.T) {
	e := newEnv(t, func(o *envOptions) { o.wrapRepo = func(r store.Repo) store.Repo { return foundLinkEditRepo{r} } })
	rec := e.as(e.mustLogin("admin"), http.MethodPatch, "/api/links/1", map[string]any{"aPort": "x"})
	if rec.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", rec.Code)
	}
}
