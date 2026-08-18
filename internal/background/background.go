package background

import (
	"context"
	"database/sql"
	"time"

	"cryotransfer/internal/audit"
	"cryotransfer/internal/domain"
	"cryotransfer/internal/logging"
	"cryotransfer/internal/repository"
)

// OverdueScanner 后台任务：扫描超时未回库的转运箱，标记为 Overdue 并记录审计。
type OverdueScanner struct {
	repo      repository.Repository
	audit     *audit.Service
	logger    *logging.Logger
	interval  time.Duration
}

func NewOverdueScanner(repo repository.Repository, auditSvc *audit.Service, logger *logging.Logger, interval time.Duration) *OverdueScanner {
	return &OverdueScanner{repo: repo, audit: auditSvc, logger: logger, interval: interval}
}

func (s *OverdueScanner) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.scan(ctx)
		}
	}
}

func (s *OverdueScanner) scan(ctx context.Context) {
	now := time.Now().UTC()
	// 查询超过计划转运时长且未回库的转运箱
	type dbProvider interface {
		GetDB() *sql.DB
	}
	dp, ok := s.repo.(dbProvider)
	if !ok {
		s.logger.Error("repository does not expose DB for background scan")
		return
	}
	db := dp.GetDB()
	rows, err := db.QueryContext(ctx, `SELECT id FROM containers WHERE status NOT IN ('COMPLETED','CANCELLED','FAILED','RETURNED') AND plan_end_at IS NOT NULL AND plan_end_at < ?`, now)
	if err != nil {
		s.logger.Error("background scan query failed", "error", err)
		return
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			s.logger.Error("scan row error", "error", err)
			continue
		}
		ids = append(ids, id)
	}
	for _, id := range ids {
		// 更新状态为 Overdue（如果没有更合适的领域状态，我们使用一个扩展状态）
		tx, err := s.repo.BeginTx(ctx)
		if err != nil {
			s.logger.Error("begin tx failed for overdue", "error", err, "container_id", id)
			continue
		}
		container, err := s.repo.GetContainerByID(ctx, tx, id)
		if err != nil {
			tx.Rollback()
			continue
		}
		// 引入一个自定义状态 Overdue 但领域状态枚举中没有，这里直接更新数据库状态，绕过领域。为保持一致性，我们使用一个特殊的领域方法。
		// 简化：将状态更新为 Failed，并记录审计。实际可以引入 Overdue 状态到枚举。
		container.Status = domain.StatusOverdue
		container.Version++
		container.UpdatedAt = now
		if err := s.repo.UpdateContainer(ctx, tx, container); err != nil {
			tx.Rollback()
			continue
		}
		s.audit.Log(ctx, "container", container.ID, "overdue_scan", "system", map[string]interface{}{"reason": "exceeded planned duration"})
		tx.Commit()
	}
}
