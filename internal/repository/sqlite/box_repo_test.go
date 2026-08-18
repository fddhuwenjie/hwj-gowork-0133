package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"cryotransfer/internal/domain"

	_ "modernc.org/sqlite"
)

func setupBoxRepoTest(t *testing.T) (*Repository, *sql.DB) {
	t.Helper()
	dbPath := t.TempDir() + "/box_test.db"
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	// 不限制为单连接：本测试需要两个事务交错以验证乐观锁。
	if err := Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return NewRepository(db), db
}

// TestUpdateBoxDetectsVersionConflict 验证：两个请求读到同一版本后先后写入时，
// 后写入者必须收到版本冲突，先写入者的数据被保留。
//
// 这复现了“两个请求同时更新同一个冻存盒”的并发竞态：请求 B 基于陈旧版本写入，
// 应当被拒绝，而非静默覆盖请求 A 的结果。
func TestUpdateBoxDetectsVersionConflict(t *testing.T) {
	repo, db := setupBoxRepoTest(t)
	defer db.Close()
	ctx := context.Background()
	now := time.Now().UTC()

	// 创建冻存盒，version=1。
	box, err := domain.NewBox("box-conflict", "BOX001", "Box1", "Shelf1", now)
	if err != nil {
		t.Fatalf("new box: %v", err)
	}
	tx0, err := repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin tx0: %v", err)
	}
	if err := repo.CreateBox(ctx, tx0, box); err != nil {
		t.Fatalf("create box: %v", err)
	}
	if err := tx0.Commit(); err != nil {
		t.Fatalf("commit tx0: %v", err)
	}

	// 模拟并发：请求 A 与请求 B 在 A 提交前都读到了 version=1。
	readBox := func(label string) *domain.Box {
		t.Helper()
		tx, err := repo.BeginTx(ctx)
		if err != nil {
			t.Fatalf("begin read tx (%s): %v", label, err)
		}
		defer tx.Rollback()
		b, err := repo.GetBoxByID(ctx, tx, "box-conflict")
		if err != nil {
			t.Fatalf("get box (%s): %v", label, err)
		}
		return b
	}
	boxA := readBox("A") // version 1
	boxB := readBox("B") // version 1（陈旧副本，模拟并发请求）

	// 请求 A 推进状态并写入成功。
	if err := boxA.Transition(domain.StatusLocated, now); err != nil {
		t.Fatalf("A transition: %v", err)
	}
	txA, err := repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin txA: %v", err)
	}
	if err := repo.UpdateBox(ctx, txA, boxA); err != nil {
		t.Fatalf("A update should succeed, got %v", err)
	}
	if err := txA.Commit(); err != nil {
		t.Fatalf("commit txA: %v", err)
	}

	// 请求 B 基于陈旧的 version=1 推进状态并写入，必须收到版本冲突。
	if err := boxB.Transition(domain.StatusLocated, now); err != nil {
		t.Fatalf("B transition: %v", err)
	}
	txB, err := repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin txB: %v", err)
	}
	err = repo.UpdateBox(ctx, txB, boxB)
	txB.Rollback()
	if !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("B update with stale version must return ErrVersionConflict, got %v", err)
	}

	// 验证先写入的数据被保留：状态与版本应为 A 的结果，而非被 B 覆盖。
	txVerify, err := repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin verify tx: %v", err)
	}
	defer txVerify.Rollback()
	persisted, err := repo.GetBoxByID(ctx, txVerify, "box-conflict")
	if err != nil {
		t.Fatalf("get persisted box: %v", err)
	}
	if persisted.Status != domain.StatusLocated {
		t.Fatalf("persisted status = %v, want LOCATED (first writer's data must be preserved)", persisted.Status)
	}
	if persisted.Version != boxA.Version {
		t.Fatalf("persisted version = %d, want %d (first writer's version must be preserved)", persisted.Version, boxA.Version)
	}
}

// TestUpdateBoxSucceedsOnFreshVersion 验证：基于最新版本写入不会误报冲突。
// 防止“加上版本校验后所有更新都失败”的相反 bug。
func TestUpdateBoxSucceedsOnFreshVersion(t *testing.T) {
	repo, db := setupBoxRepoTest(t)
	defer db.Close()
	ctx := context.Background()
	now := time.Now().UTC()

	box, err := domain.NewBox("box-fresh", "BOX002", "Box2", "Shelf2", now)
	if err != nil {
		t.Fatalf("new box: %v", err)
	}
	tx0, err := repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin tx0: %v", err)
	}
	if err := repo.CreateBox(ctx, tx0, box); err != nil {
		t.Fatalf("create box: %v", err)
	}
	if err := tx0.Commit(); err != nil {
		t.Fatalf("commit tx0: %v", err)
	}

	// 读取最新版本，推进并写入，应成功。
	tx1, err := repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin tx1: %v", err)
	}
	fresh, err := repo.GetBoxByID(ctx, tx1, "box-fresh")
	if err != nil {
		t.Fatalf("get box: %v", err)
	}
	if err := fresh.Transition(domain.StatusLocated, now); err != nil {
		t.Fatalf("transition: %v", err)
	}
	if err := repo.UpdateBox(ctx, tx1, fresh); err != nil {
		t.Fatalf("fresh update should succeed, got %v", err)
	}
	if err := tx1.Commit(); err != nil {
		t.Fatalf("commit tx1: %v", err)
	}

	// 连续第二次推进（基于最新版本），也应成功——证明没有把正常更新误判为冲突。
	tx2, err := repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin tx2: %v", err)
	}
	defer tx2.Rollback()
	fresh2, err := repo.GetBoxByID(ctx, tx2, "box-fresh")
	if err != nil {
		t.Fatalf("get box 2: %v", err)
	}
	if err := fresh2.Transition(domain.StatusPlanned, now); err != nil {
		t.Fatalf("transition 2: %v", err)
	}
	if err := repo.UpdateBox(ctx, tx2, fresh2); err != nil {
		t.Fatalf("second fresh update should succeed, got %v", err)
	}
}
