package paddle

import (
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
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Paddle-Version", "1")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("paddle request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, fmt.Errorf("failed to read paddle response: %w", err)
	}

	var res response[T]
	if err := json.Unmarshal(body, &res); err != nil {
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

// ListTransactionsForSubscription returns every transaction of the subscription.
func (c *Client) ListTransactionsForSubscription(ctx context.Context, subscriptionID string) ([]Transaction, error) {
	var all []Transaction
	query := url.Values{"subscription_id": {subscriptionID}, "per_page": {"30"}}

	for {
		res, err := get[[]Transaction](ctx, c, "/transactions", query)
		if err != nil {
			return nil, err
		}
		all = append(all, res.Data...)
		if !res.Meta.Pagination.HasMore || len(res.Data) == 0 {
			return all, nil
		}
		query.Set("after", res.Data[len(res.Data)-1].ID)
	}
}

// ListSubscriptions calls fn with each page of subscriptions, in every status.
func (c *Client) ListSubscriptions(ctx context.Context, fn func([]Subscription) error) error {
	query := url.Values{"per_page": {"200"}}

	for {
		res, err := get[[]Subscription](ctx, c, "/subscriptions", query)
		if err != nil {
			return err
		}
		if err := fn(res.Data); err != nil {
			return err
		}
		if !res.Meta.Pagination.HasMore || len(res.Data) == 0 {
			return nil
		}
		query.Set("after", res.Data[len(res.Data)-1].ID)
	}
}
