package memory

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"rekapin/internal/models"
	"rekapin/internal/repository"
)

type Repository struct {
	mu           sync.Mutex
	seq          int64
	workspaces   map[string]models.Workspace
	transactions map[string]models.Transaction
	receipts     map[string]models.Receipt
	approvals    map[string]models.Approval
	auditLogs    []models.AuditLog
}

func New() *Repository {
	return &Repository{
		workspaces:   make(map[string]models.Workspace),
		transactions: make(map[string]models.Transaction),
		receipts:     make(map[string]models.Receipt),
		approvals:    make(map[string]models.Approval),
		auditLogs:    make([]models.AuditLog, 0),
	}
}

func (r *Repository) CreateWorkspace(ctx context.Context, workspace models.Workspace) (models.Workspace, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if workspace.ID == "" {
		workspace.ID = r.nextID("ws")
	}
	r.workspaces[workspace.ID] = workspace
	return workspace, nil
}

func (r *Repository) CreateTransaction(ctx context.Context, txn models.Transaction) (models.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if txn.ID == "" {
		txn.ID = r.nextID("txn")
	}
	now := time.Now().UTC()
	if txn.CreatedAt.IsZero() {
		txn.CreatedAt = now
	}
	txn.UpdatedAt = now
	r.transactions[txn.ID] = txn
	return txn, nil
}

func (r *Repository) UpdateTransaction(ctx context.Context, txn models.Transaction) (models.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.transactions[txn.ID]; !ok {
		return models.Transaction{}, repository.ErrNotFound
	}
	txn.UpdatedAt = time.Now().UTC()
	r.transactions[txn.ID] = txn
	return txn, nil
}

func (r *Repository) GetTransaction(ctx context.Context, id string) (models.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	txn, ok := r.transactions[id]
	if !ok {
		return models.Transaction{}, repository.ErrNotFound
	}
	return txn, nil
}

func (r *Repository) ListTransactions(ctx context.Context, filter repository.TransactionFilter) ([]models.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	results := make([]models.Transaction, 0)
	for _, txn := range r.transactions {
		if filter.WorkspaceID != "" && txn.WorkspaceID != filter.WorkspaceID {
			continue
		}
		if !filter.From.IsZero() && txn.OccurredAt.Before(filter.From) {
			continue
		}
		if !filter.To.IsZero() && txn.OccurredAt.After(filter.To) {
			continue
		}
		if filter.CategoryID != "" && txn.CategoryID != filter.CategoryID {
			continue
		}
		if filter.PaymentMethod != "" && txn.PaymentMethod != filter.PaymentMethod {
			continue
		}
		if filter.Status != "" && string(txn.Status) != filter.Status {
			continue
		}
		results = append(results, txn)
		if filter.Limit > 0 && len(results) >= filter.Limit {
			break
		}
	}
	return results, nil
}

func (r *Repository) CreateReceipt(ctx context.Context, receipt models.Receipt) (models.Receipt, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if receipt.ID == "" {
		receipt.ID = r.nextID("rcpt")
	}
	now := time.Now().UTC()
	if receipt.CreatedAt.IsZero() {
		receipt.CreatedAt = now
	}
	receipt.UpdatedAt = now
	r.receipts[receipt.ID] = receipt
	return receipt, nil
}

func (r *Repository) UpdateReceipt(ctx context.Context, receipt models.Receipt) (models.Receipt, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.receipts[receipt.ID]; !ok {
		return models.Receipt{}, repository.ErrNotFound
	}
	receipt.UpdatedAt = time.Now().UTC()
	r.receipts[receipt.ID] = receipt
	return receipt, nil
}

func (r *Repository) GetReceipt(ctx context.Context, id string) (models.Receipt, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	receipt, ok := r.receipts[id]
	if !ok {
		return models.Receipt{}, repository.ErrNotFound
	}
	return receipt, nil
}

func (r *Repository) CreateApproval(ctx context.Context, approval models.Approval) (models.Approval, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if approval.ID == "" {
		approval.ID = r.nextID("apr")
	}
	if approval.CreatedAt.IsZero() {
		approval.CreatedAt = time.Now().UTC()
	}
	r.approvals[approval.ID] = approval
	return approval, nil
}

func (r *Repository) CreateAuditLog(ctx context.Context, log models.AuditLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if log.ID == "" {
		log.ID = r.nextID("audit")
	}
	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now().UTC()
	}
	r.auditLogs = append(r.auditLogs, log)
	return nil
}

func (r *Repository) nextID(prefix string) string {
	id := atomic.AddInt64(&r.seq, 1)
	return fmt.Sprintf("%s_%d", prefix, id)
}
