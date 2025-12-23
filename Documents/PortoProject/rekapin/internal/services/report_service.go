package services

import (
	"context"
	"time"

	"rekapin/internal/models"
	"rekapin/internal/repository"
)

type ReportSummary struct {
	WorkspaceID string `json:"workspace_id"`
	From        string `json:"from"`
	To          string `json:"to"`
	Income      int64  `json:"income"`
	Expense     int64  `json:"expense"`
	Count       int    `json:"count"`
}

type ReportService struct {
	repo repository.Repository
}

func NewReportService(repo repository.Repository) ReportService {
	return ReportService{repo: repo}
}

func (r ReportService) Summary(ctx context.Context, workspaceID string, from, to time.Time) (ReportSummary, error) {
	filter := repository.TransactionFilter{WorkspaceID: workspaceID, From: from, To: to}
	transactions, err := r.repo.ListTransactions(ctx, filter)
	if err != nil {
		return ReportSummary{}, err
	}

	var income int64
	var expense int64
	for _, txn := range transactions {
		switch txn.Type {
		case models.TransactionIncome:
			income += txn.Amount
		case models.TransactionExpense:
			expense += txn.Amount
		}
	}

	return ReportSummary{
		WorkspaceID: workspaceID,
		From:        from.Format("2006-01-02"),
		To:          to.Format("2006-01-02"),
		Income:      income,
		Expense:     expense,
		Count:       len(transactions),
	}, nil
}
