package service_test

import (
	"context"
	"testing"

	"cryotransfer/internal/db"
	"cryotransfer/internal/domain/entity"
	"cryotransfer/internal/repository/sqlite"
	"cryotransfer/internal/service"
)

func TestTransportCreationTransactionRollback(t *testing.T) {
	dbPath := t.TempDir() + "/test.db"
	database, err := db.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := db.Migrate(database); err != nil {
		t.Fatal(err)
	}
	repos := sqlite.NewRepositories(database)
	services := service.NewServices(repos, database)

	// create a box first
	box, err := services.Box.CreateBox(context.Background(), "BOX-001", "Box 1", "A1", 100)
	if err != nil {
		t.Fatal(err)
	}

	// attempt to create transport with non-existent box to trigger rollback
	_, err = services.Transport.CreateTransportBox(context.Background(), "TB-001", "route", 60, []int64{box.ID, 999})
	if err == nil {
		t.Fatal("expected error due to non-existent box")
	}

	// ensure no transport box created
	items, total, _ := services.Transport.ListTransportBoxes(context.Background(), 1, 10)
	if total != 0 || len(items) != 0 {
		t.Fatalf("expected no transport boxes after rollback, got %d", total)
	}

	// ensure no audit log created
	logs, totalAudit, _ := services.Audit.List(context.Background(), "transport_box", 1, 10)
	if totalAudit != 0 || len(logs) != 0 {
		t.Fatalf("expected no audit logs after rollback, got %d", totalAudit)
	}
}

func TestTransportCreationTransactionCommit(t *testing.T) {
	dbPath := t.TempDir() + "/commit.db"
	database, err := db.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := db.Migrate(database); err != nil {
		t.Fatal(err)
	}
	repos := sqlite.NewRepositories(database)
	services := service.NewServices(repos, database)

	box, err := services.Box.CreateBox(context.Background(), "BOX-002", "Box 2", "B2", 100)
	if err != nil {
		t.Fatal(err)
	}

	tb, err := services.Transport.CreateTransportBox(context.Background(), "TB-002", "route", 60, []int64{box.ID})
	if err != nil {
		t.Fatal(err)
	}
	if tb.ID == 0 {
		t.Fatal("expected transport ID")
	}

	items, total, _ := services.Transport.ListTransportBoxes(context.Background(), 1, 10)
	if total != 1 || len(items) != 1 {
		t.Fatalf("expected one transport box, got %d", total)
	}

	logs, totalAudit, _ := services.Audit.List(context.Background(), "transport_box", 1, 10)
	if totalAudit != 1 || len(logs) != 1 {
		t.Fatalf("expected one audit log, got %d", totalAudit)
	}
}

// newServiceBundle spins up an in-memory SQLite DB with migrations and the
// full service set, returning the services handle. Each test gets its own
// isolated DB.
func newServiceBundle(t *testing.T) *service.Services {
	t.Helper()
	database, err := db.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	if err := db.Migrate(database); err != nil {
		t.Fatal(err)
	}
	repos := sqlite.NewRepositories(database)
	return service.NewServices(repos, database)
}

// transportReady transitions a freshly created transport box through the
// mandatory pre-cool step into READY: PLANNED -> PRECOOLING -> READY. This is
// the only legal path to READY once the PLANNED->READY shortcut is blocked.
func transportReady(t *testing.T, s *service.Services, tbID int64) {
	t.Helper()
	mustTransition(t, s, tbID, entity.TransportPrecooling)
	mustTransition(t, s, tbID, entity.TransportReady)
}

func mustTransition(t *testing.T, s *service.Services, tbID int64, to entity.TransportStatus) {
	t.Helper()
	if err := s.Transport.TransitionStatus(context.Background(), tbID, to); err != nil {
		t.Fatalf("transition to %s: %v", to, err)
	}
}

// TestActualStartAndTransitHappenAtOutboundNotReady guards fix #2: the actual
// start time and the sample-tube in-transit marking must be written only when
// the box is marked OUTBOUND (真正出库), not prematurely at READY.
func TestActualStartAndTransitHappenAtOutboundNotReady(t *testing.T) {
	s := newServiceBundle(t)

	box, err := s.Box.CreateBox(context.Background(), "BOX-R2", "Box R2", "R2", 100)
	if err != nil {
		t.Fatal(err)
	}
	tube, err := s.Tube.CreateTube(context.Background(), "TUBE-R2", box.ID, "sample", 1.5)
	if err != nil {
		t.Fatal(err)
	}

	tb, err := s.Transport.CreateTransportBox(context.Background(), "TB-R2", "route", 60, []int64{box.ID})
	if err != nil {
		t.Fatal(err)
	}

	// Walk PLANNED -> PRECOOLING -> READY. At READY neither the actual start
	// time nor the tube status may have been touched yet.
	transportReady(t, s, tb.ID)

	afterReady, err := s.Transport.GetTransportBox(context.Background(), tb.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterReady.ActualStart != nil {
		t.Fatalf("actual_start must be nil at READY, got %v", afterReady.ActualStart)
	}
	tubes, err := s.Tube.ListTubesByBox(context.Background(), box.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tubes) != 1 || tubes[0].Status != entity.TubeInStorage {
		t.Fatalf("tube must remain IN_STORAGE at READY, got %+v", tubes)
	}

	// OUTBOUND is the real departure point: now the start time is stamped and
	// the tube flips to in-transit.
	mustTransition(t, s, tb.ID, entity.TransportOutbound)

	afterOutbound, err := s.Transport.GetTransportBox(context.Background(), tb.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterOutbound.ActualStart == nil {
		t.Fatal("actual_start must be set at OUTBOUND")
	}
	tubes, err = s.Tube.ListTubesByBox(context.Background(), box.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tubes) != 1 || tubes[0].Status != entity.TubeInTransit {
		t.Fatalf("tube must be IN_TRANSIT at OUTBOUND, got %+v", tubes)
	}
	_ = tube // tube ID kept for clarity; status is asserted via ListTubesByBox
}

// TestHandoverBlockedForDeliveredTransportBox guards fix #3: once a transport
// box is DELIVERED it must no longer accept new handover sheets, while a box
// still in transit (e.g. READY) may.
func TestHandoverBlockedForDeliveredTransportBox(t *testing.T) {
	s := newServiceBundle(t)

	box, err := s.Box.CreateBox(context.Background(), "BOX-R3", "Box R3", "R3", 100)
	if err != nil {
		t.Fatal(err)
	}
	tb, err := s.Transport.CreateTransportBox(context.Background(), "TB-R3", "route", 60, []int64{box.ID})
	if err != nil {
		t.Fatal(err)
	}

	// Positive: at READY a handover may still be created.
	transportReady(t, s, tb.ID)
	if _, err := s.Handover.CreateHandover(context.Background(), "HS-READY", tb.ID, "depot", "courier"); err != nil {
		t.Fatalf("expected handover allowed at READY, got error: %v", err)
	}

	// Advance to DELIVERED: PLANNED->PRECOOLING->READY->OUTBOUND->IN_TRANSIT->DELIVERED.
	mustTransition(t, s, tb.ID, entity.TransportOutbound)
	mustTransition(t, s, tb.ID, entity.TransportInTransit)
	mustTransition(t, s, tb.ID, entity.TransportDelivered)

	// Negative: an already-delivered box must not get a fresh handover.
	if _, err := s.Handover.CreateHandover(context.Background(), "HS-DELIVERED", tb.ID, "courier", "recipient"); err == nil {
		t.Fatal("expected handover creation to be rejected for a delivered transport box")
	}
}
