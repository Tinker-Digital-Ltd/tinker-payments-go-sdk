package webhook

import "testing"

func TestAccessEvents(t *testing.T) {
	handler := NewHandler()
	purchase, err := handler.Handle([]byte(`{"id":"e","type":"purchase.completed","source":"payment","data":{"external_customer_id":"u1","entitlement_ids":["pro"],"store":"MPESA","period_type":"NORMAL","product_id":"p1","amount":10}}`))
	if err != nil || purchase.EntitlementData() == nil || *purchase.EntitlementData().ProductID != "p1" || purchase.EntitlementData().EntitlementIDs[0] != "pro" || purchase.PaymentData() != nil {
		t.Fatalf("purchase.completed misparsed: %v", err)
	}
	granted, err := handler.Handle([]byte(`{"id":"e","type":"entitlement.granted","source":"entitlement","data":{"id":"g"}}`))
	if err != nil || *granted.EntitlementData().ID != "g" {
		t.Fatalf("entitlement.granted misparsed: %v", err)
	}
	moved, err := handler.Handle([]byte(`{"id":"e","type":"customer.transferred","source":"customer","data":{"transferred_from":["a"],"transferred_to":["b"]}}`))
	if err != nil || moved.CustomerData().TransferredTo[0] != "b" {
		t.Fatalf("customer.transferred misparsed: %v", err)
	}
	sub, err := handler.Handle([]byte(`{"id":"e","type":"subscription.billing_issue","source":"subscription","data":{"subscription_id":"s","external_customer_id":"u1","product_id":"p","entitlement_ids":["pro"],"grace_period_expiration_at":"g"}}`))
	if err != nil || *sub.SubscriptionData().GracePeriodExpirationAt != "g" || sub.SubscriptionData().EntitlementIDs[0] != "pro" || *sub.SubscriptionData().ExternalCustomerID != "u1" {
		t.Fatalf("subscription.billing_issue misparsed: %v", err)
	}
	changed, err := handler.Handle([]byte(`{"id":"e","type":"subscription.product_changed","source":"subscription","data":{"subscription_id":"s","product_id":"p2","previous_product_id":"p1","previous_expiration_at":"x","cancel_reason":"UNKNOWN","environment":"SANDBOX","presented_offering_id":"o","transaction_id":"t1","original_transaction_id":"t0"}}`))
	if err != nil {
		t.Fatal(err)
	}
	d := changed.SubscriptionData()
	if *d.ProductID != "p2" || *d.PreviousProductID != "p1" || *d.PreviousExpirationAt != "x" || *d.CancelReason != "UNKNOWN" || d.ExpirationReason != nil || *d.Environment != "SANDBOX" || *d.PresentedOfferingID != "o" || *d.TransactionID != "t1" || *d.OriginalTransactionID != "t0" {
		t.Fatalf("subscription.product_changed misparsed: %+v", d)
	}
	if purchase.EntitlementData().Environment != nil {
		t.Fatal("environment must be nil when absent")
	}
}

func TestDisputeEvents(t *testing.T) {
	handler := NewHandler()
	opened, err := handler.Handle([]byte(`{"id":"e","type":"dispute.opened","source":"dispute","data":{"dispute_case_id":"d1","occurred_at":"2026-12-07T10:00:00Z","normalized_case_status":"open","deadline_at":null,"amount_minor":5000,"currency":"KES"}}`))
	if err != nil || !opened.IsDisputeEvent() {
		t.Fatalf("dispute.opened misparsed: %v", err)
	}
	d := opened.DisputeData()
	if d.DisputeCaseID != "d1" || d.NormalizedCaseStatus != "open" || *d.AmountMinor != 5000 || *d.Currency != "KES" || d.DeadlineAt != nil || *d.OccurredAt != "2026-12-07T10:00:00Z" {
		t.Fatalf("dispute data wrong: %+v", d)
	}
	pending, err := handler.Handle([]byte(`{"id":"e","type":"dispute.accept_pending","source":"dispute","data":{"dispute_case_id":"d1","submission_id":"s1","submission_type":"accept","submission_status":"pending","normalized_case_status":"open"}}`))
	if err != nil || *pending.DisputeData().SubmissionID != "s1" || pending.DisputeData().AmountMinor != nil {
		t.Fatalf("dispute.accept_pending misparsed: %v", err)
	}
}

func TestPaymentRefundEvent(t *testing.T) {
	event, err := NewHandler().Handle([]byte(`{"id":"e","type":"payment.partially_refunded","source":"payment","data":{"id":"p","status":"partially_refunded","reference":"r","amount":100,"currency":"KES","refunded_amount":40,"refund":{"id":"rf","amount":40,"currency":"KES","reason":"duplicate","status":"refunded","failure_message":"x"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	d := event.PaymentData()
	if *d.RefundedAmount != 40 || d.Refund.ID != "rf" || d.Refund.Amount != 40 || d.Refund.Reason != "duplicate" || d.Refund.Status != "refunded" || *d.Refund.FailureMessage != "x" {
		t.Fatalf("refund fields wrong: %+v", d)
	}
}

func TestManagedPaymentEvent(t *testing.T) {
	event, err := NewHandler().Handle([]byte(`{"id":"e","type":"payment.updated","source":"payment","data":{"payment_id":"p9","subscription_id":"s1","external_customer_id":"c1","amount":10,"currency":"USD","status":"success"}}`))
	if err != nil {
		t.Fatal(err)
	}
	d := event.PaymentData()
	if d.ID != "p9" || *d.SubscriptionID != "s1" || *d.ExternalCustomerID != "c1" {
		t.Fatalf("managed payment fields wrong: %+v", d)
	}
}
