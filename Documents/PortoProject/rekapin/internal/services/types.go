package services

import (
	"time"

	"rekapin/internal/models"
)

type ChatMessage struct {
	WorkspaceID string
	UserID      string
	Source      string
	Text        string
	ReceiptURL  string
	OccurredAt  time.Time
}

type ChatResponse struct {
	Message     string
	Transaction *models.Transaction
	Receipt     *models.Receipt
}

type OCRResult struct {
	Text       string
	JSON       string
	Amount     int64
	Confidence int
	Merchant   string
}
