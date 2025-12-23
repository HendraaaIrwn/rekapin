package worker

import (
	"context"
	"encoding/json"
	"errors"

	"rekapin/internal/logger"
	"rekapin/internal/queue"
	"rekapin/internal/services"
)

type Worker struct {
	log          *logger.Logger
	queue        queue.Queue
	transactions services.TransactionService
	ocr          services.OCRService
}

func New(log *logger.Logger, queue queue.Queue, transactions services.TransactionService, ocr services.OCRService) *Worker {
	return &Worker{log: log, queue: queue, transactions: transactions, ocr: ocr}
}

func (w *Worker) Run(ctx context.Context) error {
	w.log.Infof("worker started")
	return w.queue.Subscribe(ctx, w.handleJob)
}

func (w *Worker) handleJob(ctx context.Context, job queue.Job) error {
	switch job.Type {
	case services.JobTypeOCR:
		return w.handleOCR(ctx, job)
	default:
		return errors.New("unknown job type")
	}
}

func (w *Worker) handleOCR(ctx context.Context, job queue.Job) error {
	var payload struct {
		TransactionID string `json:"transaction_id"`
		ReceiptID     string `json:"receipt_id"`
		ReceiptURL    string `json:"receipt_url"`
	}
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return err
	}

	result, err := w.ocr.Extract(ctx, payload.ReceiptURL)
	if err != nil {
		return err
	}

	_, err = w.transactions.ApplyOCRResult(ctx, payload.TransactionID, payload.ReceiptID, result)
	if err != nil {
		return err
	}

	w.log.Infof("ocr applied to transaction %s", payload.TransactionID)
	return nil
}
