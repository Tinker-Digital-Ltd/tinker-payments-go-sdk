package api

import (
	"net/url"
	"strconv"

	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/auth"
	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/config"
	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/http"
	"github.com/Tinker-Digital-Ltd/tinker-payments-go-sdk/tinker/model/dto"
)

type SubscriptionManager struct{ *BaseManager }

func NewSubscriptionManager(cfg *config.Configuration, httpClient http.Client, authManager *auth.Manager) *SubscriptionManager {
	return &SubscriptionManager{BaseManager: NewBaseManager(cfg, httpClient, authManager)}
}

func (sm *SubscriptionManager) CreatePlan(request *dto.CreateSubscriptionPlanRequestDto) (map[string]interface{}, error) {
	return sm.request("POST", config.SUBSCRIPTION_PLANS_PATH, request.ToMap())
}

func (sm *SubscriptionManager) ListPlans() ([]map[string]interface{}, error) {
	return listOf(sm.request("GET", config.SUBSCRIPTION_PLANS_PATH, nil))
}

func (sm *SubscriptionManager) Create(request *dto.CreateSubscriptionRequestDto) (map[string]interface{}, error) {
	return sm.request("POST", config.SUBSCRIPTION_BASE_PATH, request.ToMap())
}

// SubscriptionListOptions filters Subscriptions().List; zero values are not sent.
type SubscriptionListOptions struct {
	Limit  int
	Status string
}

func (sm *SubscriptionManager) List(planID, externalCustomerID string, options ...SubscriptionListOptions) ([]map[string]interface{}, error) {
	endpoint := config.SUBSCRIPTION_BASE_PATH
	q := url.Values{}
	if planID != "" {
		q.Add("plan_id", planID)
	}
	if externalCustomerID != "" {
		q.Add("external_customer_id", externalCustomerID)
	}
	for _, o := range options {
		if o.Limit != 0 {
			q.Set("limit", strconv.Itoa(o.Limit))
		}
		if o.Status != "" {
			q.Set("status", o.Status)
		}
	}
	if len(q) > 0 {
		endpoint += "?" + q.Encode()
	}

	return listOf(sm.request("GET", endpoint, nil))
}

func (sm *SubscriptionManager) Cancel(subscriptionID string) (map[string]interface{}, error) {
	return sm.request("POST", config.SUBSCRIPTION_BASE_PATH+"/"+url.PathEscape(subscriptionID)+"/cancel", nil)
}

func (sm *SubscriptionManager) Uncancel(subscriptionID string) (map[string]interface{}, error) {
	return sm.request("POST", config.SUBSCRIPTION_BASE_PATH+"/"+url.PathEscape(subscriptionID)+"/uncancel", nil)
}

func (sm *SubscriptionManager) UpdatePlan(planID string, request *dto.CreateSubscriptionPlanRequestDto) (map[string]interface{}, error) {
	return sm.request("PUT", config.SUBSCRIPTION_PLANS_PATH+"/"+url.PathEscape(planID), request.ToMap())
}

func (sm *SubscriptionManager) DeletePlan(planID string) (map[string]interface{}, error) {
	return sm.request("DELETE", config.SUBSCRIPTION_PLANS_PATH+"/"+url.PathEscape(planID), nil)
}

func (sm *SubscriptionManager) ListInvoices(subscriptionID string, page, pageSize int) (map[string]interface{}, error) {
	q := url.Values{}
	if subscriptionID != "" {
		q.Set("subscription_id", subscriptionID)
	}
	if page > 0 {
		q.Set("page", strconv.Itoa(page))
	}
	if pageSize > 0 {
		q.Set("page_size", strconv.Itoa(pageSize))
	}
	endpoint := config.SUBSCRIPTION_INVOICES_PATH
	if len(q) > 0 {
		endpoint += "?" + q.Encode()
	}
	return sm.request("GET", endpoint, nil)
}
