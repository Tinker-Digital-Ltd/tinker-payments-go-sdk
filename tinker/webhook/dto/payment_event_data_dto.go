package dto

import (
	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/types"
)

type PaymentEventDataDto struct {
	ID        string
	Status    types.PaymentStatus
	Reference string
	Amount    float64
	Currency  string
	Channel   *string
	Country   *string
	CreatedAt *string
	PaidAt    *string

	SubscriptionID     *string
	ExternalCustomerID *string
	RefundedAmount     *float64
	Refund             *PaymentEventRefund
}

type PaymentEventRefund struct {
	ID             string
	Amount         float64
	Currency       string
	Reason         string
	Status         string
	FailureMessage *string
}

func NewPaymentEventDataDto(data map[string]interface{}) *PaymentEventDataDto {
	dto := &PaymentEventDataDto{}

	if id, ok := data["id"].(string); ok && id != "" {
		dto.ID = id
	} else if paymentID, ok := data["payment_id"].(string); ok {
		dto.ID = paymentID
	}

	statusValue := "pending"
	if s, ok := data["status"].(string); ok {
		statusValue = s
	}
	dto.Status = types.ParsePaymentStatus(statusValue)

	if ref, ok := data["reference"].(string); ok {
		dto.Reference = ref
	}

	if amt, ok := data["amount"].(float64); ok {
		dto.Amount = amt
	}

	if curr, ok := data["currency"].(string); ok {
		dto.Currency = curr
	}

	if channel, ok := data["channel"].(string); ok {
		dto.Channel = &channel
	}

	if country, ok := data["country"].(string); ok {
		dto.Country = &country
	}

	if createdAt, ok := data["created_at"].(string); ok {
		dto.CreatedAt = &createdAt
	}

	if paidAt, ok := data["paid_at"].(string); ok {
		dto.PaidAt = &paidAt
	}

	dto.SubscriptionID = optionalString(data, "subscription_id")
	dto.ExternalCustomerID = optionalString(data, "external_customer_id")

	if refunded, ok := data["refunded_amount"].(float64); ok {
		dto.RefundedAmount = &refunded
	}

	if refund, ok := data["refund"].(map[string]interface{}); ok {
		dto.Refund = &PaymentEventRefund{Reason: stringOrEmpty(refund, "reason"), Status: stringOrEmpty(refund, "status"), ID: stringOrEmpty(refund, "id"), Currency: stringOrEmpty(refund, "currency"), FailureMessage: optionalString(refund, "failure_message")}
		dto.Refund.Amount, _ = refund["amount"].(float64)
	}

	return dto
}

func stringOrEmpty(data map[string]interface{}, key string) string {
	value, _ := data[key].(string)
	return value
}

func (dto *PaymentEventDataDto) ToMap() map[string]interface{} {
	result := map[string]interface{}{
		"id":        dto.ID,
		"status":    string(dto.Status),
		"reference": dto.Reference,
		"amount":    dto.Amount,
		"currency":  dto.Currency,
	}
	if dto.Channel != nil {
		result["channel"] = *dto.Channel
	}
	if dto.Country != nil {
		result["country"] = *dto.Country
	}
	if dto.CreatedAt != nil {
		result["created_at"] = *dto.CreatedAt
	}
	if dto.PaidAt != nil {
		result["paid_at"] = *dto.PaidAt
	}
	if dto.RefundedAmount != nil {
		result["refunded_amount"] = *dto.RefundedAmount
	}
	if dto.SubscriptionID != nil {
		result["subscription_id"] = *dto.SubscriptionID
	}
	if dto.ExternalCustomerID != nil {
		result["external_customer_id"] = *dto.ExternalCustomerID
	}
	return result
}
