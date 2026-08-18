package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cryotransfer/internal/audit"
	"cryotransfer/internal/background"
	"cryotransfer/internal/config"
	"cryotransfer/internal/httpapi"
	"cryotransfer/internal/logging"
	"cryotransfer/internal/repository/sqlite"
	"cryotransfer/internal/service"

	_ "modernc.org/sqlite"
)

func main() {
	cfg := config.Load()

	logger := logging.NewJSONLogger(os.Stdout)
	logger.Info("starting cryotransfer service", "port", cfg.Port, "db_path", cfg.DBPath)

	// 打开 SQLite 数据库（真实文件）
	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		logger.Fatal("failed to open database", "error", err)
	}
	defer db.Close()

	// 配置连接池
	db.SetMaxOpenConns(1) // SQLite 建议单写连接，避免锁冲突
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	// 初始化 schema
	if err := sqlite.Migrate(db); err != nil {
		logger.Fatal("failed to migrate database", "error", err)
	}

	// 构造仓储
	repo := sqlite.NewRepository(db)

	// 审计服务
	auditService := audit.NewService(repo)

	// 业务服务
	svc := service.NewTransferService(repo, auditService, logger)

	// 后台任务
	bg := background.NewOverdueScanner(repo, auditService, logger, 5*time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go bg.Run(ctx)

	// HTTP 路由
	router := httpapi.NewRouter(svc, auditService, logger)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 优雅关闭
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, syscall.SIGINT, syscall.SIGTERM)
		<-sigint
		logger.Info("shutting down server...")
		cancel()
		ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()
		if err := srv.Shutdown(ctxShutdown); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
		}
	}()

	logger.Info("server listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("server failed", "error", err)
	}
	logger.Info("server stopped")
	_ = fmt.Sprintf
}
