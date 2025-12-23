package services

import (
	"context"
	"time"

	"rekapin/internal/repository"
)

type DedupeService struct {
	repo   repository.Repository
	window time.Duration
}

func NewDedupeService(repo repository.Repository, windowDays int) DedupeService {
	window := time.Duration(windowDays) * 24 * time.Hour
	if window <= 0 {
		window = 7 * 24 * time.Hour
	}
	return DedupeService{repo: repo, window: window}
}

type DedupeResult struct {
	Duplicate bool
	MatchID   string
}

func (d DedupeService) Check(ctx context.Context, workspaceID string, amount int64, occurredAt time.Time) (DedupeResult, error) {
	filter := repository.TransactionFilter{
		WorkspaceID: workspaceID,
		From:        occurredAt.Add(-d.window),
		To:          occurredAt.Add(d.window),
		Limit:       100,
	}
	transactions, err := d.repo.ListTransactions(ctx, filter)
	if err != nil {
		return DedupeResult{}, err
	}

	for _, txn := range transactions {
		if txn.Amount == amount {
			return DedupeResult{Duplicate: true, MatchID: txn.ID}, nil
		}
	}
	return DedupeResult{}, nil
}
