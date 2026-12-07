package webhook

import (
	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/errors"
	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/model"
	webhookDto "github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/webhook/dto"
	"strings"
)

type Event struct {
	ID        string
	Type      string
	Source    string
	Timestamp *string
	Data      interface{}
	Meta      *Meta
	Security  *Security
	RawData   map[string]interface{}
	RawMeta   map[string]interface{}
}

func NewEvent(payload map[string]interface{}) (*Event, error) {
	event := &Event{}
	if id, ok := payload["id"].(string); ok {
		event.ID = id
	}
	if eventType, ok := payload["type"].(string); ok {
		event.Type = eventType
	}
	if source, ok := payload["source"].(string); ok {
		event.Source = source
	}
	if timestamp, ok := payload["timestamp"].(string); ok {
		event.Timestamp = &timestamp
	}

	data, ok := payload["data"].(map[string]interface{})
	if !ok {
		data = map[string]interface{}{}
	}
	event.RawData = data
	eventData, err := createEventData(data, event.Source, event.Type)
	if err != nil {
		return nil, err
	}
	event.Data = eventData

	metaData, ok := payload["meta"].(map[string]interface{})
	if !ok {
		metaData = map[string]interface{}{}
	}
	event.RawMeta = metaData
	event.Meta = NewMeta(metaData)

	securityData, ok := payload["security"].(map[string]interface{})
	if !ok {
		securityData = map[string]interface{}{}
	}
	event.Security = NewSecurity(securityData)

	return event, nil
}

func (e *Event) IsOnboardingEvent() bool { return e.Source == "onboarding" }

// IsSetupTest identifies the test; verify the signature before acknowledging.
func (e *Event) IsSetupTest() bool { return e.IsOnboardingEvent() && e.Type == "setup.webhook_test" }
func (e *Event) OnboardingData() *webhookDto.OnboardingEventDataDto {
	data, _ := e.Data.(*webhookDto.OnboardingEventDataDto)
	return data
}

func (e *Event) IsPaymentEvent() bool      { return e.Source == "payment" }
func (e *Event) IsSubscriptionEvent() bool { return e.Source == "subscription" }
func (e *Event) IsInvoiceEvent() bool      { return e.Source == "invoice" }
func (e *Event) IsSettlementEvent() bool   { return e.Source == "settlement" }

func (e *Event) PaymentData() *webhookDto.PaymentEventDataDto {
	if data, ok := e.Data.(*webhookDto.PaymentEventDataDto); ok {
		return data
	}
	return nil
}
func (e *Event) SubscriptionData() *webhookDto.SubscriptionEventDataDto {
	if data, ok := e.Data.(*webhookDto.SubscriptionEventDataDto); ok {
		return data
	}
	return nil
}
func (e *Event) InvoiceData() *webhookDto.InvoiceEventDataDto {
	if data, ok := e.Data.(*webhookDto.InvoiceEventDataDto); ok {
		return data
	}
	return nil
}
func (e *Event) SettlementData() *webhookDto.SettlementEventDataDto {
	if data, ok := e.Data.(*webhookDto.SettlementEventDataDto); ok {
		return data
	}
	return nil
}

func (e *Event) ToTransaction() *model.Transaction {
	if !e.IsPaymentEvent() {
		return nil
	}
	paymentData := e.PaymentData()
	if paymentData == nil {
		return nil
	}
	return model.NewTransaction(paymentData.ToMap())
}

func createEventData(data map[string]interface{}, source string, eventType string) (interface{}, error) {
	if source == "entitlement" || (source == "payment" && eventType == "purchase.completed") {
		return webhookDto.NewEntitlementEventData(data), nil
	}
	if source == "payment" {
		switch {
		case strings.HasPrefix(eventType, "checkout.cancellation.updated."):
			return webhookDto.NewCheckoutCancellationEventData(data)
		case strings.HasPrefix(eventType, "refund.updated."):
			return webhookDto.NewResourceLifecycleEventData[model.Refund](data)
		case strings.HasPrefix(eventType, "withdrawal.updated."):
			return webhookDto.NewResourceLifecycleEventData[model.Payout](data)
		}
	}
	switch source {
	case "customer":
		return webhookDto.NewCustomerEventData(data), nil
	case "dispute":
		return webhookDto.NewDisputeEventData(data), nil
	case "onboarding":
		return webhookDto.NewOnboardingEventDataDto(data), nil
	case "payment":
		return webhookDto.NewPaymentEventDataDto(data), nil
	case "subscription":
		return webhookDto.NewSubscriptionEventDataDto(data), nil
	case "invoice":
		return webhookDto.NewInvoiceEventDataDto(data), nil
	case "settlement":
		return webhookDto.NewSettlementEventDataDto(data), nil
	default:
		return nil, errors.NewInvalidPayloadException("Unknown webhook source: "+source, 0, nil)
	}
}

func (e *Event) IsCheckoutCancellation() bool {
	return e.Source == "payment" && strings.HasPrefix(e.Type, "checkout.cancellation.updated.")
}
func (e *Event) CheckoutCancellationData() *webhookDto.CheckoutCancellationEventData {
	data, _ := e.Data.(*webhookDto.CheckoutCancellationEventData)
	return data
}

func (e *Event) RefundData() *webhookDto.ResourceLifecycleEventData[model.Refund] {
	data, _ := e.Data.(*webhookDto.ResourceLifecycleEventData[model.Refund])
	return data
}
func (e *Event) WithdrawalData() *webhookDto.ResourceLifecycleEventData[model.Payout] {
	data, _ := e.Data.(*webhookDto.ResourceLifecycleEventData[model.Payout])
	return data
}

func (e *Event) IsDisputeEvent() bool { return e.Source == "dispute" }
func (e *Event) DisputeData() *webhookDto.DisputeEventData {
	data, _ := e.Data.(*webhookDto.DisputeEventData)
	return data
}

func (e *Event) EntitlementData() *webhookDto.EntitlementEventData {
	data, _ := e.Data.(*webhookDto.EntitlementEventData)
	return data
}
func (e *Event) CustomerData() *webhookDto.CustomerEventData {
	data, _ := e.Data.(*webhookDto.CustomerEventData)
	return data
}
