package httpadapter

import (
	"strings"
	"testing"
	"time"

	"pollavar-back/internal/core/domain"
)

func TestEncodePaymentsCSVSanitizesFormulaCells(t *testing.T) {
	now := time.Date(2026, 6, 1, 20, 0, 0, 0, time.UTC)
	payload, err := encodePaymentsCSV(domain.PaymentCollection{
		PoolID:   "pool-id",
		Currency: "COP",
		Payments: []domain.Payment{
			{
				PoolID:      "pool-id",
				UserID:      "=user-id",
				AmountCents: 5000000,
				Currency:    "COP",
				Method:      domain.PaymentMethodBankTransfer,
				Status:      domain.PaymentStatusConfirmed,
				Reference:   "+TRX-123",
				ConfirmedBy: "@admin",
				ConfirmedAt: &now,
				CreatedAt:   now,
				UpdatedAt:   now,
			},
		},
	})
	if err != nil {
		t.Fatalf("encodePaymentsCSV returned error: %v", err)
	}

	csv := string(payload)
	for _, expected := range []string{"'=user-id", "'+TRX-123", "'@admin"} {
		if !strings.Contains(csv, expected) {
			t.Fatalf("CSV payload %q does not contain sanitized cell %q", csv, expected)
		}
	}
}
