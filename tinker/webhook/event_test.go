package webhook

import (
	"testing"
)

func TestNewEvent(t *testing.T) {
	payload := map[string]interface{}{
		"id":        "evt_123",
		"type":      "payment.completed",
		"source":    "payment",
		"timestamp": "2024-01-01T00:00:00Z",
		"data":      map[string]interface{}{"reference": "TXN-123"},
		"meta":      map[string]interface{}{"app_id": "app_123"},
		"security":  map[string]interface{}{"signature": "sig_123"},
	}

	event, err := NewEvent(payload)
	if err != nil {
		t.Fatalf("NewEvent() error = %v", err)
	}
	if event == nil {
		t.Fatal("NewEvent() returned nil")
	}
	if event.ID != "evt_123" {
		t.Errorf("Event ID = %v, want evt_123", event.ID)
	}
	if event.Type != "payment.completed" {
		t.Errorf("Event Type = %v, want payment.completed", event.Type)
	}
	if event.Source != "payment" {
		t.Errorf("Event Source = %v, want payment", event.Source)
	}
}

func TestNewEvent_MissingData(t *testing.T) {
	payload := map[string]interface{}{
		"id":   "evt_123",
		"type": "payment.completed",
	}

	event, err := NewEvent(payload)
	if err == nil {
		t.Error("NewEvent() should return error when data is missing")
	}
	if event != nil {
		t.Error("NewEvent() should return nil event on error")
	}
}

func TestEvent_IsPaymentEvent(t *testing.T) {
	event := &Event{Source: "payment"}
	if !event.IsPaymentEvent() {
		t.Error("IsPaymentEvent() should return true for payment source")
	}

	event.Source = "subscription"
	if event.IsPaymentEvent() {
		t.Error("IsPaymentEvent() should return false for non-payment source")
	}
}

func TestEvent_IsSubscriptionEvent(t *testing.T) {
	event := &Event{Source: "subscription"}
	if !event.IsSubscriptionEvent() {
		t.Error("IsSubscriptionEvent() should return true for subscription source")
	}

	event.Source = "payment"
	if event.IsSubscriptionEvent() {
		t.Error("IsSubscriptionEvent() should return false for non-subscription source")
	}
}

func TestEvent_IsInvoiceEvent(t *testing.T) {
	event := &Event{Source: "invoice"}
	if !event.IsInvoiceEvent() {
		t.Error("IsInvoiceEvent() should return true for invoice source")
	}

	event.Source = "payment"
	if event.IsInvoiceEvent() {
		t.Error("IsInvoiceEvent() should return false for non-invoice source")
	}
}

func TestEvent_IsSettlementEvent(t *testing.T) {
	event := &Event{Source: "settlement"}
	if !event.IsSettlementEvent() {
		t.Error("IsSettlementEvent() should return true for settlement source")
	}

	event.Source = "payment"
	if event.IsSettlementEvent() {
		t.Error("IsSettlementEvent() should return false for non-settlement source")
	}
}

func TestNewEvent_ContractFields(t *testing.T) {
	event := func(source, eventType string, data map[string]interface{}) *Event {
		e, err := NewEvent(map[string]interface{}{"source": source, "type": eventType, "data": data})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	dispute := event("dispute", "dispute.opened", map[string]interface{}{"amount_minor": 1500.0, "amount_exponent": 3.0}).DisputeData()
	if *dispute.AmountMinor != 1500 || *dispute.AmountExponent != 3 {
		t.Fatal("dispute amount")
	}
	payment := event("payment", "payment.updated", map[string]interface{}{"observation_id": "o", "attempt_id": "a", "operation_id": "p", "refunded_minor": 5.0, "chargeback": true}).PaymentData()
	if *payment.ObservationID != "o" || *payment.AttemptID != "a" || *payment.OperationID != "p" || *payment.RefundedMinor != 5 || !*payment.Chargeback {
		t.Fatal("payment fields")
	}
	sub := event("subscription", "subscription.renewed", map[string]interface{}{"quantity": 2.0, "unit_amount_minor": 2500.0, "billing_status": "trialing", "trial_ends_at": "t"}).SubscriptionData()
	if *sub.Quantity != 2 || *sub.UnitAmountMinor != 2500 || *sub.BillingStatus != "trialing" || *sub.TrialEndsAt != "t" {
		t.Fatal("subscription fields")
	}
	invoice := event("invoice", "invoice.paid", map[string]interface{}{"external_customer_id": "c"}).InvoiceData()
	if *invoice.ExternalCustomerID != "c" || invoice.ToMap()["external_customer_id"] != "c" {
		t.Fatal("invoice customer")
	}
}
