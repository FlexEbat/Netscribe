package api

import (
	"context"
	"net/http"
	"strconv"
	"testing"

	"github.com/FlexEbat/Netscribe/internal/collector"
	"github.com/FlexEbat/Netscribe/internal/model"
)

// cancelScanner is a scanner that can be stopped.
type cancelScanner struct {
	fakeScanner
	cancelled []int64
	err       error
}

func (c *cancelScanner) Cancel(id int64) error {
	c.cancelled = append(c.cancelled, id)
	return c.err
}

func TestCancelStopsTheRunningScanAndWritesAnAuditRow(t *testing.T) {
	cs := &cancelScanner{}
	e := newEnv(t, func(o *envOptions) { o.scanner = cs })
	e.addUser("olga", model.RoleOperator)
	s := e.mustLogin("olga")
	scan, err := e.store.StartScan(context.Background(), "192.168.1.0/24")
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/scans/" + strconv.FormatInt(scan.ID, 10) + "/cancel"

	if rec := e.as(s, http.MethodPost, path, nil); rec.Code != http.StatusAccepted {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if len(cs.cancelled) != 1 || cs.cancelled[0] != scan.ID {
		t.Errorf("Cancel was called with %v, want [%d]", cs.cancelled, scan.ID)
	}
	if got := auditActions(t, e, "scan_cancel"); len(got) != 1 {
		t.Errorf("scan_cancel audit = %+v", got)
	}
}

func TestCancelRefusesWhatIsNotRunning(t *testing.T) {
	cs := &cancelScanner{}
	e := newEnv(t, func(o *envOptions) { o.scanner = cs })
	e.addUser("olga", model.RoleOperator)
	s := e.mustLogin("olga")
	scan, err := e.store.StartScan(context.Background(), "192.168.1.0/24")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.store.FinishScan(context.Background(), scan.ID, "done", ""); err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(scan.ID, 10)

	if rec := e.as(s, http.MethodPost, "/api/scans/"+id+"/cancel", nil); rec.Code != http.StatusConflict {
		t.Errorf("a finished scan: %d, want 409", rec.Code)
	}
	if rec := e.as(s, http.MethodPost, "/api/scans/9999/cancel", nil); rec.Code != http.StatusNotFound {
		t.Errorf("a scan that does not exist: %d, want 404", rec.Code)
	}
	if rec := e.as(s, http.MethodPost, "/api/scans/abc/cancel", nil); rec.Code != http.StatusNotFound {
		t.Errorf("a bad id: %d, want 404", rec.Code)
	}
	if len(cs.cancelled) != 0 {
		t.Errorf("Cancel was called for a scan that is not running: %v", cs.cancelled)
	}

	// The row says running but the scanner no longer has it: also a conflict.
	running, err := e.store.StartScan(context.Background(), "192.168.2.0/24")
	if err != nil {
		t.Fatal(err)
	}
	cs.err = collector.ErrNotRunning
	if rec := e.as(s, http.MethodPost, "/api/scans/"+strconv.FormatInt(running.ID, 10)+"/cancel", nil); rec.Code != http.StatusConflict {
		t.Errorf("a scan the scanner does not have: %d, want 409", rec.Code)
	}
}

func TestAViewerCannotCancelAScan(t *testing.T) {
	e := newEnv(t, func(o *envOptions) { o.scanner = &cancelScanner{} })
	e.addUser("vera", model.RoleViewer)
	if rec := e.as(e.mustLogin("vera"), http.MethodPost, "/api/scans/1/cancel", nil); rec.Code != http.StatusForbidden {
		t.Errorf("%d, want 403", rec.Code)
	}
}
