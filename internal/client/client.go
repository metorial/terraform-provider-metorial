// Package client sends the requests that the spec describes.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	metorial "github.com/metorial/metorial-go/v1"
)

const (
	pageSize     = 100
	readAttempts = 3
	// limitAttempts is how often the SDK's own series of attempts after a 429 is started.
	limitAttempts = 3
)

type Config struct {
	APIKey     string
	APIHost    string
	InstanceID string
	APIVersion string
	UserAgent  string
}

type Client struct {
	sdk        *metorial.MetorialSdk
	host       string
	instanceID string

	mutex     sync.Mutex
	providers map[string]string
	instance  any

	// ReadRetryDelay is the pause before a failed GET is sent again.
	ReadRetryDelay time.Duration
	// PollInterval is the pause between two reads while waiting for something.
	PollInterval time.Duration
}

func New(config Config) (*Client, error) {
	host := strings.TrimRight(config.APIHost, "/")
	if host == "" {
		host = hostOfKey(config.APIKey)
	}

	parsed, err := url.Parse(host)
	if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("%q isn't an address like https://api.metorial.com", host)
	}

	headers := map[string]string{
		"User-Agent":       config.UserAgent,
		"metorial-version": config.APIVersion,
	}
	if config.InstanceID != "" {
		headers["metorial-instance-id"] = config.InstanceID
	}

	sdk, err := metorial.New(
		metorial.WithAPIKey(config.APIKey),
		metorial.WithAPIHost(host),
		metorial.WithHeaders(headers),
	)
	if err != nil {
		return nil, err
	}

	return &Client{
		sdk:            sdk,
		host:           host,
		instanceID:     config.InstanceID,
		providers:      map[string]string{},
		ReadRetryDelay: time.Second,
		PollInterval:   2 * time.Second,
	}, nil
}

// Request is a call with everything filled in.
type Request struct {
	Method string
	Path   string
	Query  url.Values
	Body   any
}

// Do sends a request and returns the parsed response. The SDK repeats only after a 429, so nothing
// that writes is ever sent twice after a timeout or a 5xx. Reads are repeated here.
func (c *Client) Do(ctx context.Context, request Request) (any, error) {
	if request.Method != http.MethodGet {
		// A write runs to its end even if somebody stops Terraform. Otherwise a new resource could be
		// there without its ID in the state.
		return c.sendWithinLimit(request)
	}

	for attempt := 1; ; attempt++ {
		result, err := c.sendUntilStopped(ctx, request)

		var apiError *Error
		permanent := errors.As(err, &apiError) && apiError.Status < 500
		if err == nil || permanent || attempt == readAttempts || ctx.Err() != nil {
			return result, err
		}

		if err := Sleep(ctx, time.Duration(attempt)*c.ReadRetryDelay); err != nil {
			return nil, err
		}
	}
}

func (c *Client) sendUntilStopped(ctx context.Context, request Request) (any, error) {
	type outcome struct {
		result any
		err    error
	}

	done := make(chan outcome, 1)
	go func() {
		result, err := c.sendWithinLimit(request)
		done <- outcome{result, err}
	}()

	select {
	case finished := <-done:
		return finished.result, finished.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// sendWithinLimit goes on where the SDK gives up after a few 429s. Terraform sends many requests at
// once, and those that wait for the same moment use up the limit for each other again.
func (c *Client) sendWithinLimit(request Request) (any, error) {
	for attempt := 1; ; attempt++ {
		result, err := c.send(request)

		var apiError *Error
		if !errors.As(err, &apiError) || apiError.Status != http.StatusTooManyRequests || attempt == limitAttempts {
			return result, err
		}
	}
}

func (c *Client) send(request Request) (any, error) {
	raw := &metorial.RawRequest{Method: request.Method, URL: c.host + request.Path}
	if len(request.Query) > 0 {
		raw.URL += "?" + request.Query.Encode()
	}

	if upload, ok := request.Body.(form); ok {
		raw.Body = upload.data
		raw.Headers = map[string]string{"Content-Type": upload.contentType}
	} else if request.Body != nil {
		body, err := json.Marshal(request.Body)
		if err != nil {
			return nil, err
		}
		raw.Body = body
		raw.Headers = map[string]string{"Content-Type": "application/json"}
	}

	response, err := c.sdk.Fetch(raw)
	if response == nil {
		return nil, &ConnectionError{Host: c.host, err: err}
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return nil, errorOf(response)
	}
	if len(bytes.TrimSpace(response.Body)) == 0 {
		return nil, nil
	}

	decoder := json.NewDecoder(bytes.NewReader(response.Body))
	decoder.UseNumber()

	var result any
	if err := decoder.Decode(&result); err != nil {
		return nil, &ConnectionError{
			Host: c.host,
			err:  fmt.Errorf("the response isn't JSON, is this the address of the API? %w", err),
		}
	}
	return result, nil
}

// List reads all pages. It stops early once `each` returns false.
func (c *Client) List(ctx context.Context, request Request, each func(item any) bool) error {
	query := url.Values{}
	for key, values := range request.Query {
		query[key] = values
	}
	if !query.Has("limit") {
		query.Set("limit", fmt.Sprint(pageSize))
	}
	request.Query = query

	for {
		response, err := c.Do(ctx, request)
		if err != nil {
			return err
		}

		page, _ := response.(map[string]any)
		items, _ := page["items"].([]any)
		for _, item := range items {
			if !each(item) {
				return nil
			}
		}

		pagination, _ := page["pagination"].(map[string]any)
		if more, _ := pagination["has_more_after"].(bool); !more || len(items) == 0 {
			return nil
		}

		after, _ := pagination["after"].(string)
		if after == "" {
			last, _ := items[len(items)-1].(map[string]any)
			after, _ = last["id"].(string)
		}
		if after == "" || after == query.Get("after") {
			return fmt.Errorf("the list %s doesn't say where its next page starts", request.Path)
		}
		query.Set("after", after)
	}
}

// ProviderID turns the slug or ID of a provider into its ID.
func (c *Client) ProviderID(ctx context.Context, reference string) (string, error) {
	c.mutex.Lock()
	id, known := c.providers[reference]
	c.mutex.Unlock()
	if known {
		return id, nil
	}

	response, err := c.Do(ctx, Request{Method: http.MethodGet, Path: "/providers/" + url.PathEscape(reference)})
	if err != nil {
		return "", err
	}

	provider, _ := response.(map[string]any)
	id, _ = provider["id"].(string)
	if id == "" {
		return "", fmt.Errorf("the API returned no ID for the provider %q", reference)
	}

	c.mutex.Lock()
	c.providers[reference] = id
	c.mutex.Unlock()
	return id, nil
}

// Instance is the instance that the key belongs to, with its project. It is read once.
func (c *Client) Instance(ctx context.Context) (any, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.instance != nil {
		return c.instance, nil
	}

	instance, err := c.Do(ctx, Request{Method: http.MethodGet, Path: "/instance"})
	if err != nil {
		return nil, err
	}
	c.instance = instance
	return instance, nil
}

func Sleep(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
