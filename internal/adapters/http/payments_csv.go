package httpadapter

import (
	"bytes"
	"encoding/csv"
	"fmt"

	"pollavar-back/internal/core/domain"
)

func encodePaymentsCSV(collection domain.PaymentCollection) ([]byte, error) {
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write([]string{
		"pool_id",
		"user_id",
		"amount_cents",
		"currency",
		"payment_method",
		"status",
		"reference",
		"confirmed_by",
		"confirmed_at",
		"created_at",
		"updated_at",
	}); err != nil {
		return nil, err
	}

	for _, payment := range collection.Payments {
		if err := writer.Write([]string{
			csvSafeCell(payment.PoolID),
			csvSafeCell(payment.UserID),
			fmt.Sprintf("%d", payment.AmountCents),
			csvSafeCell(payment.Currency),
			csvSafeCell(string(payment.Method)),
			csvSafeCell(string(payment.Status)),
			csvSafeCell(payment.Reference),
			csvSafeCell(payment.ConfirmedBy),
			formatCSVTimePointer(payment.ConfirmedAt),
			formatCSVTime(payment.CreatedAt),
			formatCSVTime(payment.UpdatedAt),
		}); err != nil {
			return nil, err
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

func paymentsCSVDisposition(collection domain.PaymentCollection) string {
	filename := fmt.Sprintf("payments-%s.csv", csvFilenamePart(collection.PoolID))
	return fmt.Sprintf("attachment; filename=%q", filename)
}
