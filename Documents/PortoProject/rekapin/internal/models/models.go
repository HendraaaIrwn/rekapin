package models

import "time"

type TransactionType string

type TransactionStatus string

const (
	TransactionIncome  TransactionType = "income"
	TransactionExpense TransactionType = "expense"

	StatusDraft           TransactionStatus = "draft"
	StatusConfirmed       TransactionStatus = "confirmed"
	StatusPendingApproval TransactionStatus = "pending_approval"
	StatusApproved        TransactionStatus = "approved"
	StatusRejected        TransactionStatus = "rejected"
)

type Transaction struct {
	ID              string            `json:"id"`
	WorkspaceID     string            `json:"workspace_id"`
	Type            TransactionType   `json:"type"`
	Amount          int64             `json:"amount"`
	CategoryID      string            `json:"category_id"`
	PaymentMethod   string            `json:"payment_method"`
	OccurredAt      time.Time         `json:"occurred_at"`
	Note            string            `json:"note"`
	Status          TransactionStatus `json:"status"`
	ConfidenceScore int               `json:"confidence_score"`
	Source          string            `json:"source"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

type Receipt struct {
	ID            string    `json:"id"`
	TransactionID string    `json:"transaction_id"`
	FileURL       string    `json:"file_url"`
	OCRText       string    `json:"ocr_text"`
	OCRJSON       string    `json:"ocr_json"`
	SimilarityHash string   `json:"similarity_hash"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Approval struct {
	ID            string    `json:"id"`
	TransactionID string    `json:"transaction_id"`
	ApproverID    string    `json:"approver_id"`
	Status        string    `json:"status"`
	ApprovedAt    time.Time `json:"approved_at"`
	CreatedAt     time.Time `json:"created_at"`
}

type Workspace struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Name string `json:"name"`
}

type AuditLog struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	ActorID     string    `json:"actor_id"`
	Action      string    `json:"action"`
	EntityID    string    `json:"entity_id"`
	Meta        string    `json:"meta"`
	CreatedAt   time.Time `json:"created_at"`
}

