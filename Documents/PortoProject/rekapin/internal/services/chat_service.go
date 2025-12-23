package services

import (
	"context"
	"encoding/json"
	"time"

	"rekapin/internal/parse"
	"rekapin/internal/queue"
)

const (
	JobTypeOCR = "ocr_receipt"
)

type ChatService struct {
	transactions TransactionService
	queue        queue.Queue
}

func NewChatService(transactions TransactionService, queue queue.Queue) ChatService {
	return ChatService{transactions: transactions, queue: queue}
}

func (c ChatService) HandleMessage(ctx context.Context, msg ChatMessage) (ChatResponse, error) {
	if msg.OccurredAt.IsZero() {
		msg.OccurredAt = time.Now().UTC()
	}

	if msg.ReceiptURL != "" {
		txn, receipt, err := c.transactions.CreateDraftFromReceipt(ctx, msg.WorkspaceID, msg.UserID, msg.Source, msg.ReceiptURL)
		if err != nil {
			return ChatResponse{}, err
		}

		payload, _ := json.Marshal(map[string]string{
			"transaction_id": txn.ID,
			"receipt_id":     receipt.ID,
			"receipt_url":    receipt.FileURL,
		})
		_ = c.queue.Enqueue(ctx, queue.Job{Type: JobTypeOCR, Payload: payload})

		return ChatResponse{
			Message:     "Receipt received and queued for OCR.",
			Transaction: &txn,
			Receipt:     &receipt,
		}, nil
	}

	parsed, err := parse.ParseCommand(msg.Text, msg.OccurredAt)
	if err != nil {
		return ChatResponse{Message: "Could not parse amount. Please include amount in the message."}, nil
	}

	txn, err := c.transactions.CreateFromChat(ctx, ChatInput{
		WorkspaceID: msg.WorkspaceID,
		UserID:      msg.UserID,
		Source:      msg.Source,
		RawText:     msg.Text,
		Parsed:      parsed,
	})
	if err != nil {
		return ChatResponse{}, err
	}

	return ChatResponse{
		Message:     "Transaction recorded.",
		Transaction: &txn,
	}, nil
}
