package service

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"cryotransfer/internal/audit"
	"cryotransfer/internal/domain"
	"cryotransfer/internal/logging"
	"cryotransfer/internal/repository/sqlite"

	_ "modernc.org/sqlite"
)

func setupTestService(t *testing.T) (*TransferService, *sql.DB, string) {
	t.Helper()
	dbPath := t.TempDir() + "/test.db"
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	db.SetMaxOpenConns(1)
	if err := sqlite.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	repo := sqlite.NewRepository(db)
	auditSvc := audit.NewService(repo)
	logger := logging.NewJSONLogger(os.Stdout)
	svc := NewTransferService(repo, auditSvc, logger)
	return svc, db, dbPath
}

func TestFullBusinessChain(t *testing.T) {
	svc, db, dbPath := setupTestService(t)
	defer db.Close()
	ctx := context.Background()

	// 1. 创建冻存盒
	box, err := svc.CreateBox(ctx, BoxInput{ID: "box1", Barcode: "BOX001", Name: "Box1", Location: "Shelf1", Operator: "op"})
	if err != nil {
		t.Fatalf("create box: %v", err)
	}
	if box.Status != domain.StatusDraft {
		t.Fatalf("box status = %v, want DRAFT", box.Status)
	}

	// 2. 注册样本管
	tube, err := svc.RegisterSample(ctx, TubeInput{ID: "tube1", BoxID: "box1", Barcode: "TUBE001", SampleType: "blood", Operator: "op"})
	if err != nil {
		t.Fatalf("register sample: %v", err)
	}
	if tube.BoxID != "box1" {
		t.Fatalf("tube box id = %s", tube.BoxID)
	}

	// 3. 定位冻存盒
	box, err = svc.LocateBox(ctx, "box1", "op")
	if err != nil {
		t.Fatalf("locate box: %v", err)
	}
	if box.Status != domain.StatusLocated {
		t.Fatalf("box status after locate = %v", box.Status)
	}

	// 4. 制定转运计划
	planStart := time.Now().UTC().Add(-time.Hour)
	planEnd := time.Now().UTC().Add(time.Hour)
	container, err := svc.CreateTransferPlan(ctx, PlanInput{ContainerID: "cont1", ContainerCode: "CONT001", BoxIDs: []string{"box1"}, PlanStartAt: planStart, PlanEndAt: planEnd, Operator: "op"})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	if container.Status != domain.StatusPlanned {
		t.Fatalf("container status after plan = %v, want PLANNED", container.Status)
	}

	// 5. 创建并绑定温度记录仪
	logger, err := svc.CreateLogger(ctx, LoggerInput{ID: "logger1", Serial: "LOG001", MinTemp: -80, MaxTemp: -60, Operator: "op"})
	if err != nil {
		t.Fatalf("create logger: %v", err)
	}
	err = svc.BindLogger(ctx, "cont1", "logger1", "op")
	if err != nil {
		t.Fatalf("bind logger: %v", err)
	}

	// 6. 创建交接单并确认
	handover, err := svc.CreateHandover(ctx, HandoverInput{ID: "hand1", ContainerID: "cont1", Operator: "op", Notes: "交接"})
	if err != nil {
		t.Fatalf("create handover: %v", err)
	}
	handover, err = svc.ConfirmHandover(ctx, "hand1", "reviewer")
	if err != nil {
		t.Fatalf("confirm handover: %v", err)
	}
	if handover.Status != domain.StatusConfirmed {
		t.Fatalf("handover status = %v", handover.Status)
	}

	// 7. 出库交接
	if err := svc.OutboundContainer(ctx, "cont1", "op"); err != nil {
		t.Fatalf("outbound: %v", err)
	}

	// 8. 途中温度采集（正常）
	if err := svc.RecordTemperature(ctx, "cont1", "rd1", -70, "op"); err != nil {
		t.Fatalf("record temp: %v", err)
	}

	// 9. 回库复核（需要扫描盒条码）
	if err := svc.ReturnContainer(ctx, "cont1", "BOX001", "op"); err != nil {
		t.Fatalf("return: %v", err)
	}

	tx, err := svc.repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin verification tx: %v", err)
	}
	defer tx.Rollback()
	container, err = svc.repo.GetContainerByID(ctx, tx, "cont1")
	if err != nil || container.Status != domain.StatusReturned {
		t.Fatalf("container after return = %+v, err=%v", container, err)
	}
	box, err = svc.repo.GetBoxByID(ctx, tx, "box1")
	if err != nil || box.Status != domain.StatusReturned {
		t.Fatalf("box after return = %+v, err=%v", box, err)
	}
	tube, err = svc.repo.GetTubeByID(ctx, tx, "tube1")
	if err != nil || tube.Status != domain.StatusReturned {
		t.Fatalf("tube after return = %+v, err=%v", tube, err)
	}
	logger, err = svc.repo.GetLoggerByID(ctx, tx, "logger1")
	if err != nil || logger.Status != domain.StatusReturned {
		t.Fatalf("logger after return = %+v, err=%v", logger, err)
	}
	handover, err = svc.repo.GetHandoverByID(ctx, tx, "hand1")
	if err != nil || handover.Status != domain.StatusCompleted {
		t.Fatalf("handover after return = %+v, err=%v", handover, err)
	}

	// 验证数据库持久化
	_ = dbPath
}

func prepareOutboundTransfer(t *testing.T, svc *TransferService, suffix string) (containerID, boxID, boxBarcode string) {
	t.Helper()
	ctx := context.Background()
	boxID = "box_" + suffix
	boxBarcode = "BOX_" + suffix
	containerID = "container_" + suffix
	if _, err := svc.CreateBox(ctx, BoxInput{ID: boxID, Barcode: boxBarcode, Name: "Box " + suffix, Location: "Shelf", Operator: "op"}); err != nil {
		t.Fatalf("create box: %v", err)
	}
	if _, err := svc.RegisterSample(ctx, TubeInput{ID: "tube_" + suffix, BoxID: boxID, Barcode: "TUBE_" + suffix, SampleType: "blood", Operator: "op"}); err != nil {
		t.Fatalf("create tube: %v", err)
	}
	if _, err := svc.LocateBox(ctx, boxID, "op"); err != nil {
		t.Fatalf("locate box: %v", err)
	}
	if _, err := svc.CreateTransferPlan(ctx, PlanInput{
		ContainerID: containerID, ContainerCode: "CODE_" + suffix, BoxIDs: []string{boxID},
		PlanStartAt: time.Now().UTC().Add(-time.Hour), PlanEndAt: time.Now().UTC().Add(time.Hour), Operator: "op",
	}); err != nil {
		t.Fatalf("create plan: %v", err)
	}
	logger, err := svc.CreateLogger(ctx, LoggerInput{ID: "logger_" + suffix, Serial: "SERIAL_" + suffix, MinTemp: -80, MaxTemp: -60, Operator: "op"})
	if err != nil {
		t.Fatalf("create logger: %v", err)
	}
	if err := svc.BindLogger(ctx, containerID, logger.ID, "op"); err != nil {
		t.Fatalf("bind logger: %v", err)
	}
	handoverID := "handover_" + suffix
	if _, err := svc.CreateHandover(ctx, HandoverInput{ID: handoverID, ContainerID: containerID, Operator: "op"}); err != nil {
		t.Fatalf("create handover: %v", err)
	}
	if _, err := svc.ConfirmHandover(ctx, handoverID, "reviewer"); err != nil {
		t.Fatalf("confirm handover: %v", err)
	}
	if err := svc.OutboundContainer(ctx, containerID, "op"); err != nil {
		t.Fatalf("outbound: %v", err)
	}
	return containerID, boxID, boxBarcode
}

func TestTemperatureViolationPersistsFailureEvidence(t *testing.T) {
	svc, db, _ := setupTestService(t)
	defer db.Close()
	ctx := context.Background()
	containerID, _, _ := prepareOutboundTransfer(t, svc, "violation")

	err := svc.RecordTemperature(ctx, containerID, "reading_violation", -50, "op")
	if !errors.Is(err, domain.ErrTemperatureViolation) {
		t.Fatalf("record violation error = %v, want ErrTemperatureViolation", err)
	}

	tx, err := svc.repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin verification tx: %v", err)
	}
	defer tx.Rollback()
	container, err := svc.repo.GetContainerByID(ctx, tx, containerID)
	if err != nil || container.Status != domain.StatusFailed {
		t.Fatalf("container after violation = %+v, err=%v", container, err)
	}
	readings, err := svc.repo.ListTemperatureReadingsByContainer(ctx, tx, containerID)
	if err != nil || len(readings) != 1 || readings[0].ID != "reading_violation" {
		t.Fatalf("persisted violation readings = %+v, err=%v", readings, err)
	}
	logs, err := svc.repo.ListAuditLogs(ctx, tx, map[string]interface{}{"object_type": "container", "object_id": containerID}, 100, 0)
	if err != nil {
		t.Fatalf("list audits: %v", err)
	}
	foundViolation := false
	for _, log := range logs {
		if log.Action == "temperature_violation" {
			foundViolation = true
		}
	}
	if !foundViolation {
		t.Fatal("temperature violation audit was not persisted")
	}
}

func TestReturnRejectsBoxFromAnotherContainer(t *testing.T) {
	svc, db, _ := setupTestService(t)
	defer db.Close()
	ctx := context.Background()
	firstContainer, _, _ := prepareOutboundTransfer(t, svc, "first")
	secondContainer, _, secondBarcode := prepareOutboundTransfer(t, svc, "second")
	if err := svc.RecordTemperature(ctx, firstContainer, "reading_first", -70, "op"); err != nil {
		t.Fatalf("record first temperature: %v", err)
	}
	if err := svc.RecordTemperature(ctx, secondContainer, "reading_second", -70, "op"); err != nil {
		t.Fatalf("record second temperature: %v", err)
	}

	err := svc.ReturnContainer(ctx, firstContainer, secondBarcode, "op")
	if !errors.Is(err, domain.ErrConstraintViolation) {
		t.Fatalf("return with unrelated box error = %v, want constraint violation", err)
	}
	tx, err := svc.repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin verification tx: %v", err)
	}
	defer tx.Rollback()
	container, err := svc.repo.GetContainerByID(ctx, tx, firstContainer)
	if err != nil || container.Status != domain.StatusInTransit {
		t.Fatalf("first container changed after rejected return = %+v, err=%v", container, err)
	}
}

func TestTransactionRollbackOnFailure(t *testing.T) {
	svc, db, _ := setupTestService(t)
	defer db.Close()
	ctx := context.Background()

	// 创建一个盒，但后续操作故意失败
	_, err := svc.CreateBox(ctx, BoxInput{ID: "box_rollback", Barcode: "BOX_RB", Name: "BoxRB", Location: "L", Operator: "op"})
	if err != nil {
		t.Fatalf("create box: %v", err)
	}

	// 尝试注册样本管时使用一个不存在的盒，应回滚且不留下 tube
	_, err = svc.RegisterSample(ctx, TubeInput{ID: "tube_rb", BoxID: "nonexistent", Barcode: "TUBE_RB", SampleType: "blood", Operator: "op"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	// 验证 tube 未被创建
	tx, _ := svc.repo.BeginTx(ctx)
	defer tx.Rollback()
	_, err = svc.repo.GetTubeByID(ctx, tx, "tube_rb")
	if err != domain.ErrNotFound {
		t.Fatalf("tube should not exist, got err=%v", err)
	}
	tx.Commit()
}

func TestRestartRecovery(t *testing.T) {
	// 使用临时数据库，先创建并提交一些数据，然后关闭数据库重新打开，验证恢复。
	svc, db, dbPath := setupTestService(t)
	ctx := context.Background()
	// 创建盒和管
	_, err := svc.CreateBox(ctx, BoxInput{ID: "box_recover", Barcode: "BOX_REC", Name: "BoxRec", Location: "L", Operator: "op"})
	if err != nil {
		t.Fatalf("create box: %v", err)
	}
	_, err = svc.RegisterSample(ctx, TubeInput{ID: "tube_recover", BoxID: "box_recover", Barcode: "TUBE_REC", SampleType: "blood", Operator: "op"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	db.Close()

	// 重新打开同一 db 文件
	db2, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer db2.Close()
	if err := sqlite.Migrate(db2); err != nil {
		t.Fatalf("migrate reopen: %v", err)
	}
	repo2 := sqlite.NewRepository(db2)
	auditSvc2 := audit.NewService(repo2)
	svc2 := NewTransferService(repo2, auditSvc2, logging.NewJSONLogger(os.Stdout))

	// 验证数据存在
	tx, _ := svc2.repo.BeginTx(ctx)
	box, err := svc2.repo.GetBoxByID(ctx, tx, "box_recover")
	if err != nil {
		t.Fatalf("box not recovered: %v", err)
	}
	if box.Barcode != "BOX_REC" {
		t.Fatalf("box barcode mismatch")
	}
	tube, err := svc2.repo.GetTubeByID(ctx, tx, "tube_recover")
	if err != nil {
		t.Fatalf("tube not recovered: %v", err)
	}
	if tube.BoxID != "box_recover" {
		t.Fatalf("tube box mismatch")
	}
	tx.Commit()
}

func TestAtomicBatchOperation(t *testing.T) {
	// 测试批量操作原子性：如果其中一个盒状态不对，整个计划制定失败，不应留下部分关联。
	svc, db, _ := setupTestService(t)
	defer db.Close()
	ctx := context.Background()
	// 创建两个盒，一个定位，一个未定位
	_, _ = svc.CreateBox(ctx, BoxInput{ID: "box_a", Barcode: "BOX_A", Name: "A", Location: "L", Operator: "op"})
	_, _ = svc.CreateBox(ctx, BoxInput{ID: "box_b", Barcode: "BOX_B", Name: "B", Location: "L", Operator: "op"})
	// 只定位 box_a
	_, err := svc.LocateBox(ctx, "box_a", "op")
	if err != nil {
		t.Fatalf("locate a: %v", err)
	}
	// 制定计划包含未定位的 box_b，应失败
	_, err = svc.CreateTransferPlan(ctx, PlanInput{ContainerID: "cont_atomic", ContainerCode: "CONT_ATOM", BoxIDs: []string{"box_a", "box_b"}, PlanStartAt: time.Now(), PlanEndAt: time.Now().Add(time.Hour), Operator: "op"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// 验证没有容器被创建
	tx, _ := svc.repo.BeginTx(ctx)
	_, err = svc.repo.GetContainerByID(ctx, tx, "cont_atomic")
	if err != domain.ErrNotFound {
		t.Fatalf("container should not exist, err=%v", err)
	}
	tx.Commit()
}

// TestBoxesAndTubesAdvanceToInTransitOnFirstTemperature 锁定用户反馈的关键不变式：
// 转运箱首条正常温度记录后，关联冻存盒与样本管必须与转运箱同步进入运输中，
// 而不是盒停留在计划中、仅容器进入运输中。
func TestBoxesAndTubesAdvanceToInTransitOnFirstTemperature(t *testing.T) {
	svc, db, _ := setupTestService(t)
	defer db.Close()
	ctx := context.Background()
	containerID, boxID, _ := prepareOutboundTransfer(t, svc, "adv")

	// 出库后容器处于 OUTBOUND，盒与样本管仍为 PLANNED，等待首条有效温度记录。
	if err := svc.RecordTemperature(ctx, containerID, "rd_adv", -70, "op"); err != nil {
		t.Fatalf("record temperature: %v", err)
	}

	tx, err := svc.repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin verify tx: %v", err)
	}
	defer tx.Rollback()

	container, err := svc.repo.GetContainerByID(ctx, tx, containerID)
	if err != nil || container.Status != domain.StatusInTransit {
		t.Fatalf("container = %+v err=%v, want IN_TRANSIT", container, err)
	}
	box, err := svc.repo.GetBoxByID(ctx, tx, boxID)
	if err != nil || box.Status != domain.StatusInTransit {
		t.Fatalf("box = %+v err=%v, want IN_TRANSIT", box, err)
	}
	tubes, err := svc.repo.ListTubesByBoxID(ctx, tx, boxID)
	if err != nil {
		t.Fatalf("list tubes: %v", err)
	}
	if len(tubes) == 0 {
		t.Fatal("expected at least one tube")
	}
	for _, tube := range tubes {
		if tube.Status != domain.StatusInTransit {
			t.Fatalf("tube %s = %v, want IN_TRANSIT", tube.ID, tube.Status)
		}
	}
}

// TestEmptyBoxAdvancesThroughReturn 验证无样本管的空盒也能随转运箱在同一业务节点推进，
// 覆盖通过 container_boxes 直接枚举关联盒（而非经由样本管间接发现）的实现路径。
func TestEmptyBoxAdvancesThroughReturn(t *testing.T) {
	svc, db, _ := setupTestService(t)
	defer db.Close()
	ctx := context.Background()

	boxID := "box_empty"
	boxBarcode := "BOX_EMPTY"
	if _, err := svc.CreateBox(ctx, BoxInput{ID: boxID, Barcode: boxBarcode, Name: "Empty", Location: "Shelf", Operator: "op"}); err != nil {
		t.Fatalf("create box: %v", err)
	}
	// 注意：不注册任何样本管，制造空盒场景。
	if _, err := svc.LocateBox(ctx, boxID, "op"); err != nil {
		t.Fatalf("locate box: %v", err)
	}
	containerID := "container_empty"
	planStart := time.Now().UTC().Add(-time.Hour)
	planEnd := time.Now().UTC().Add(time.Hour)
	if _, err := svc.CreateTransferPlan(ctx, PlanInput{
		ContainerID: containerID, ContainerCode: "CONT_EMPTY", BoxIDs: []string{boxID},
		PlanStartAt: planStart, PlanEndAt: planEnd, Operator: "op",
	}); err != nil {
		t.Fatalf("create plan: %v", err)
	}
	if _, err := svc.CreateLogger(ctx, LoggerInput{ID: "logger_empty", Serial: "SERIAL_EMPTY", MinTemp: -80, MaxTemp: -60, Operator: "op"}); err != nil {
		t.Fatalf("create logger: %v", err)
	}
	if err := svc.BindLogger(ctx, containerID, "logger_empty", "op"); err != nil {
		t.Fatalf("bind logger: %v", err)
	}
	if _, err := svc.CreateHandover(ctx, HandoverInput{ID: "handover_empty", ContainerID: containerID, Operator: "op"}); err != nil {
		t.Fatalf("create handover: %v", err)
	}
	if _, err := svc.ConfirmHandover(ctx, "handover_empty", "reviewer"); err != nil {
		t.Fatalf("confirm handover: %v", err)
	}
	if err := svc.OutboundContainer(ctx, containerID, "op"); err != nil {
		t.Fatalf("outbound: %v", err)
	}

	// 首条正常温度记录后空盒应进入运输中。
	if err := svc.RecordTemperature(ctx, containerID, "rd_empty", -70, "op"); err != nil {
		t.Fatalf("record temperature: %v", err)
	}
	tx, err := svc.repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin verify tx: %v", err)
	}
	box, err := svc.repo.GetBoxByID(ctx, tx, boxID)
	if err != nil || box.Status != domain.StatusInTransit {
		t.Fatalf("empty box after temperature = %+v err=%v, want IN_TRANSIT", box, err)
	}
	tx.Rollback()

	// 空盒也能完成回库复核。
	if err := svc.ReturnContainer(ctx, containerID, boxBarcode, "op"); err != nil {
		t.Fatalf("return: %v", err)
	}
	tx, err = svc.repo.BeginTx(ctx)
	if err != nil {
		t.Fatalf("begin verify tx: %v", err)
	}
	defer tx.Rollback()
	box, err = svc.repo.GetBoxByID(ctx, tx, boxID)
	if err != nil || box.Status != domain.StatusReturned {
		t.Fatalf("empty box after return = %+v err=%v, want RETURNED", box, err)
	}
	container, err := svc.repo.GetContainerByID(ctx, tx, containerID)
	if err != nil || container.Status != domain.StatusReturned {
		t.Fatalf("container after return = %+v err=%v, want RETURNED", container, err)
	}
}
