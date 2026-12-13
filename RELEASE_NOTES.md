# Unreleased

- Requires the next backend release.
- A promotional grant with neither `Duration` nor `EndTime` sends `lifetime: true`; the API now rejects an empty body.
- `Subscriptions().List` takes optional `SubscriptionListOptions` (`Limit`, `Status`); `Products().List` takes `ProductListOptions` (`Limit`, `Type`).
- `RefundCapability.AmountDecimals`; dispute `AmountExponent`; more `PaymentDetail` fields; payment, subscription and invoice webhook data add the remaining contract fields.
- **Breaking:** `CreateSubscriptionPlanRequestDto.IsActive` is `*bool`. Unset is no longer sent as `false`: create defaults to active and update keeps the current value.
- `ApiException.ErrorDetails` is the API `error.details`; `Details` (the whole body) is deprecated.
- `Transaction.OperationID` and `ExecutionStatus` for an initiation still processing.
- Initiate sends `product_id`, `external_customer_id` and `presented_offering_id`; an empty `Gateway` is omitted.
- Token request failures carry an `*errors.ApiException` with status, code and `RetryAfter`.
- An invalid `Idempotency-Key` returns `*errors.InvalidPayloadException`. An empty success response is no longer an error.

# v0.11.0 — Customer access

- Customer access: `Customers().GetCustomer`, `ListCustomers(search, page, pageSize)` (at most 50 per page), `GetEntitlement`, `GrantPromotionalEntitlement`, `RevokePromotionalEntitlements`, `Alias`, `Transfer`, `SetAttributes`, `GetOfferings` and `CreateToken`.
- Catalogue: `Entitlements()`, `Products()` and `Offerings()` managers.
- `Subscriptions().ListRenewalPrompts` (paged) and `SendRenewalPrompt`.
- `Subscriptions().Uncancel`; subscription webhook data adds `CancelReason`, `ExpirationReason`, `Environment`, `PresentedOfferingID`, `TransactionID`, `OriginalTransactionID`, `PreviousProductID` and `PreviousExpirationAt`; entitlement data adds `Environment` and `OriginalTransactionID`; events `subscription.uncancelled`, `subscription.product_changed` and `subscription.extended`.
- `Metrics().Get`, `Experiments()` (`List`, `Create`, `Get`, `Stop`) and `Integrations()` (`List`, `Put`, `Delete`, `Test`).
- Experiment offering IDs are null once the offering is deleted; the identifiers are kept, and results include `revenue_by_currency` per variant.
- `PromotionalGrant` options carry `Duration` or `EndTime`.
- `Subscriptions().UpdatePlan`, `DeletePlan` and `ListInvoices`. A custom `http.Client` must implement `http.Doer` for PUT and DELETE.
- Optional `Country` on initiate and subscription create, `CustomerName` on initiate; `Country` on query, callback and `payment.*` webhook data and on `PaymentDetail`.
- **Breaking:** `Transactions().Capabilities` returns `*model.PaymentCapabilities` (`Providers`), the shape of the API `data` object, not a slice.
- Payment status adds `authorised`, `blocked` and `expired`.

# v0.10.0 — Gateway standard

- `Gateway` accepts any provider id; `types.PESAPAL` added.
- `Transactions().Capabilities(currency, country)` lists connected providers and what each supports.
- HTTP 422 `FEATURE_NOT_SUPPORTED` returns `*errors.FeatureNotSupportedException` with `Gateway`, `Feature` and `Alternatives`; `errors.As` to `*errors.ApiException` still works.
- Payment status adds `partially_refunded`, `refunded` and `reversed`; `completed` maps to `success`; an unknown future status is kept as sent instead of becoming `pending`.

# v0.9.0 — Expire abandoned checkouts

- `ExpireCheckout(id, key)` expires an open managed checkout so an abandoned link cannot create a second subscription. An already expired checkout is returned unchanged; a completed one returns HTTP 409 `CHECKOUT_COMPLETED`.

Requires a Tinker Payments server with checkout expiry support.

# v0.8.0 — Complimentary trials

- `ManagedCheckout.TrialEnd` sets an exact trial end (48 hours to 730 days ahead); `TrialDays` now allows up to 730 days.
- `SetTrialEnd` moves the next charge of a trialing subscription, or extends a paid one; `EndTrial` ends a trial and charges now.

Requires a Tinker Payments server with complimentary trial support. See the README for the rules on paid subscriptions and scheduled seat changes.

# v0.7.0 — Managed billing trials

- `ManagedCheckout.TrialDays` starts a 1 to 30 day trial that requires a payment method; the first charge happens at trial end.
- `trial_days` is sent only when above 0, so existing checkouts are unchanged.
- Checkout and billing resource responses include the provider-neutral `managed_state`; webhooks add `billing_status`, `trial_ends_at` and `subscription.trial_will_end`.

Requires a Tinker Payments server with trial support. See the README for access rules.

# v0.6.0 — Refunds, merchant withdrawals and checkout cancellation

- Request refunds and read refund history and status through the transaction manager.
- List verified payout methods, obtain fee quotes, request merchant wallet withdrawals, and track payouts.
- Request checkout cancellation and inspect supported, rejected and uncertain outcomes.
- Use stable idempotency keys for mutations and retain structured errors, including request IDs and refreshed fee quotes.
- Parse signed refund, withdrawal and checkout-cancellation events as typed resources without creating payment transactions.
- Expose conflicts between checkout cancellation evidence and later successful collection.

Existing payment initiation, payment history, subscription and webhook APIs remain available. Withdrawal permission is controlled by the app owner. See the README for examples, status handling and retry behaviour.
