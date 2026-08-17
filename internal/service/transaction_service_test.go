package service_test

import (
	"context"
	"testing"

	"cryotransfer/internal/db"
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
