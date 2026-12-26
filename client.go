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
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	// DefaultMaxRetries is the most times one call is sent, the first included.
	DefaultMaxRetries = 5
	// DefaultTimeout is the time limit of one try. The first try of a read gets
	// at most five seconds.
	DefaultTimeout = 30 * time.Second
	// DefaultTotalTimeout is the time limit of the whole call, with every try and
	// wait. A longer http.Client Timeout raises it. Only the wait a 429 asks for
	// may go past it; a limit set with WithTotalTimeout is never passed.
	DefaultTotalTimeout = time.Minute

	// Version is this module's release; the User-Agent carries it so the API can
	// tell SDK versions apart.
	Version = "0.13.0"

	userAgent = "seatlayer-go/" + Version

	// Connections that are kept, and for how long. Firewalls and NATs drop idle
	// ones without a word.
	maxIdleConnections = 10
	maxIdleTime        = time.Minute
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
	// totalTimeout is zero until the caller sets one.
	totalTimeout time.Duration
	sleep        func(context.Context, time.Duration) error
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

// WithMaxRetries sets the most times one call is sent, the first included. 1
// turns repeats off.
func WithMaxRetries(attempts int) Option {
	return func(c *Client) { c.maxRetries = attempts }
}

// WithTotalTimeout sets the time limit of the whole call, with every try and
// wait. See DefaultTotalTimeout.
func WithTotalTimeout(limit time.Duration) Option {
	return func(c *Client) { c.totalTimeout = limit }
}

// WithHTTPClient supplies your own http.Client — for a custom transport, a
// proxy, or a test server. Its Timeout is the time limit of one try. Without a
// Transport it gets the SDK's own.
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
		sleep:      sleepCtx,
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
	client.httpClient = withOwnConnections(client.httpClient)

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

// withOwnConnections gives an http.Client without a Transport one that speaks
// HTTP/1.1. A kept connection can die without a word. Over HTTP/1.1 the request
// that gets no answer takes its connection down with it; over HTTP/2 all later
// requests would go on waiting on the same dead one.
func withOwnConnections(httpClient *http.Client) *http.Client {
	// A replaced DefaultTransport (tracing, a mock) is there to be used.
	standard, ok := http.DefaultTransport.(*http.Transport)
	if httpClient.Transport != nil || !ok {
		return httpClient
	}
	transport := standard.Clone()
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{}
	}
	transport.TLSClientConfig.NextProtos = []string{"http/1.1"}
	transport.ForceAttemptHTTP2 = false
	transport.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
	transport.MaxIdleConnsPerHost = maxIdleConnections
	transport.IdleConnTimeout = maxIdleTime
	own := *httpClient
	own.Transport = transport
	return &own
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

// Do is the escape hatch for surface this SDK does not wrap yet. A read is sent
// again when it fails. A change is sent once, because the SDK cannot know that
// an unknown operation is safe to repeat.
func (c *Client) Do(
	ctx context.Context,
	method, path string,
	query url.Values,
	body any,
	idempotencyKey string,
) (map[string]any, error) {
	again := repeatOnce
	if method == http.MethodGet || method == http.MethodHead {
		again = repeatRead
	}
	decoded, _, err := c.do(ctx, method, path, query, body, idempotencyKey, again)
	return decoded, err
}

// do keeps the repeat policy out of the raw escape hatch: only resource methods
// say that a mutation may be sent again. It reports whether the request was
// sent more than once.
func (c *Client) do(
	ctx context.Context,
	method, path string,
	query url.Values,
	body any,
	idempotencyKey string,
	again repeat,
) (map[string]any, bool, error) {
	answer, err := c.send(ctx, method, path, query, body, idempotencyKey, again, "application/json")
	if err != nil {
		return nil, false, err
	}
	if answer.status == http.StatusNoContent || len(answer.body) == 0 {
		return map[string]any{}, answer.repeated, nil
	}
	var decoded map[string]any
	if err := json.Unmarshal(answer.body, &decoded); err != nil {
		return nil, false, fmt.Errorf("seatlayer: decoding response: %w", err)
	}
	return decoded, answer.repeated, nil
}

// getText reads a route that answers with text rather than JSON, such as a
// CSV export, and returns the body unchanged. Errors still arrive as JSON and
// map to the usual error types.
func (c *Client) getText(
	ctx context.Context, path string, query url.Values, accept string,
) (string, error) {
	answer, err := c.send(ctx, http.MethodGet, path, query, nil, "", repeatRead, accept)
	if err != nil {
		return "", err
	}
	return string(answer.body), nil
}

// answer is a success: its raw body, and whether the request was sent more than
// once. The answer may then be about an earlier try.
type answer struct {
	status   int
	body     []byte
	repeated bool
}

// send runs one logical request with its repeat policy. Callers decide how to
// read the body.
func (c *Client) send(
	ctx context.Context,
	method, path string,
	query url.Values,
	body any,
	idempotencyKey string,
	again repeat,
	accept string,
) (answer, error) {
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
				return answer{}, fmt.Errorf("seatlayer: encoding request body: %w", err)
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

	replayKey := ""
	if again != repeatRead {
		key := idempotencyKey
		if key == "" && again == repeatReplay {
			key = newIdempotencyKey()
		}
		if key != "" {
			if !idempotencyKeyPattern.MatchString(key) {
				return answer{}, fmt.Errorf(
					"seatlayer: invalid Idempotency-Key %q: allowed characters are A-Z a-z 0-9 . _ : - and the length must be 1-128",
					key)
			}
			// Set once before the loop, so every try carries one key.
			header.Set("Idempotency-Key", key)
		}
		if again == repeatReplay {
			replayKey = key
		}
	}

	totalTries := max(1, c.maxRetries)
	totalTimeout := c.totalTimeout
	if totalTimeout <= 0 {
		totalTimeout = max(DefaultTotalTimeout, c.httpClient.Timeout)
	}
	deadline := time.Now().Add(totalTimeout)

	// Tries that got no usable answer. An answer that the first try is still
	// running is not one.
	failures, stillRunning := 0, 0
	var crashed error
	for sent := 1; ; sent++ {
		lastTry := failures >= totalTries-1
		limit := time.Until(deadline)
		// A long download is not cut short: it is being answered.
		if again == repeatRead && sent == 1 && !lastTry && accept == "application/json" {
			limit = min(limit, firstReadTimeout)
		}
		status, responseHeader, responseBody, neverSent, err := c.try(
			ctx, limit, method, endpoint, header, payload, again)
		if err == nil && status >= 200 && status < 300 {
			return answer{status: status, body: responseBody, repeated: sent > 1}, nil
		}

		var failure error
		var wait time.Duration
		var retry, rateLimited bool
		if err != nil {
			// A cancelled context is the caller's decision, not a transient fault.
			if ctx.Err() != nil {
				err = ctx.Err()
			}
			failure = &ConnectionError{Op: method + " " + path, Err: err, IdempotencyKey: replayKey}
			failures++
			retry = ctx.Err() == nil && !lastTry && (again != repeatOnce || neverSent)
			wait = failureWait(failures)
		} else {
			// A proxy or WAF can answer with HTML; that must not become a decode
			// failure that hides the real status from the caller.
			errorBody := map[string]any{}
			_ = json.Unmarshal(responseBody, &errorBody)
			retryAfter := parseRetryAfter(responseHeader, errorBody)
			failure = errorFromResponse(status, errorBody, responseHeader.Get("X-Request-ID"),
				retryAfter, replayKey)

			if again == repeatReplay && status == http.StatusConflict &&
				firstString(errorBody["code"], errorBody["error"], "") == "idempotency_in_progress" {
				// An earlier try is still running, and its answer will be this call's
				// answer. After a 500 nothing is running any more: the 500 is the news.
				if crashed != nil {
					return answer{}, crashed
				}
				stillRunning++
				wait, retry = answerWait(status, min(stillRunning, 4), retryAfter)
			} else {
				failures++
				if status == http.StatusInternalServerError {
					crashed = failure
				}
				rateLimited = status == http.StatusTooManyRequests
				wait, retry = answerWait(status, failures, retryAfter)
				retry = retry && !lastTry && isRetryable(status) &&
					// A refused call did nothing. After any other failure a call that could
					// happen twice is not repeated.
					(again != repeatOnce || rateLimited) &&
					// The API knows when even the same key must not be sent again.
					!(again == repeatReplay && errorBody["retryable"] == false)
			}
		}

		if !retry {
			return answer{}, failure
		}
		if rateLimited && c.totalTimeout <= 0 {
			deadline = deadline.Add(wait)
		}
		end := deadline
		if callerEnd, ok := ctx.Deadline(); ok && callerEnd.Before(end) {
			end = callerEnd
		}
		if time.Until(end)-wait < shortestTry {
			return answer{}, failure
		}
		if err := c.sleep(ctx, wait); err != nil {
			return answer{}, err
		}
	}
}

// try sends the request once and reads the whole answer within the limit. It
// reports whether a failed request certainly never went out.
func (c *Client) try(
	ctx context.Context,
	limit time.Duration,
	method, endpoint string,
	header http.Header,
	payload []byte,
	again repeat,
) (status int, responseHeader http.Header, body []byte, neverSent bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	trace := &connectionTrace{}

	var reader io.Reader
	if payload != nil {
		reader = bytes.NewReader(payload)
	}
	request, err := http.NewRequestWithContext(trace.context(ctx), method, endpoint, reader)
	if err != nil {
		return 0, nil, nil, false, fmt.Errorf("building request: %w", err)
	}
	request.Header = header.Clone()
	if again == repeatOnce {
		sendOnce(request)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return 0, nil, nil, trace.neverSent(), err
	}
	defer response.Body.Close()
	body, err = io.ReadAll(response.Body)
	// A cut error answer still has its status, which says more than the cut
	// does, so only a cut success counts as a failed connection.
	if err != nil && response.StatusCode < 400 {
		return 0, nil, nil, false, err
	}
	return response.StatusCode, response.Header, body, false, nil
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
	return c.mutationHeaderReplay(ctx, http.MethodPost, path, body, idempotencyKey)
}

func (c *Client) mutationHeaderReplay(
	ctx context.Context, method, path string, body any, idempotencyKey string,
) (map[string]any, error) {
	decoded, _, err := c.do(ctx, method, path, nil, body, idempotencyKey, repeatReplay)
	return decoded, err
}

// postSafeToRepeat sends a mutation whose body names what it does, so the API
// does it once however often it arrives. It reports whether the request was
// sent more than once: the answer may then be about the earlier try.
func (c *Client) postSafeToRepeat(
	ctx context.Context, path string, body any, idempotencyKey string,
) (map[string]any, bool, error) {
	return c.do(ctx, http.MethodPost, path, nil, body, idempotencyKey, repeatSafe)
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
