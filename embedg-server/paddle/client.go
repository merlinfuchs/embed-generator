package paddle

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	productionURL = "https://api.paddle.com"
	sandboxURL    = "https://sandbox-api.paddle.com"
)

type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

// NewClient talks to the sandbox for environment "sandbox" and to production otherwise.
func NewClient(environment string, apiKey string) *Client {
	baseURL := productionURL
	if environment == "sandbox" {
		baseURL = sandboxURL
	}

	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

type APIError struct {
	Status int
	Code   string
	Detail string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("paddle api error %d %s: %s", e.Status, e.Code, e.Detail)
}

type pagination struct {
	HasMore bool `json:"has_more"`
}

type response[T any] struct {
	Data T `json:"data"`
	Meta struct {
		Pagination pagination `json:"pagination"`
	} `json:"meta"`
	Error *struct {
		Code   string `json:"code"`
		Detail string `json:"detail"`
	} `json:"error"`
}

func get[T any](ctx context.Context, c *Client, path string, query url.Values) (*response[T], error) {
	return do[T](ctx, c, http.MethodGet, path, query, nil)
}

func post[T any](ctx context.Context, c *Client, path string, body any) (*response[T], error) {
	return do[T](ctx, c, http.MethodPost, path, nil, body)
}

func patch[T any](ctx context.Context, c *Client, path string, body any) (*response[T], error) {
	return do[T](ctx, c, http.MethodPatch, path, nil, body)
}

func do[T any](ctx context.Context, c *Client, method string, path string, query url.Values, body any) (*response[T], error) {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var reqBody io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, reqBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Paddle-Version", "1")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("paddle request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, fmt.Errorf("failed to read paddle response: %w", err)
	}

	var res response[T]
	if err := json.Unmarshal(respBody, &res); err != nil {
		if resp.StatusCode >= 300 {
			return nil, &APIError{Status: resp.StatusCode}
		}
		return nil, fmt.Errorf("failed to decode paddle response: %w", err)
	}
	if resp.StatusCode >= 300 {
		apiErr := &APIError{Status: resp.StatusCode}
		if res.Error != nil {
			apiErr.Code, apiErr.Detail = res.Error.Code, res.Error.Detail
		}
		return nil, apiErr
	}
	return &res, nil
}

// paginate calls fn with each page of the list, following Paddle's after cursor.
func paginate[T any](ctx context.Context, c *Client, path string, query url.Values, id func(T) string, fn func([]T) error) error {
	for {
		res, err := get[[]T](ctx, c, path, query)
		if err != nil {
			return err
		}
		if err := fn(res.Data); err != nil {
			return err
		}
		if !res.Meta.Pagination.HasMore || len(res.Data) == 0 {
			return nil
		}
		query.Set("after", id(res.Data[len(res.Data)-1]))
	}
}

func (c *Client) GetTransaction(ctx context.Context, id string) (*Transaction, error) {
	res, err := get[Transaction](ctx, c, "/transactions/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, err
	}
	return &res.Data, nil
}

// ListTransactionsForSubscription returns every transaction of the subscription.
func (c *Client) ListTransactionsForSubscription(ctx context.Context, subscriptionID string) ([]Transaction, error) {
	var all []Transaction
	err := paginate(ctx, c, "/transactions", url.Values{"subscription_id": {subscriptionID}, "per_page": {"30"}},
		func(t Transaction) string { return t.ID },
		func(page []Transaction) error {
			all = append(all, page...)
			return nil
		})
	return all, err
}

// ListSubscriptions calls fn with each page of subscriptions, in every status.
func (c *Client) ListSubscriptions(ctx context.Context, fn func([]Subscription) error) error {
	return paginate(ctx, c, "/subscriptions", url.Values{"per_page": {"200"}},
		func(s Subscription) string { return s.ID }, fn)
}

type TransactionItem struct {
	PriceID  string `json:"price_id"`
	Quantity int    `json:"quantity"`
}

type CreateTransactionRequest struct {
	Items []TransactionItem `json:"items"`
	// CustomerID reuses the customer of an earlier purchase, so the checkout knows their email.
	CustomerID string     `json:"customer_id,omitempty"`
	CustomData CustomData `json:"custom_data"`
}

// CreateTransaction creates a transaction that Paddle.js can open a checkout for. Its origin is
// api, which is what the webhooks trust.
func (c *Client) CreateTransaction(ctx context.Context, req CreateTransactionRequest) (*Transaction, error) {
	res, err := post[Transaction](ctx, c, "/transactions", req)
	if err != nil {
		return nil, err
	}
	return &res.Data, nil
}

const (
	// ProrationProratedImmediately bills or credits the difference of a plan change right away.
	ProrationProratedImmediately = "prorated_immediately"

	CancelNextBillingPeriod = "next_billing_period"
)

type UpdateSubscriptionRequest struct {
	Items                []TransactionItem `json:"items"`
	ProrationBillingMode string            `json:"proration_billing_mode"`
}

type Amount struct {
	// Amount is in the lowest denomination of the currency, like cents, as a string.
	Amount       string `json:"amount"`
	CurrencyCode string `json:"currency_code"`
}

type SubscriptionPreview struct {
	UpdateSummary *struct {
		Result struct {
			// Action is "charge" or "credit".
			Action string `json:"action"`
			Amount
		} `json:"result"`
	} `json:"update_summary"`
}

func (c *Client) UpdateSubscription(ctx context.Context, id string, req UpdateSubscriptionRequest) (*Subscription, error) {
	res, err := patch[Subscription](ctx, c, "/subscriptions/"+url.PathEscape(id), req)
	if err != nil {
		return nil, err
	}
	return &res.Data, nil
}

func (c *Client) PreviewSubscriptionUpdate(ctx context.Context, id string, req UpdateSubscriptionRequest) (*SubscriptionPreview, error) {
	res, err := patch[SubscriptionPreview](ctx, c, "/subscriptions/"+url.PathEscape(id)+"/preview", req)
	if err != nil {
		return nil, err
	}
	return &res.Data, nil
}

// CancelSubscription schedules the subscription to end with its billing period.
func (c *Client) CancelSubscription(ctx context.Context, id string) (*Subscription, error) {
	res, err := post[Subscription](ctx, c, "/subscriptions/"+url.PathEscape(id)+"/cancel", map[string]string{
		"effective_from": CancelNextBillingPeriod,
	})
	if err != nil {
		return nil, err
	}
	return &res.Data, nil
}

// RemoveScheduledChange keeps a subscription that was going to be canceled.
func (c *Client) RemoveScheduledChange(ctx context.Context, id string) (*Subscription, error) {
	res, err := patch[Subscription](ctx, c, "/subscriptions/"+url.PathEscape(id), map[string]any{
		"scheduled_change": nil,
	})
	if err != nil {
		return nil, err
	}
	return &res.Data, nil
}

// GetUpdatePaymentMethodTransaction returns a transaction that Paddle.js opens to change the card
// of a subscription. For a past-due subscription it's the payment that failed.
func (c *Client) GetUpdatePaymentMethodTransaction(ctx context.Context, id string) (*Transaction, error) {
	res, err := get[Transaction](ctx, c, "/subscriptions/"+url.PathEscape(id)+"/update-payment-method-transaction", nil)
	if err != nil {
		return nil, err
	}
	return &res.Data, nil
}
