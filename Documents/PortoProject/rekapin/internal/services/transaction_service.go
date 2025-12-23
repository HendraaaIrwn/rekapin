package services

import (
	"context"
	"time"

	"rekapin/internal/models"
	"rekapin/internal/parse"
	"rekapin/internal/repository"
)

type TransactionService struct {
	repo       repository.Repository
	approvals  ApprovalService
	confidence ConfidenceService
	dedupe     DedupeService
	audit      AuditService
}

func NewTransactionService(repo repository.Repository, approvals ApprovalService, confidence ConfidenceService, dedupe DedupeService, audit AuditService) TransactionService {
	return TransactionService{
		repo:       repo,
		approvals:  approvals,
		confidence: confidence,
		dedupe:     dedupe,
		audit:      audit,
	}
}

type ChatInput struct {
	WorkspaceID string
	UserID      string
	Source      string
	RawText     string
	Parsed      parse.ParsedCommand
}

func (s TransactionService) CreateFromChat(ctx context.Context, input ChatInput) (models.Transaction, error) {
	status := models.StatusConfirmed
	if s.approvals.NeedsApproval(input.Parsed.Amount) {
		status = models.StatusPendingApproval
	}

	txn := models.Transaction{
		WorkspaceID:     input.WorkspaceID,
		Type:            input.Parsed.Type,
		Amount:          input.Parsed.Amount,
		CategoryID:      input.Parsed.Category,
		PaymentMethod:   input.Parsed.PaymentMethod,
		OccurredAt:      input.Parsed.OccurredAt,
		Note:            input.Parsed.Note,
		Status:          status,
		ConfidenceScore: s.confidence.ScoreChat(),
		Source:          input.Source,
	}

	if result, err := s.dedupe.Check(ctx, input.WorkspaceID, input.Parsed.Amount, input.Parsed.OccurredAt); err == nil && result.Duplicate {
		txn.Note = txn.Note + " (possible duplicate of " + result.MatchID + ")"
	}

	created, err := s.repo.CreateTransaction(ctx, txn)
	if err != nil {
		return models.Transaction{}, err
	}

	if status == models.StatusPendingApproval {
		_, _ = s.approvals.CreatePending(ctx, created.ID, "")
	}

	_ = s.audit.Record(ctx, input.WorkspaceID, input.UserID, "transaction.created", created.ID, input.RawText)
	return created, nil
}

func (s TransactionService) CreateDraftFromReceipt(ctx context.Context, workspaceID, userID, source, receiptURL string) (models.Transaction, models.Receipt, error) {
	txn := models.Transaction{
		WorkspaceID:     workspaceID,
		Type:            models.TransactionExpense,
		Amount:          0,
		CategoryID:      "lainnya",
		PaymentMethod:   "cash",
		OccurredAt:      time.Now().UTC(),
		Note:            "receipt upload",
		Status:          models.StatusDraft,
		ConfidenceScore: 0,
		Source:          source,
	}

	created, err := s.repo.CreateTransaction(ctx, txn)
	if err != nil {
		return models.Transaction{}, models.Receipt{}, err
	}

	receipt := models.Receipt{
		TransactionID: created.ID,
		FileURL:       receiptURL,
	}

	createdReceipt, err := s.repo.CreateReceipt(ctx, receipt)
	if err != nil {
		return models.Transaction{}, models.Receipt{}, err
	}

	_ = s.audit.Record(ctx, workspaceID, userID, "receipt.uploaded", created.ID, receiptURL)
	return created, createdReceipt, nil
}

func (s TransactionService) ApplyOCRResult(ctx context.Context, transactionID, receiptID string, result OCRResult) (models.Transaction, error) {
	txn, err := s.repo.GetTransaction(ctx, transactionID)
	if err != nil {
		return models.Transaction{}, err
	}

	receipt, err := s.repo.GetReceipt(ctx, receiptID)
	if err != nil {
		return models.Transaction{}, err
	}

	receipt.OCRText = result.Text
	receipt.OCRJSON = result.JSON
	_, _ = s.repo.UpdateReceipt(ctx, receipt)

	txn.Amount = result.Amount
	txn.ConfidenceScore = s.confidence.ScoreOCR(result.Confidence)
	if s.approvals.NeedsApproval(result.Amount) {
		txn.Status = models.StatusPendingApproval
	} else {
		txn.Status = models.StatusConfirmed
	}

	updated, err := s.repo.UpdateTransaction(ctx, txn)
	if err != nil {
		return models.Transaction{}, err
	}

	return updated, nil
}
