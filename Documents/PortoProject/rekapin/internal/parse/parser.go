package parse

import (
	"errors"
	"strings"
	"time"

	"rekapin/internal/models"
)

var ErrNoAmount = errors.New("amount not found")

type ParsedCommand struct {
	Type          models.TransactionType
	Amount        int64
	Category      string
	PaymentMethod string
	Note          string
	OccurredAt    time.Time
	Confidence    int
}

var categoryMap = map[string]string{
	"operasional": "operasional",
	"bahan":       "bahan_baku",
	"baku":        "bahan_baku",
	"transport":   "transport",
	"gaji":        "gaji",
	"lainnya":     "lainnya",
}

var paymentMethods = map[string]string{
	"cash":     "cash",
	"tunai":    "cash",
	"qris":     "qris",
	"debit":    "debit",
	"transfer": "transfer",
}

func ParseCommand(input string, now time.Time) (ParsedCommand, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return ParsedCommand{}, ErrNoAmount
	}

	lower := strings.ToLower(trimmed)
	words := strings.Fields(lower)

	cmdType := inferType(lower)
	amount, idx := findAmount(words)
	if amount == 0 {
		return ParsedCommand{}, ErrNoAmount
	}

	category := "lainnya"
	payment := "cash"
	noteParts := make([]string, 0, len(words))

	for i, w := range words {
		if i == idx {
			continue
		}
		if mapped, ok := categoryMap[w]; ok {
			category = mapped
			continue
		}
		if mapped, ok := paymentMethods[w]; ok {
			payment = mapped
			continue
		}
		if isCommandWord(w) {
			continue
		}
		noteParts = append(noteParts, w)
	}

	note := strings.Join(noteParts, " ")
	if note == "" {
		note = trimmed
	}

	return ParsedCommand{
		Type:          cmdType,
		Amount:        amount,
		Category:      category,
		PaymentMethod: payment,
		Note:          note,
		OccurredAt:    now,
		Confidence:    80,
	}, nil
}

func inferType(input string) models.TransactionType {
	if strings.Contains(input, "penjualan") || strings.Contains(input, "pemasukan") || strings.Contains(input, "masuk") {
		return models.TransactionIncome
	}
	return models.TransactionExpense
}

func findAmount(words []string) (int64, int) {
	for i, w := range words {
		if amount, ok := ParseAmount(w); ok {
			return amount, i
		}
	}
	return 0, -1
}

func isCommandWord(word string) bool {
	return word == "catat" || word == "beli" || word == "bayar" || word == "penjualan" || word == "pengeluaran" || word == "pemasukan"
}
