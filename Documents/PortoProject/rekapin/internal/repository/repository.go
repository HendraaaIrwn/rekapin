package repository

import (
	"context"
	"errors"
	"time"

	"rekapin/internal/models"
)

var ErrNotFound = errors.New("not found")

type TransactionFilter struct {
	WorkspaceID   string
	From          time.Time
	To            time.Time
	CategoryID    string
	PaymentMethod string
	Status        string
	Limit         int
}

type Repository interface {
	CreateWorkspace(ctx context.Context, workspace models.Workspace) (models.Workspace, error)

	CreateTransaction(ctx context.Context, txn models.Transaction) (models.Transaction, error)
	UpdateTransaction(ctx context.Context, txn models.Transaction) (models.Transaction, error)
	GetTransaction(ctx context.Context, id string) (models.Transaction, error)
	ListTransactions(ctx context.Context, filter TransactionFilter) ([]models.Transaction, error)

	CreateReceipt(ctx context.Context, receipt models.Receipt) (models.Receipt, error)
	UpdateReceipt(ctx context.Context, receipt models.Receipt) (models.Receipt, error)
	GetReceipt(ctx context.Context, id string) (models.Receipt, error)

	CreateApproval(ctx context.Context, approval models.Approval) (models.Approval, error)

	CreateAuditLog(ctx context.Context, log models.AuditLog) error
}
