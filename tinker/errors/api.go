package errors

import "net/http"

type ApiException struct {
	Details      map[string]interface{} // Deprecated: the whole body; use ErrorDetails.
	ErrorDetails map[string]interface{}
	HTTPStatus   int
	ErrorCode    string
	ProviderCode string
	RequestID    string
	RetryAfter   string
	// Outcome is not_applied only when the server confirms no mutation occurred.
	Outcome string
	Message string
	Code    int
}

func (e *ApiException) Error() string {
	return e.Message
}

func (e *ApiException) GetCode() int {
	return e.Code
}

func NewApiException(message string, code int) *ApiException {
	if code == 0 {
		code = API_ERROR
	}
	return &ApiException{
		Message: message,
		Code:    code,
	}
}

func NewResponseException(message string, status int, headers http.Header, body map[string]interface{}) *ApiException {
	e := NewApiException(message, 0)
	e.Details = body
	e.HTTPStatus = status
	e.RequestID = headers.Get("X-Request-ID")
	e.RetryAfter = headers.Get("Retry-After")
	if detail, ok := body["error"].(map[string]interface{}); ok {
		e.ErrorDetails, _ = detail["details"].(map[string]interface{})
		e.ErrorCode, _ = detail["code"].(string)
		e.ProviderCode, _ = detail["provider_code"].(string)
		e.Outcome, _ = detail["outcome"].(string)
		if id, ok := detail["request_id"].(string); ok && id != "" {
			e.RequestID = id
		}
	}
	return e
}
