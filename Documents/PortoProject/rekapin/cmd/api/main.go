package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rekapin/internal/config"
	"rekapin/internal/httpserver"
	"rekapin/internal/logger"
	"rekapin/internal/queue"
	"rekapin/internal/repository/memory"
	"rekapin/internal/services"
	"rekapin/internal/worker"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.Env)
	repo := memory.New()
	q := queue.NewMemoryQueue(200)

	approvals := services.NewApprovalService(repo, cfg.ApprovalThreshold)
	confidence := services.NewConfidenceService()
	dedupe := services.NewDedupeService(repo, cfg.DuplicateWindowDays)
	audit := services.NewAuditService(repo)
	transactions := services.NewTransactionService(repo, approvals, confidence, dedupe, audit)
	chat := services.NewChatService(transactions, q)
	reports := services.NewReportService(repo)

	srv := httpserver.New(cfg, log, repo, chat, reports)

	workerCtx, workerCancel := context.WithCancel(context.Background())
	if cfg.InlineWorker {
		ocr := services.NewMockOCRService()
		w := worker.New(log, q, transactions, ocr)
		go func() {
			if err := w.Run(workerCtx); err != nil {
				log.Errorf("worker stopped: %v", err)
			}
		}()
	}

	httpServer := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-shutdownCtx.Done()
		workerCancel()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(ctx)
	}()

	log.Infof("api listening on :%s", cfg.HTTPPort)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Errorf("server error: %v", err)
	}
}
