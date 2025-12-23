package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"rekapin/internal/config"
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

	ocr := services.NewMockOCRService()
	w := worker.New(log, q, transactions, ocr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := w.Run(ctx); err != nil {
		log.Errorf("worker error: %v", err)
	}
}
