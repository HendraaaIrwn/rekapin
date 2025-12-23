package httpserver

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"rekapin/internal/config"
	"rekapin/internal/logger"
	"rekapin/internal/models"
	"rekapin/internal/repository"
	"rekapin/internal/services"
)

type Server struct {
	cfg          config.Config
	log          *logger.Logger
	repo         repository.Repository
	chat         services.ChatService
	reports      services.ReportService
}

func New(cfg config.Config, log *logger.Logger, repo repository.Repository, chat services.ChatService, reports services.ReportService) *Server {
	return &Server{cfg: cfg, log: log, repo: repo, chat: chat, reports: reports}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/webhooks/telegram", s.handleTelegramWebhook)
	mux.HandleFunc("/webhooks/whatsapp", s.handleWhatsAppWebhook)
	mux.HandleFunc("/api/v1/transactions", s.handleTransactions)
	mux.HandleFunc("/api/v1/reports/summary", s.handleReportSummary)

	return s.withLogging(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleTelegramWebhook(w http.ResponseWriter, r *http.Request) {
	if !s.authorizeWebhook(r, s.cfg.TelegramWebhookSecret) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid signature"})
		return
	}
	s.handleChatWebhook(w, r, "telegram")
}

func (s *Server) handleWhatsAppWebhook(w http.ResponseWriter, r *http.Request) {
	if !s.authorizeWebhook(r, s.cfg.WhatsAppWebhookSecret) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid signature"})
		return
	}
	s.handleChatWebhook(w, r, "whatsapp")
}

func (s *Server) authorizeWebhook(r *http.Request, secret string) bool {
	if secret == "" {
		return true
	}
	got := r.Header.Get(s.cfg.WebhookSignatureHeader)
	return got == secret
}

func (s *Server) handleChatWebhook(w http.ResponseWriter, r *http.Request, source string) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var payload struct {
		WorkspaceID string `json:"workspace_id"`
		UserID      string `json:"user_id"`
		Message     string `json:"message"`
		ReceiptURL  string `json:"receipt_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}

	resp, err := s.chat.HandleMessage(r.Context(), services.ChatMessage{
		WorkspaceID: payload.WorkspaceID,
		UserID:      payload.UserID,
		Source:      source,
		Text:        payload.Message,
		ReceiptURL:  payload.ReceiptURL,
		OccurredAt:  time.Now().UTC(),
	})
	if err != nil {
		s.log.Errorf("chat webhook error: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleTransactions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleTransactionList(w, r)
	case http.MethodPost:
		s.handleTransactionCreate(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func (s *Server) handleTransactionList(w http.ResponseWriter, r *http.Request) {
	workspaceID := r.URL.Query().Get("workspace_id")
	if workspaceID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "workspace_id required"})
		return
	}

	filter := repository.TransactionFilter{WorkspaceID: workspaceID}
	if from := r.URL.Query().Get("from"); from != "" {
		if parsed, err := time.Parse("2006-01-02", from); err == nil {
			filter.From = parsed
		}
	}
	if to := r.URL.Query().Get("to"); to != "" {
		if parsed, err := time.Parse("2006-01-02", to); err == nil {
			filter.To = parsed
		}
	}

	items, err := s.repo.ListTransactions(r.Context(), filter)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleTransactionCreate(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		WorkspaceID   string `json:"workspace_id"`
		UserID        string `json:"user_id"`
		Type          string `json:"type"`
		Amount        int64  `json:"amount"`
		CategoryID    string `json:"category_id"`
		PaymentMethod string `json:"payment_method"`
		OccurredAt    string `json:"occurred_at"`
		Note          string `json:"note"`
		Source        string `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}

	if payload.WorkspaceID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "workspace_id required"})
		return
	}
	if payload.Amount <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "amount must be greater than zero"})
		return
	}

	occurredAt := time.Now().UTC()
	if payload.OccurredAt != "" {
		if parsed, err := time.Parse(time.RFC3339, payload.OccurredAt); err == nil {
			occurredAt = parsed
		}
	}

	txnType := models.TransactionExpense
	if strings.ToLower(payload.Type) == string(models.TransactionIncome) {
		txnType = models.TransactionIncome
	}

	if payload.CategoryID == "" {
		payload.CategoryID = "lainnya"
	}
	if payload.PaymentMethod == "" {
		payload.PaymentMethod = "cash"
	}
	if payload.Source == "" {
		payload.Source = "web"
	}

	transaction := models.Transaction{
		WorkspaceID:     payload.WorkspaceID,
		Type:            txnType,
		Amount:          payload.Amount,
		CategoryID:      payload.CategoryID,
		PaymentMethod:   payload.PaymentMethod,
		OccurredAt:      occurredAt,
		Note:            payload.Note,
		Status:          models.StatusConfirmed,
		ConfidenceScore: 90,
		Source:          payload.Source,
	}

	created, err := s.repo.CreateTransaction(r.Context(), transaction)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleReportSummary(w http.ResponseWriter, r *http.Request) {
	workspaceID := r.URL.Query().Get("workspace_id")
	if workspaceID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "workspace_id required"})
		return
	}

	from := time.Now().UTC().AddDate(0, 0, -30)
	to := time.Now().UTC()
	if query := r.URL.Query().Get("from"); query != "" {
		if parsed, err := time.Parse("2006-01-02", query); err == nil {
			from = parsed
		}
	}
	if query := r.URL.Query().Get("to"); query != "" {
		if parsed, err := time.Parse("2006-01-02", query); err == nil {
			to = parsed
		}
	}

	summary, err := s.reports.Summary(r.Context(), workspaceID, from, to)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		duration := time.Since(start)
		s.log.Infof("%s %s %s", r.Method, r.URL.Path, duration)
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
