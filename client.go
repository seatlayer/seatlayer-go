// Package seatlayer is the official Go server SDK for the SeatLayer
// reserved-seating ticketing API: seating charts, seat maps, events, sales
// channels, seat holds, seat booking, and live inventory.
//
// This is the trusted side of a reserved-seating integration. The buyer
// surface selects and holds seats; this package inspects the hold, prices it
// from server data, and books it with a stable booking reference.
//
// SeatLayer is interactive seating chart software built for stadium scale.
// Platforms embed the white-label seat picker with their own checkout;
// organizers sell seated events on their own website with their own payment
// gateway.
//
// Server-side only: this package authenticates with your secret key. Never
// embed it in anything a ticket buyer can reach. Browser surfaces get
// short-lived, origin-bound tokens that you mint with Sessions.
//
// Start here:
//
//   - Quickstart: https://docs.seatlayer.io/start/quickstart/
//
//   - Holds and checkout: https://docs.seatlayer.io/buyer-sdk/holds-and-checkout/
//
//   - API reference: https://docs.seatlayer.io/openapi.json
//
// A minimal server-side hold:
//
//	client, err := seatlayer.New(os.Getenv("SEATLAYER_SECRET_KEY"))
//	if err != nil {
//		return err
//	}
//	held, err := client.Inventory.HoldBestAvailable(ctx, "summer-gala",
//		seatlayer.BestAvailableParams{Qty: 4})
package seatlayer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the public API.
	DefaultBaseURL = "https://api.seatlayer.io"
	// DefaultMaxRetries counts total attempts, not extra ones.
	DefaultMaxRetries = 3
	// DefaultTimeout applies per attempt.
	DefaultTimeout = 30 * time.Second

	// Version is this module's release; the User-Agent carries it so the API can
	// tell SDK versions apart.
	Version = "0.11.0"

	userAgent = "seatlayer-go/" + Version

	// The longest Retry-After the client sleeps through on its own, in seconds. A
	// rate-limit window rolls over within a minute. A longer wait goes back to the
	// caller as the error, which carries the number, instead of blocking a request
	// handler for it.
	maxRateLimitWait   = 60
	maxUnavailableWait = 10
)

// idempotencyKeyPattern is the API's own charset for Idempotency-Key.
var idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

// Client talks to the SeatLayer server API.
//
// It is safe for concurrent use: the underlying http.Client is, and Client
// holds no mutable state of its own.
type Client struct {
	Charts            *ChartsService
	Channels          *ChannelsService
	Customers         *CustomersService
	Events            *EventsService
	EventSeries       *EventSeriesService
	Guests            *GuestsService
	Holders           *HoldersService
	Inventory         *InventoryService
	Orders            *OrdersService
	PerformanceGroups *PerformanceGroupsService
	Seasons           *SeasonsService
	Sessions          *SessionsService
	Templates         *TemplatesService
	Webhooks          *WebhooksService
	Workspaces        *WorkspacesService

	secretKey  string
	baseURL    string
	maxRetries int
	mode       string
	httpClient *http.Client
}

type rawRequestBody struct {
	data        []byte
	contentType string
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL points the client at a different API host.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithMaxRetries sets total attempts for retryable failures.
func WithMaxRetries(attempts int) Option {
	return func(c *Client) { c.maxRetries = attempts }
}

// WithHTTPClient supplies your own http.Client — for a custom transport, a
// proxy, or a test server. Its Timeout applies per attempt.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) { c.httpClient = httpClient }
}

// New builds a Client from a secret key.
//
// It returns an error rather than panicking on a bad key, so a misconfigured
// deployment fails at startup with a message that names the problem.
func New(secretKey string, options ...Option) (*Client, error) {
	if secretKey == "" {
		return nil, errors.New("seatlayer: a secret key is required")
	}
	// Caught here rather than as a 401 three round-trips later. The pk_ case
	// gets its own message: it is the one people paste by mistake.
	if strings.HasPrefix(secretKey, "pk_") {
		return nil, errors.New(
			"seatlayer: that is a publishable key; the server SDK needs a secret key (sk_live_… or sk_test_…)")
	}
	if !strings.HasPrefix(secretKey, "sk_") {
		return nil, errors.New("seatlayer: a secret key starts with sk_live_ or sk_test_")
	}

	client := &Client{
		secretKey:  secretKey,
		baseURL:    DefaultBaseURL,
		maxRetries: DefaultMaxRetries,
		httpClient: &http.Client{Timeout: DefaultTimeout},
	}
	switch {
	case strings.HasPrefix(secretKey, "sk_test_"):
		client.mode = "test"
	case strings.HasPrefix(secretKey, "sk_live_"):
		client.mode = "live"
	default:
		client.mode = "unknown"
	}

	for _, option := range options {
		option(client)
	}

	client.Charts = &ChartsService{client: client}
	client.Channels = &ChannelsService{client: client}
	client.Customers = &CustomersService{client: client}
	client.Events = &EventsService{client: client}
	client.EventSeries = &EventSeriesService{client: client}
	client.Guests = &GuestsService{client: client}
	client.Holders = &HoldersService{client: client}
	client.Inventory = &InventoryService{client: client}
	client.Orders = &OrdersService{client: client}
	client.PerformanceGroups = &PerformanceGroupsService{client: client}
	client.Seasons = &SeasonsService{client: client}
	client.Sessions = &SessionsService{client: client}
	client.Templates = &TemplatesService{client: client}
	client.Webhooks = &WebhooksService{client: client}
	client.Workspaces = &WorkspacesService{client: client}

	return client, nil
}

// Mode reports "live" or "test", derived from the key prefix.
func (c *Client) Mode() string { return c.mode }

// Ready runs the dependency-aware readiness probe.
func (c *Client) Ready(ctx context.Context) (map[string]any, error) {
	return c.Do(ctx, http.MethodGet, "/health/ready", nil, nil, "")
}

// ReadyDeep is Ready with a deeper check of the services behind the API.
func (c *Client) ReadyDeep(ctx context.Context) (map[string]any, error) {
	return c.Do(ctx, http.MethodGet, "/health/ready", url.Values{"deep": {"1"}}, nil, "")
}

// Me checks the secret key and reads the organization, mode and scopes it
// belongs to.
func (c *Client) Me(ctx context.Context) (map[string]any, error) {
	return c.Do(ctx, http.MethodGet, "/v1/me", nil, nil, "")
}

// Do is the escape hatch for surface this SDK does not wrap yet. Reads retain
// retries; raw mutations are single-attempt because their replay contract is
// unknown.
func (c *Client) Do(
	ctx context.Context,
	method, path string,
	query url.Values,
	body any,
	idempotencyKey string,
) (map[string]any, error) {
	return c.do(ctx, method, path, query, body, idempotencyKey, false)
}

// do keeps mutation retry policy out of the raw escape hatch. Only resource
// methods backed by the API's exact response replay opt in to headerReplay.
func (c *Client) do(
	ctx context.Context,
	method, path string,
	query url.Values,
	body any,
	idempotencyKey string,
	headerReplay bool,
) (map[string]any, error) {
	responseBody, status, err := c.send(
		ctx, method, path, query, body, idempotencyKey, headerReplay, "application/json")
	if err != nil {
		return nil, err
	}
	if status == http.StatusNoContent || len(responseBody) == 0 {
		return map[string]any{}, nil
	}
	var decoded map[string]any
	if err := json.Unmarshal(responseBody, &decoded); err != nil {
		return nil, fmt.Errorf("seatlayer: decoding response: %w", err)
	}
	return decoded, nil
}

// getText reads a route that answers with text rather than JSON, such as a
// CSV export, and returns the body unchanged. Errors still arrive as JSON and
// map to the usual error types.
func (c *Client) getText(
	ctx context.Context, path string, query url.Values, accept string,
) (string, error) {
	responseBody, _, err := c.send(ctx, http.MethodGet, path, query, nil, "", false, accept)
	if err != nil {
		return "", err
	}
	return string(responseBody), nil
}

// send runs one logical request with its retry policy and returns the raw
// success body and status. Callers decide how to read the body.
func (c *Client) send(
	ctx context.Context,
	method, path string,
	query url.Values,
	body any,
	idempotencyKey string,
	headerReplay bool,
	accept string,
) ([]byte, int, error) {
	endpoint := c.baseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}

	var payload []byte
	contentType := "application/json"
	if body != nil {
		if raw, ok := body.(rawRequestBody); ok {
			payload = append([]byte(nil), raw.data...)
			contentType = raw.contentType
			if contentType == "" {
				contentType = "application/octet-stream"
			}
		} else {
			encoded, err := json.Marshal(body)
			if err != nil {
				return nil, 0, fmt.Errorf("seatlayer: encoding request body: %w", err)
			}
			payload = encoded
		}
	}

	header := http.Header{}
	header.Set("Authorization", "Bearer "+c.secretKey)
	header.Set("Accept", accept)
	header.Set("User-Agent", userAgent)
	if payload != nil {
		header.Set("Content-Type", contentType)
	}

	// Only operations with exact server-side response replay get an automatic
	// key. A caller key on any other mutation is forwarded, but cannot opt that
	// operation into automatic retries.
	if method != http.MethodGet && method != http.MethodHead {
		key := idempotencyKey
		if key == "" && headerReplay {
			key = newIdempotencyKey()
		}
		if key != "" && !idempotencyKeyPattern.MatchString(key) {
			return nil, 0, fmt.Errorf(
				"seatlayer: invalid Idempotency-Key %q: allowed characters are A-Z a-z 0-9 . _ : - and the length must be 1-128",
				key)
		}
		if key != "" {
			header.Set("Idempotency-Key", key)
		}
	}
	retryAllowed := method == http.MethodGet || method == http.MethodHead || headerReplay

	var lastErr error
	for attempt := 0; attempt < c.maxRetries; attempt++ {
		var reader io.Reader
		if payload != nil {
			reader = bytes.NewReader(payload)
		}

		request, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
		if err != nil {
			return nil, 0, fmt.Errorf("seatlayer: building request: %w", err)
		}
		request.Header = header.Clone()
		if !retryAllowed {
			sendOnce(request)
		}

		response, err := c.httpClient.Do(request)
		if err != nil {
			// A cancelled context is the caller's decision, not a transient fault.
			if ctx.Err() != nil {
				return nil, 0, &ConnectionError{Op: method + " " + path, Err: ctx.Err()}
			}
			lastErr = &ConnectionError{Op: method + " " + path, Err: err}
			if retryAllowed && attempt < c.maxRetries-1 {
				if err := sleepCtx(ctx, jitter(attempt)); err != nil {
					return nil, 0, err
				}
				continue
			}
			return nil, 0, lastErr
		}

		responseBody, readErr := io.ReadAll(response.Body)
		response.Body.Close()
		// A cut error answer still has its status, which says more than the cut
		// does, so only a cut success counts as a failed connection.
		if readErr != nil && response.StatusCode < 400 {
			lastErr = &ConnectionError{Op: method + " " + path, Err: readErr}
			if retryAllowed && attempt < c.maxRetries-1 {
				if err := sleepCtx(ctx, jitter(attempt)); err != nil {
					return nil, 0, err
				}
				continue
			}
			return nil, 0, lastErr
		}

		if response.StatusCode >= 200 && response.StatusCode < 300 {
			return responseBody, response.StatusCode, nil
		}

		// A proxy or WAF can answer with HTML; that must not become a decode
		// failure that hides the real status from the caller.
		errorBody := map[string]any{}
		_ = json.Unmarshal(responseBody, &errorBody)

		retryAfter := parseRetryAfter(response.Header, errorBody)

		if retryAllowed && isRetryable(response.StatusCode) && attempt < c.maxRetries-1 {
			if wait, ok := retryDelay(response.StatusCode, attempt, retryAfter); ok {
				if err := sleepCtx(ctx, wait); err != nil {
					return nil, 0, err
				}
				continue
			}
		}
		if retryAfter < 0 {
			retryAfter = 1
		}

		return nil, 0, errorFromResponse(
			response.StatusCode, errorBody, response.Header.Get("X-Request-ID"), retryAfter)
	}

	if lastErr != nil {
		return nil, 0, lastErr
	}
	return nil, 0, &ConnectionError{Op: method + " " + path, Err: errors.New("no attempts made")}
}

func (c *Client) get(ctx context.Context, path string, query url.Values) (map[string]any, error) {
	return c.Do(ctx, http.MethodGet, path, query, nil, "")
}

func (c *Client) post(ctx context.Context, path string, body any, idempotencyKey string) (map[string]any, error) {
	return c.Do(ctx, http.MethodPost, path, nil, body, idempotencyKey)
}

func (c *Client) postHeaderReplay(
	ctx context.Context, path string, body any, idempotencyKey string,
) (map[string]any, error) {
	return c.do(ctx, http.MethodPost, path, nil, body, idempotencyKey, true)
}

func (c *Client) mutationHeaderReplay(
	ctx context.Context, method, path string, body any, idempotencyKey string,
) (map[string]any, error) {
	return c.do(ctx, method, path, nil, body, idempotencyKey, true)
}

func (c *Client) put(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.Do(ctx, http.MethodPut, path, nil, body, "")
}

func (c *Client) putRaw(
	ctx context.Context, path string, body []byte, contentType string,
) (map[string]any, error) {
	return c.Do(ctx, http.MethodPut, path, nil,
		rawRequestBody{data: body, contentType: contentType}, "")
}

func (c *Client) patch(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.Do(ctx, http.MethodPatch, path, nil, body, "")
}

func (c *Client) delete(ctx context.Context, path string) (map[string]any, error) {
	return c.Do(ctx, http.MethodDelete, path, nil, nil, "")
}

func (c *Client) deleteBody(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.Do(ctx, http.MethodDelete, path, nil, body, "")
}

func (c *Client) deleteQuery(
	ctx context.Context, path string, query url.Values,
) (map[string]any, error) {
	return c.Do(ctx, http.MethodDelete, path, query, nil, "")
}

// isRetryable reports whether a status is worth another attempt.
//
// 429 and 5xx are transient by definition. A 4xx is the API saying the request
// itself is wrong; retrying only burns rate-limit budget and delays the error
// the caller needs to see.
func isRetryable(status int) bool {
	return status == http.StatusTooManyRequests ||
		status == http.StatusRequestTimeout ||
		(status >= 500 && status < 600)
}

// sendOnce stops net/http from sending a request again on its own.
//
// When a kept connection turns out to be closed, http.Transport repeats a
// request it takes for idempotent, and an Idempotency-Key header is enough for
// that. Here a caller's key on a single-attempt operation is only forwarded:
// the API does not promise to replay its answer. A body the transport cannot
// rewind is the one thing that stops it.
func sendOnce(request *http.Request) {
	if request.Header.Get("Idempotency-Key") == "" {
		return
	}
	if request.Body == nil || request.Body == http.NoBody {
		request.Body = io.NopCloser(bytes.NewReader(nil))
	}
	request.GetBody = nil
}

// jitter returns exponential delay with full jitter, so a fleet of workers
// limited at the same moment does not retry in lockstep and re-limit itself.
func jitter(attempt int) time.Duration {
	ceiling := math.Min(8, 0.25*math.Pow(2, float64(attempt)))
	return time.Duration(rand.Float64() * ceiling * float64(time.Second))
}

// retryDelay says how long to wait before the next attempt. It reports false
// when the server asked for more than the client waits: an earlier attempt
// could not succeed. A negative retryAfter means the server did not say.
func retryDelay(status, attempt int, retryAfter float64) (time.Duration, bool) {
	longest := float64(maxUnavailableWait)
	if status == http.StatusTooManyRequests {
		longest = maxRateLimitWait
	}
	switch {
	case retryAfter > longest:
		return 0, false
	case retryAfter >= 0:
		return time.Duration(retryAfter * float64(time.Second)), true
	case status == http.StatusTooManyRequests:
		return time.Second, true
	default:
		return jitter(attempt), true
	}
}

// sleepCtx waits, but gives up immediately if the caller cancels.
func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return &ConnectionError{Op: "waiting to retry", Err: ctx.Err()}
	}
}

// parseRetryAfter returns the seconds the server asked for, or -1 when it did
// not say.
func parseRetryAfter(header http.Header, body map[string]any) float64 {
	if raw := header.Get("Retry-After"); raw != "" {
		if seconds, err := strconv.ParseFloat(strings.TrimSpace(raw), 64); err == nil && seconds >= 0 {
			return seconds
		}
	}
	// Fall back to the JSON field for routes that predate the headers.
	if seconds, ok := body["retryAfterSeconds"].(float64); ok && seconds >= 0 {
		return seconds
	}
	return -1
}

func newIdempotencyKey() string {
	// A UUID-shaped random string; the exact shape does not matter, only that it
	// is unique per logical call and stable across that call's retries.
	const hex = "0123456789abcdef"
	b := make([]byte, 36)
	for i := range b {
		switch i {
		case 8, 13, 18, 23:
			b[i] = '-'
		default:
			b[i] = hex[rand.Intn(16)]
		}
	}
	return string(b)
}

// escape percent-encodes a path segment, including slashes.
func escape(segment string) string {
	return url.PathEscape(segment)
}

// params builds a request body, dropping nil values so optional fields stay
// optional rather than being sent as JSON null.
func params(pairs ...any) map[string]any {
	if len(pairs)%2 != 0 {
		panic("seatlayer: params takes alternating keys and values")
	}
	out := make(map[string]any, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		key, _ := pairs[i].(string)
		if pairs[i+1] != nil {
			out[key] = pairs[i+1]
		}
	}
	return out
}

func boolOrNil(value bool) any {
	if !value {
		return nil
	}
	return value
}

// pointerOrNil sends an optional pointer field only when it is set, so an
// explicit false or zero still reaches the API.
func pointerOrNil[T any](value *T) any {
	if value == nil {
		return nil
	}
	return *value
}

// flagOrNil sends 1 for a set filter flag, and nothing for an unset one.
func flagOrNil(value bool) any {
	if !value {
		return nil
	}
	return 1
}

func setFlag(values url.Values, key string, value bool) {
	if value {
		values.Set(key, "1")
	}
}

func valuesOrNil[V any](values map[string]V) any {
	if len(values) == 0 {
		return nil
	}
	return values
}

// requestValuer is a nested request object that knows its own wire shape.
type requestValuer interface{ requestValue() map[string]any }

// requestValues encodes a required list; an empty one is sent as [].
func requestValues[T requestValuer](values []T) []map[string]any {
	out := make([]map[string]any, len(values))
	for i, value := range values {
		out[i] = value.requestValue()
	}
	return out
}

func requestValuesOrNil[T requestValuer](values []T) any {
	if len(values) == 0 {
		return nil
	}
	return requestValues(values)
}

func requestValueOrNil[T requestValuer](value *T) any {
	if value == nil {
		return nil
	}
	return (*value).requestValue()
}

// decodeResponse projects the transport's forward-compatible JSON object into
// a named public wire type. Unknown additive fields remain harmless.
func decodeResponse[T any](response map[string]any) (T, error) {
	var decoded T
	encoded, err := json.Marshal(response)
	if err != nil {
		return decoded, fmt.Errorf("seatlayer: encoding response projection: %w", err)
	}
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		return decoded, fmt.Errorf("seatlayer: decoding response projection: %w", err)
	}
	return decoded, nil
}
