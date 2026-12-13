package model

import (
	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/model/dto"
	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/types"
)

type Transaction struct {
	Status         types.PaymentStatus
	InitiationData *dto.InitiationDataDto
	QueryData      *dto.QueryDataDto
	CallbackData   *dto.CallbackDataDto

	// Set only while an initiation with the same Idempotency-Key is still processing.
	OperationID     *string
	ExecutionStatus *string
}

func NewTransaction(data map[string]interface{}) *Transaction {
	txn := &Transaction{}
	if execution, ok := data["execution_status"].(string); ok {
		operation, _ := data["operation_id"].(string)
		txn.OperationID, txn.ExecutionStatus = &operation, &execution
	}
	if _, hasPaymentRef := data["paymentReference"]; hasPaymentRef {
		if _, hasID := data["id"]; !hasID {
			txn.InitiationData = dto.NewInitiationDataDto(data)
			txn.Status = txn.InitiationData.Status
			return txn
		}
	}
	if _, hasPaymentRef := data["payment_reference"]; hasPaymentRef {
		if _, hasID := data["id"]; !hasID {
			txn.InitiationData = dto.NewInitiationDataDto(data)
			txn.Status = txn.InitiationData.Status
			return txn
		}
	}

	if _, hasID := data["id"]; hasID {
		if _, hasRef := data["reference"]; hasRef {
			txn.QueryData = dto.NewQueryDataDto(data)
			txn.CallbackData = dto.NewCallbackDataDto(data)
			txn.Status = txn.QueryData.Status
			return txn
		}
	}

	statusValue := "pending"
	if s, ok := data["status"].(string); ok {
		statusValue = s
	}
	txn.Status = types.ParsePaymentStatus(statusValue)
	return txn
}

func (t *Transaction) IsSuccessful() bool { return t.Status == types.SUCCESS }
func (t *Transaction) IsPending() bool    { return t.Status == types.PENDING }
func (t *Transaction) IsCancelled() bool  { return t.Status == types.CANCELLED }
func (t *Transaction) IsFailed() bool     { return t.Status == types.FAILED }
