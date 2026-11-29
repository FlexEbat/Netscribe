package collector

import (
	"context"
	"errors"
	"testing"
)

func TestCancelEndsTheRunningScanAsCancelledAndAppliesNothing(t *testing.T) {
	st := &fakeStore{}
	col := &fakeCollector{res: twoDevices(), run: func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}}
	sc := newTestScanner(st, col, &fakeResolver{})
	rec := &recorder{}
	sc.SetEvents(rec)

	scan, err := sc.Start(context.Background(), prefixes(t, "192.168.1.0/24"))
	if err != nil {
		t.Fatal(err)
	}
	if err := sc.Cancel(scan.ID + 1); !errors.Is(err, ErrNotRunning) {
		t.Errorf("Cancel of another scan = %v, want ErrNotRunning", err)
	}
	if err := sc.Cancel(scan.ID); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the scan to end", func() bool { return !sc.busy.Load() })

	st.mu.Lock()
	defer st.mu.Unlock()
	if st.scan.Status != "cancelled" || st.scan.Error != "" {
		t.Errorf("scan = %+v, want cancelled without an error", st.scan)
	}
	if len(st.applied) != 0 {
		t.Errorf("%d results were applied, want none", len(st.applied))
	}
	if st.finishCtxErr != nil {
		t.Errorf("FinishScan saw %v, it must run on a context that is not canceled", st.finishCtxErr)
	}
	if err := sc.Cancel(scan.ID); !errors.Is(err, ErrNotRunning) {
		t.Errorf("Cancel of a finished scan = %v, want ErrNotRunning", err)
	}
}

func TestACancelledScanDoesNotMakeTheNextOneBusyOrCancelled(t *testing.T) {
	st := &fakeStore{}
	stop := make(chan struct{})
	col := &fakeCollector{res: twoDevices(), run: func(ctx context.Context) error {
		select {
		case <-stop:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}}
	sc := newTestScanner(st, col, &fakeResolver{})
	scan, err := sc.Start(context.Background(), prefixes(t, "192.168.1.0/24"))
	if err != nil {
		t.Fatal(err)
	}
	if err := sc.Cancel(scan.ID); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the scan to end", func() bool { return !sc.busy.Load() })

	close(stop)
	if _, err := sc.Run(context.Background(), prefixes(t, "192.168.1.0/24")); err != nil {
		t.Fatalf("the next scan: %v", err)
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.scan.Status != "done" {
		t.Errorf("the next scan ended as %q, want done", st.scan.Status)
	}
}
