package auth

import (
	"encoding/json"
	stderrors "errors"
	"testing"
	"time"

	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/config"
	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/errors"
	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/http"
)

func TestNewManager(t *testing.T) {
	cfg := config.NewConfiguration("public-key", "secret-key")
	mockClient := &mockHttpClient{}
	manager := NewManager(cfg, mockClient)
	if manager == nil {
		t.Fatal("NewManager returned nil")
	}
}

func TestManager_Token(t *testing.T) {
	cfg := config.NewConfiguration("public-key", "secret-key")
	mockClient := &mockHttpClient{response: map[string]interface{}{"token": "test-token", "expires_in": 3600}}
	manager := NewManager(cfg, mockClient)
	token, err := manager.Token()
	if err != nil {
		t.Fatalf("Token() error = %v", err)
	}
	if token != "test-token" {
		t.Errorf("Token() = %v, want test-token", token)
	}
}

func TestManager_tokenValid(t *testing.T) {
	manager := &Manager{token: "", expiresAt: 0}
	if manager.tokenValid() {
		t.Error("tokenValid() should return false when token is empty")
	}
	manager.token = "test-token"
	manager.expiresAt = time.Now().Unix() + 100
	if !manager.tokenValid() {
		t.Error("tokenValid() should return true when token is valid")
	}
}

func TestManager_TokenFailureKeepsResponse(t *testing.T) {
	cfg := config.NewConfiguration("public-key", "secret-key")
	envelope := `{"success":false,"error":{"code":"RATE_LIMITED","message":"Slow down"}}`
	for _, response := range []mockHttpClient{{status: 429, body: envelope}, {status: 429, body: `<html>`}, {status: 200, body: envelope}} {
		manager := NewManager(cfg, &response)
		_, err := manager.Token()
		var authErr *errors.AuthenticationException
		var apiErr *errors.ApiException
		if !stderrors.As(err, &authErr) || !stderrors.As(err, &apiErr) || apiErr.HTTPStatus != response.status || (response.body == envelope && apiErr.ErrorCode != "RATE_LIMITED") {
			t.Fatalf("unexpected error %#v", err)
		}
	}
}

type mockHttpClient struct {
	status   int
	body     string
	response map[string]interface{}
	err      error
}

func (m *mockHttpClient) Get(url string, headers map[string]string) (*http.Response, error) {
	return http.NewResponse(200, []byte(`{}`), nil), nil
}

func (m *mockHttpClient) Post(url string, headers map[string]string, body []byte) (*http.Response, error) {
	if m.err != nil {
		return nil, m.err
	}
	responseBody := `{}`
	if m.response != nil {
		bodyBytes, _ := json.Marshal(m.response)
		responseBody = string(bodyBytes)
	}
	if m.status != 0 {
		return http.NewResponse(m.status, []byte(m.body), nil), nil
	}
	return http.NewResponse(200, []byte(responseBody), nil), nil
}
