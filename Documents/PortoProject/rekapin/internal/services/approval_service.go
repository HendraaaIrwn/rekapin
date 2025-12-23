package services

import (
	"context"
	"time"

	"rekapin/internal/models"
	"rekapin/internal/repository"
)

type ApprovalService struct {
	repo      repository.Repository
	threshold int64
}

func NewApprovalService(repo repository.Repository, threshold int64) ApprovalService {
	return ApprovalService{repo: repo, threshold: threshold}
}

func (a ApprovalService) NeedsApproval(amount int64) bool {
	return amount >= a.threshold
}

func (a ApprovalService) CreatePending(ctx context.Context, transactionID, approverID string) (models.Approval, error) {
	approval := models.Approval{
		TransactionID: transactionID,
		ApproverID:    approverID,
		Status:        "pending",
		ApprovedAt:    time.Time{},
	}
	return a.repo.CreateApproval(ctx, approval)
}
