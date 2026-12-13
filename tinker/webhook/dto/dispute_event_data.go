package dto

type DisputeEventData struct {
	DisputeCaseID        string
	NormalizedCaseStatus string
	OccurredAt           *string
	DeadlineAt           *string
	AmountMinor          *int64
	AmountExponent       *int64
	Currency             *string
	SubmissionID         *string
	SubmissionType       *string
	SubmissionStatus     *string
}

func NewDisputeEventData(data map[string]interface{}) *DisputeEventData {
	out := &DisputeEventData{
		OccurredAt:       optionalString(data, "occurred_at"),
		DeadlineAt:       optionalString(data, "deadline_at"),
		AmountMinor:      optionalInt(data, "amount_minor"),
		AmountExponent:   optionalInt(data, "amount_exponent"),
		Currency:         optionalString(data, "currency"),
		SubmissionID:     optionalString(data, "submission_id"),
		SubmissionType:   optionalString(data, "submission_type"),
		SubmissionStatus: optionalString(data, "submission_status"),
	}
	out.DisputeCaseID, _ = data["dispute_case_id"].(string)
	out.NormalizedCaseStatus, _ = data["normalized_case_status"].(string)
	return out
}
