# Tinker Payments Go SDK

Go 1.25.3+ SDK using the standard library, with automatic authentication, payments, subscriptions and signed webhooks. Keep secret keys on the server.

## Install and configure

```sh
go get github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk
```

Test key prefixes select `https://sandbox-api.tinkerpayments.com/v1/`; other keys select `https://api.tinkerpayments.com/v1/`. Pass an optional fourth `baseURL` argument to `tinker.NewPayments` to override it. The third argument accepts the SDK's `tinker/http.Client` transport interface; `nil` uses its default transport.

## Payments

```go
package main

import (
	"fmt"
	"log"

	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker"
	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/model/dto"
	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/types"
)

func main() {
	client := tinker.NewPayments("pk_test_xxx", "sk_test_xxx", nil)
	phone := "+254712345678"
	payment, err := client.Transactions().Initiate(&dto.InitiatePaymentRequestDto{
		Amount: 100, Currency: "KES", Gateway: types.MPESA,
		MerchantReference: "ORDER-12345",
		ReturnURL:         "https://merchant.example/payment/return", CustomerPhone: &phone,
	})
	if err != nil {
		log.Fatal(err)
	}
	if payment.InitiationData != nil && payment.InitiationData.AuthorizationURL != nil {
		fmt.Println(*payment.InitiationData.AuthorizationURL)
	}
	result, err := client.Transactions().Query(&dto.QueryPaymentRequestDto{
		PaymentReference: "TXN-abc123xyz", Gateway: types.MPESA,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.IsSuccessful())
}
```

Payments use currency units. Mpesa requires `CustomerPhone`; `ReturnURL` is the browser destination, while webhooks are configured separately in the dashboard.

### Apple Pay / Google Pay

```go
method := "apple_pay" // or "google_pay"; "bnpl" opens Klarna on Stripe Checkout
payment, err := client.Transactions().Initiate(&dto.InitiatePaymentRequestDto{
	Amount: 100, Currency: "USD", Gateway: types.STRIPE,
	MerchantReference: "ORDER-12345",
	ReturnURL:         "https://merchant.example/payment/return", PaymentMethod: &method,
})
if err != nil {
	log.Fatal(err)
}
// return payment.InitiationData.ClientSecret and PublishableKey to the browser as JSON
```

```html
<div id="wallet"></div>
<p id="wallet-error" role="alert"></p>
<script src="https://js.stripe.com/v3/"></script>
<script type="module">
  const { clientSecret, publishableKey } = await fetch("/checkout/wallet", { method: "POST" }).then((r) => r.json());
  const stripe = Stripe(publishableKey);
  const elements = stripe.elements({ clientSecret });
  const wallet = elements.create("expressCheckout", { paymentMethods: { applePay: "always", googlePay: "always" } });
  wallet.mount("#wallet");
  wallet.on("confirm", async (event) => {
    const { error } = await stripe.confirmPayment({ elements, clientSecret, redirect: "if_required", confirmParams: { return_url: location.href } });
    if (error) {
      event.paymentFailed({ reason: "fail" });
      document.querySelector("#wallet-error").textContent = error.message;
    }
  });
</script>
```

The result arrives through `payment.*` webhooks. Apple Pay and Google Pay on the web need the checkout domain registered with Stripe.

`Gateway` is a string: any provider id works, so a new provider needs no SDK update. `Transactions().Capabilities("KES", "KE")` returns `*model.PaymentCapabilities` whose `Providers` list the connected providers and what each supports (`native`, `emulated`, `manual`, `unavailable`). A request for an `unavailable` feature returns HTTP 422 `FEATURE_NOT_SUPPORTED` as `*errors.FeatureNotSupportedException` with `Gateway`, `Feature` and `Alternatives`. Payment statuses include `authorised`, `blocked` and `expired`, and may include values added later; compare with the constants you handle and treat the rest as in progress.

## Provider examples

Every provider takes the same request. Each fragment assumes a `client` and returns early on `err`. Keys and values are fake.

```go
tx := client.Transactions()
email, phone, name := "jane@example.com", "+254712345678", "Jane Doe"
de, gb, bnpl := "DE", "GB", "bnpl"

// Redirect (Paystack, Pesapal, PayPal, Flutterwave, DPO, Interswitch, Adyen, Plaid, hosted Stripe):
// send the customer to InitiationData.AuthorizationURL.
payment, err := tx.Initiate(&dto.InitiatePaymentRequestDto{
	Amount: 2500, Currency: "NGN", Gateway: "paystack", MerchantReference: "ORDER-1",
	ReturnURL: "https://shop.example/return", CustomerEmail: &email,
})

// Phone approval (M-Pesa, MTN MoMo): no AuthorizationURL. The customer approves on their phone
// and the result arrives as a payment.completed or payment.failed webhook.
_, err = tx.Initiate(&dto.InitiatePaymentRequestDto{
	Amount: 100, Currency: "KES", Gateway: types.MPESA, MerchantReference: "ORDER-2",
	ReturnURL: "https://shop.example/return", CustomerPhone: &phone,
})

// Klarna (PaymentMethod "bnpl" on Stripe or Adyen) is captured at once. Adyen also needs Country
// (AT DK FI DE NO SE CH NL GB US) and that country's currency.
_, err = tx.Initiate(&dto.InitiatePaymentRequestDto{
	Amount: 49.9, Currency: "EUR", Gateway: "adyen", MerchantReference: "ORDER-3",
	ReturnURL: "https://shop.example/return", CustomerEmail: &email, Country: &de, PaymentMethod: &bnpl,
})

// Plaid (plaid_transfer, plaid_payments): CustomerName is required.
// Payment Initiation INITIATED counts as paid.
_, err = tx.Initiate(&dto.InitiatePaymentRequestDto{
	Amount: 40, Currency: "GBP", Gateway: "plaid_payments", MerchantReference: "ORDER-4",
	ReturnURL: "https://shop.example/return", CustomerEmail: &email, CustomerName: &name, Country: &gb,
})

// Ask first, then handle a refusal. Import "errors" and
// apierrors "github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/errors".
caps, err := tx.Capabilities("KES", "KE")
for _, p := range caps.Providers {
	fmt.Println(p.Gateway, p.Capabilities["pay_mobile_money"])
}
var refused *apierrors.FeatureNotSupportedException
if errors.As(err, &refused) {
	fmt.Println(refused.Gateway, refused.Feature, refused.Alternatives) // retry on one of Alternatives
}
```

Pay-as-you-go apps use Tinker's provider credentials; your own need a paid plan (HTTP 403 `PAID_PLAN_REQUIRED`).

## Plan subscriptions

```go
subs := client.Subscriptions()
email := "customer@example.com"
plan, _ := subs.CreatePlan(&dto.CreateSubscriptionPlanRequestDto{
    Name: "Pro", Amount: 1000, Currency: "KES", Intervals: []string{"monthly"},
})
subs.ListPlans()
sub, _ := subs.Create(&dto.CreateSubscriptionRequestDto{
    PlanID: plan["id"].(string), Gateway: "stripe",
    Customer: &dto.SubscriptionCustomerDto{ExternalCustomerID: "cust_123", Name: "Jane Doe", Email: &email},
})
subs.List("plan_123", "cust_123") // both optional ("")
subs.List("", "", api.SubscriptionListOptions{Limit: 50, Status: "active"}) // Limit 1-500; without it all are returned
subs.UpdatePlan("plan_123", &dto.CreateSubscriptionPlanRequestDto{Name: "Pro", Amount: 10, Currency: "EUR", Intervals: []string{"monthly"}})
subs.DeletePlan("plan_123")
subs.ListInvoices("sub_123", 1, 25) // all arguments optional ("" or 0)
subs.Cancel(sub["subscription_id"].(string))
subs.Uncancel(sub["subscription_id"].(string)) // undo a cancellation scheduled for the period end; 409 SUBSCRIPTION_ENDED, SUBSCRIPTION_NOT_SCHEDULED_TO_CANCEL or UNCANCEL_NOT_SUPPORTED
```

`UpdatePlan` and `DeletePlan` send PUT and DELETE, so a custom HTTP client must also implement `http.Doer`. `InitiatePaymentRequestDto` and `CreateSubscriptionRequestDto` take an optional ISO alpha-2 `Country`; initiate also takes `CustomerName`. `Country` is returned on payments and `payment.*` webhooks.

## Managed recurring billing

Checkout uses exact integer minor-unit prices (`15000` = EUR 150.00), a `month` or `year` interval, and a quantity. The SDK does not convert prices or apply discounts. Responses are unwrapped data maps.

The following fragments assume a `client` and run inside functions returning `error`; handle errors before using results.

```go
// Import "github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/api".
billing := client.Subscriptions()
checkout, err := billing.Checkout(api.ManagedCheckout{
	ExternalCustomerID: "workspace-123", Email: "buyer@example.com", Name: "Buyer",
	Currency: "EUR", UnitAmount: 15000, Quantity: 3, Interval: "year",
	ReturnURL: "https://example.com/billing", IdempotencyKey: "checkout-123",
})
if err != nil {
	return err
}
fmt.Println(checkout)
operation, err := billing.BillingOperation("checkout-123")
if err != nil {
	return err
}
fmt.Println(operation)
```

### Expiring an abandoned checkout

An abandoned checkout link can still be completed later and create a second subscription. `ExpireCheckout(id, key)` expires an open checkout so it can no longer be paid. It has three outcomes: an open checkout becomes expired (`status: "expired"`, `managed_state.status: "canceled"`); an already expired checkout is returned unchanged, so retrying is safe; a completed checkout returns HTTP 409 `CHECKOUT_COMPLETED` with `outcome: not_applied`, in which case read the checkout with `BillingResource` and use its subscription. A non-checkout ID returns HTTP 400 `INVALID_ID`. An expired checkout sends no `subscription.cancelled` webhook.

```go
_, err := billing.ExpireCheckout("checkout-id", "expire-checkout-1")
```

### Trials with a required payment method

Set `TrialDays` (1 to 730) or an exact `TrialEnd` (`*time.Time`, 48 hours to 730 days ahead; cannot be combined with `TrialDays`) to collect a card at checkout and charge first when the trial ends. The SDK sends `trial_days` only when it is above 0 and `trial_end` only when set, so checkouts without a trial keep working against servers released before trial support. A gateway without trial support returns HTTP 422 `FEATURE_NOT_SUPPORTED` with `outcome: not_applied`. Limiting a customer to one trial is the app's responsibility.

```go
checkout, err := billing.Checkout(api.ManagedCheckout{
	ExternalCustomerID: "workspace-123", Email: "buyer@example.com", Name: "Buyer",
	Currency: "EUR", UnitAmount: 1500, Quantity: 3, Interval: "month",
	ReturnURL: "https://example.com/billing", IdempotencyKey: "checkout-124",
	TrialDays: 14,
})
```

#### Changing the trial end

`SetTrialEnd(id, end, key)` moves the next charge to `end` (1 hour to 730 days ahead). A trialing subscription can move earlier or later; a paid (`active`) subscription only to a time on or after `current_period_end`, and it then becomes `trialing` with nothing charged. Clear scheduled seat changes first. `EndTrial(id, key)` ends a trial now and charges the full period immediately; if the charge fails the subscription becomes `past_due`. State-dependent rejections return HTTP 502 `BILLING_GATEWAY_ERROR` with `outcome: not_applied`.

```go
_, err := billing.SetTrialEnd("resource-id", time.Now().AddDate(0, 0, 30), "trial-end-1")
_, err = billing.EndTrial("resource-id", "end-trial-1")
```

Ending a trial early sends `invoice.paid` and `payment.updated` (not `subscription.renewed`). Extending a paid subscription produces a €0 `invoice.paid`.

Checkout and billing resource responses include a provider-neutral `managed_state` map: `status` (`pending`, `trialing`, `active`, `past_due`, `paused` or `canceled`), `trial_ends_at`, `current_period_end` and `cancel_at_period_end`. Read it instead of raw provider fields; grant access while `status` is `trialing` or `active` and `current_period_end` is in the future. Managed subscription webhooks carry `billing_status` and `trial_ends_at`, and `subscription.trial_will_end` arrives up to three days before the trial ends. The trial's €0 invoice sends `invoice.paid` with amount 0 and is not a payment.

Other methods are `ExpireCheckout`, `BillingResource`, `ChangeQuantity`, `ScheduleQuantity`, `ClearScheduledQuantity`, `SetCancelAtRenewal`, `SetTrialEnd`, `EndTrial`, `PaymentMethodPortal` and `BillingPaymentHistory(subscriptionID, cursor, snapshot)`. Start history with an empty cursor and zero snapshot. `api.ManagedCheckout` uses `int64` minor-unit amounts and `int` quantities.

Use a stable key per mutation and reuse it with the same payload after a lost response. Recover through the operation lookup; missing or pending results remain uncertain. Only an explicit `outcome` of `not_applied` confirms no mutation.

The payment-method portal changes payment details only; quantity, price and overdue invoice payment are separate actions. It requires an app-owned managed subscription with a dedicated customer. Reuse the operation key after a lost response and use a new key for a deliberately new session after expiry.

For payment history, keep the returned `snapshot` across `next_cursor` pages until `has_more` is false. Amounts are integer minor units and timestamps are UTC RFC3339. History covers captured cash, tax-exclusive eligible amounts, refunds, and dispute principal withdrawals/reinstatements (`reverses_id` identifies the reversed withdrawal).

Quarantine items with `reconciliation_reason` and verify every page before committing a scan. The snapshot is an event cutoff, not an immutable provider snapshot: rescan from the first page to discover later adjustments, then apply facts idempotently by payment/adjustment ID. Zero-cash invoices advance pagination without an item. Processing/dispute fees are excluded from eligible principal; currency conversion and customer credits need explicit reconciliation.

## Customer access

Server-side access for one-time products and subscriptions, keyed by your own customer ID. An unknown customer fails with 404 `CUSTOMER_NOT_FOUND`. Responses are unwrapped `map[string]interface{}` data (`api.Body`; lists are `[]api.Body`).

```go
customers := client.Customers()
page, _ := customers.ListCustomers("cust", 1, 50) // search is a prefix of the customer ID or email; zero values omit an argument; at most 50 per page; returns items, total, page, page_size
customer, _ := customers.GetCustomer("cust_123")
pro, _ := customers.GetEntitlement("cust_123", "pro")
if pro["is_active"] == true { /* grant access */ }

customers.GrantPromotionalEntitlement("cust_123", "pro", api.PromotionalGrant{Duration: "P1W"}) // or EndTime: RFC3339, not both; neither sends lifetime: true, access until revoked
customers.RevokePromotionalEntitlements("cust_123", "pro")
customers.Alias("cust_123", "anon_456")
customers.Transfer("anon_456", "cust_123")
customers.SetAttributes("cust_123", map[string]*string{"$email": &email}) // nil removes an attribute
offerings, _ := customers.GetOfferings("cust_123") // current_offering_identifier, experiment, offerings
token, _ := customers.CreateToken("cust_123", 3600) // token, public_key, expires_at; 60 to 86400 seconds, 0 for the default 3600; the app needs a public key first: new apps get one automatically, otherwise 409 PUBLIC_KEY_REQUIRED
```

Catalogue and reporting:

```go
pro, _ := client.Entitlements().Create(api.Body{"identifier": "pro", "display_name": "Pro"})
client.Entitlements().AttachProducts(pro["id"].(string), []string{productID}) // also DetachProducts, List, Get, Update, Delete
client.Products().Create(api.Body{"name": "Credit pack", "price": 5, "currency": "USD", "access_period": "P30D"}) // List, Get, Update
client.Products().List(api.ProductListOptions{Limit: 50, Type: "one_time"}) // or "subscription"; Limit 1-500
client.Offerings().Create(api.Body{"identifier": "default", "is_current": true, "packages": []api.Body{{"identifier": "monthly", "product_id": productID}}}) // List, Get, Update, Delete
client.Experiments().Create(api.Body{"name": "Price test", "control_offering_id": a, "treatment_offering_id": b}) // List, Get, Stop; an experiment's offering IDs are nil once the offering is deleted, and results include revenue_by_currency per variant
client.Integrations().Put("slack", api.Body{"secret": webhookURL, "enabled": true}) // List, Delete, Test (kind: slack, segment, mixpanel)
client.Metrics().Get("2026-01-01", "2026-01-31") // both dates optional ("")
client.Subscriptions().ListInvoices("sub_123", 1, 25) // all arguments optional ("" or 0); returns items, total, page, page_size
client.Subscriptions().ListRenewalPrompts("sub_123", 1, 25) // same paging and result shape
client.Subscriptions().SendRenewalPrompt("sub_123")
```

`InitiatePaymentRequestDto` accepts `ProductID`, `ExternalCustomerID` and `PresentedOfferingID`. Webhooks add `subscription.billing_issue`, `subscription.uncancelled`, `subscription.product_changed`, `subscription.extended`, `customer.transferred` (`CustomerData()`), `purchase.completed`, `entitlement.granted`, `entitlement.revoked` and `entitlement.expired` (`EntitlementData()`).

## Refunds, wallet withdrawals and checkout cancellation

The app owner must enable withdrawal requests in app settings. A payout is a withdrawal from the merchant's wallet to its own active, verified payout method. Amounts use currency units: withdrawing JPY 100 with a fee of 2 reserves 100 and pays 98. Obtain a quote and pass its `fee_amount` as `expected_fee_amount`; a fee conflict includes a refreshed quote in the structured API error. No method accepts arbitrary recipient banking details.

Supply a stable `Idempotency-Key` for every refund, payout or cancellation request. Keys are trimmed and must be 1–255 UTF-8 bytes. Reuse the same key and semantic request after transport failures; a changed request conflicts. A replay returns the original resource and fee snapshot. Start a new key for a new intended operation.

A refund's `pending_review`/`approved` state and a payout's `pending_approval`/`approved` state are not completion. Only `refunded`, `paid` or provider-confirmed `cancelled` establishes completion. Preserve cancellation `outcome_unknown` and poll by ID; do not blindly submit another request. Unsupported cancellation raises HTTP 422 `FEATURE_NOT_SUPPORTED` and retains the persisted `request_id`/`status` in error details. Lifecycle conflicts use HTTP 409; replaying a persisted rejection retains its 422/409 result.

Refund history includes refundable amounts and `refund_capability` (`AmountDecimals` is the currency's decimal places). Cancellation history includes `capability`, the newest 100 requests and `has_more`; retrieve older known requests by ID. Payout listing accepts `page`, `per_page` (maximum 100), `status` and `currency`. Reads are scoped to the app; payout reads show only requests attributed to that app.

```go
// Models are in tinker/model. Handle each error before using its result.
review, err := client.Transactions().Refund(paymentID, model.RefundRequest{
	Reason: model.RefundReasonRequestedByCustomer,
}, "refund-order-42")
if err != nil {
	return err
}
fmt.Println(review.Refund.Status)
methods, err := client.Payouts().Methods()
if err != nil {
	return err
}
var destination model.PayoutMethod
for _, method := range methods {
	if method.IsVerified && method.Status == "active" {
		destination = method
		break
	}
}
if destination.ID == "" {
	return fmt.Errorf("configure an active, verified payout method in the dashboard")
}
currency := destination.Currency
quote, err := client.Payouts().Quote(model.PayoutQuoteRequest{
	PayoutMethodID: destination.ID, Amount: 100, Currency: &currency,
})
if err != nil {
	return err
}
requested, err := client.Payouts().Request(model.PayoutRequest{
	PayoutMethodID: destination.ID, Amount: 100, Currency: currency, ExpectedFeeAmount: quote.FeeAmount,
}, "withdrawal-42")
if err != nil {
	return err
}
payout, err := client.Payouts().Get(requested.Withdrawal.ID)
if err != nil {
	return err
}
fmt.Println(payout.Status)
result, err := client.Transactions().CancelCheckout(unpaidPaymentID, model.CancellationRequest{
	Reason: "Customer left checkout",
}, "cancel-order-42")
if err != nil {
	// *errors.ApiException retains HTTPStatus, ErrorCode and ErrorDetails,
	// including ErrorDetails["request_id"] for persisted rejection history.
	return err
}
current, err := client.Transactions().GetCancellation(unpaidPaymentID, result.Cancellation.ID)
if err != nil {
	return err
}
fmt.Println(current.Status)
```

`Transactions()` also exposes `Refunds`, `GetRefund` and `Cancellations`; `Payouts().List(model.PayoutFilters{})` provides paginated tracking. Typed lifecycle resources, reasons, statuses and result envelopes are in `tinker/model`. Cancellation webhook data is available from `Event.CheckoutCancellationData()`.

Cancellation resources expose `payment_conflict` when later successful payment evidence conflicts with expiry. Treat successful payment as authoritative and use the refund workflow where appropriate.

## Webhooks

```go
event, err := client.Webhooks().Handle(body)
if err != nil {
	return err
}
if !client.Webhooks().VerifySignature(event, webhookSecret) {
	return fmt.Errorf("invalid webhook signature")
}
transaction := event.ToTransaction() // nil for setup/lifecycle events
if transaction != nil {
	fmt.Println(transaction.IsSuccessful())
}
```

Verify the signature before consuming fields or converting the event to a transaction; reuse the parsed event rather than reading the request body twice. Deduplicate by event ID. The SDK verifies HMAC-SHA256 over the envelope excluding `security`, using the server's field order, map ordering and escaping.

After verification, acknowledge `setup.webhook_test` (`source: onboarding`) with HTTP 200, 202 or 204; it needs no payment lookup or fulfillment. The signed lifecycle events `refund.updated.v1`, `withdrawal.updated.v1` and `checkout.cancellation.updated.v1` carry `data.resource` with `source: payment`. Their typed resources never convert into payment transactions. Poll request IDs if delivery is delayed. A dispute amount is `AmountMinor / 10^AmountExponent`; do not assume two decimals.

## Errors and response metadata

Use standard-library `errors.As` with `*tinker/errors.ApiException` to inspect `HTTPStatus`, `ErrorCode`, `ProviderCode`, `RequestID`, `RetryAfter`, `Outcome` and the API `error.details` in `ErrorDetails` (`Details`, the whole body, is deprecated). Request IDs prefer the response body over `X-Request-ID`; `Retry-After` remains its original string. Non-JSON HTTP failures retain status/headers and an uncertain outcome. Only an explicit `Outcome == "not_applied"` confirms no mutation.

A rejected token request is an `*errors.AuthenticationException` that also matches `*errors.ApiException`.

While an `Initiate` with the same `Idempotency-Key` is still processing, the transaction carries `OperationID` and `ExecutionStatus`; retry with the same key. A non-JSON success response or an invalid key raises `*errors.InvalidPayloadException`.

Managers expose `LastMeta()`; `client.LastAuthMeta()` exposes authentication response metadata.

## Development

```sh
go test ./...
go vet ./...
```

[Release notes](RELEASE_NOTES.md) record additions. MIT License.
