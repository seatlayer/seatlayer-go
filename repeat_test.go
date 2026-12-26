package seatlayer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// try is what one try of a scripted client gets: an answer, or no answer.
type try struct {
	status     int
	body       string
	retryAfter string
	err        error
	// refused fails before the request got a connection.
	refused bool
}

type sentTry struct {
	key  string
	body map[string]any
	left time.Duration
}

type scripted struct {
	t     *testing.T
	tries []try
	sent  []sentTry
	waits []time.Duration
}

func (s *scripted) RoundTrip(request *http.Request) (*http.Response, error) {
	one := sentTry{key: request.Header.Get("Idempotency-Key")}
	if request.Body != nil {
		_ = json.NewDecoder(request.Body).Decode(&one.body)
	}
	deadline, _ := request.Context().Deadline()
	one.left = time.Until(deadline).Round(time.Second)
	s.sent = append(s.sent, one)
	if len(s.sent) > len(s.tries) {
		s.t.Errorf("more requests than scripted tries (%d)", len(s.sent))
		return nil, errors.New("no scripted try")
	}
	next := s.tries[len(s.sent)-1]
	trace := httptrace.ContextClientTrace(request.Context())
	trace.GetConn("api:443")
	if next.refused {
		return nil, &net.OpError{Op: "dial", Err: errors.New("connection refused")}
	}
	trace.GotConn(httptrace.GotConnInfo{})
	if next.err != nil {
		return nil, next.err
	}
	response := &http.Response{StatusCode: next.status, Header: http.Header{},
		Body: io.NopCloser(strings.NewReader(next.body)), Request: request}
	if next.retryAfter != "" {
		response.Header.Set("Retry-After", next.retryAfter)
	}
	return response, nil
}

func scriptedClient(t *testing.T, tries []try, options ...Option) (*Client, *scripted) {
	t.Helper()
	script := &scripted{t: t, tries: tries}
	client, err := New("sk_test_abc", append([]Option{
		WithHTTPClient(&http.Client{Transport: script, Timeout: DefaultTimeout}),
	}, options...)...)
	if err != nil {
		t.Fatal(err)
	}
	client.sleep = func(ctx context.Context, wait time.Duration) error {
		script.waits = append(script.waits, wait)
		return ctx.Err()
	}
	return client, script
}

var (
	away    = try{status: 503, body: `{"error":"unavailable"}`}
	lost    = try{err: errors.New("connection reset by peer")}
	refused = try{refused: true}
	running = try{status: 409, body: `{"error":"idempotency_in_progress"}`, retryAfter: "1"}
	done    = try{status: 200, body: `{"ok":true}`}
	held    = try{status: 201, body: `{"ok":true,"holdId":"h_1"}`}
)

func statusOf(err error) int {
	var apiError *APIError
	var limited *RateLimitError
	switch {
	case errors.As(err, &apiError):
		return apiError.Status
	case errors.As(err, &limited):
		return limited.Status
	}
	return 0
}

func TestAReadOutlastsAShortOutage(t *testing.T) {
	client, script := scriptedClient(t, []try{away, refused, lost, away, done})
	if _, err := client.Ready(context.Background()); err != nil {
		t.Fatal(err)
	}
	waits := []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second, 4 * time.Second}
	for i, least := range waits {
		if wait := script.waits[i]; wait < least || wait > least*5/4 {
			t.Errorf("wait %d = %v, want %v and up to a quarter more", i+1, wait, least)
		}
	}

	client, script = scriptedClient(t, []try{away, away, away, away, {status: 502}})
	if _, err := client.Ready(context.Background()); statusOf(err) != 502 || len(script.sent) != 5 {
		t.Fatalf("got %v after %d tries, want the last failure after 5", err, len(script.sent))
	}
}

func TestTimeLimits(t *testing.T) {
	ctx := context.Background()
	client, script := scriptedClient(t, []try{lost, done})
	_, _ = client.Ready(ctx)
	if script.sent[0].left != 5*time.Second || script.sent[1].left <= 5*time.Second {
		t.Fatalf("a first read gets 5 seconds and the next one the full time, got %+v", script.sent)
	}

	client, script = scriptedClient(t, []try{done, {status: 200, body: "a,b"}})
	_, _ = client.Events.Close(ctx, "ev_1")
	_, _ = client.getText(ctx, "/v1/export.csv", nil, "text/csv")
	for _, one := range script.sent {
		if one.left <= 5*time.Second {
			t.Fatalf("changes and downloads are never cut early, got %+v", script.sent)
		}
	}

	client, script = scriptedClient(t, []try{away}, WithTotalTimeout(1200*time.Millisecond))
	if _, err := client.Ready(ctx); statusOf(err) != 503 || len(script.sent) != 1 {
		t.Fatalf("got %v after %d tries, want no try without time for it", err, len(script.sent))
	}

	short, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer cancel()
	client, script = scriptedClient(t, []try{away})
	if _, err := client.Ready(short); statusOf(err) != 503 || len(script.sent) != 1 {
		t.Fatalf("got %v after %d tries, want the answer before the caller's deadline", err, len(script.sent))
	}
}

func TestARateLimitMayPassTheDefaultTotalButNeverAChosenOne(t *testing.T) {
	limited := try{status: 429, retryAfter: "60"}
	client, script := scriptedClient(t, []try{limited, done})
	if _, err := client.Ready(context.Background()); err != nil || script.waits[0] < time.Minute {
		t.Fatalf("got %v after waiting %v", err, script.waits)
	}
	client, script = scriptedClient(t, []try{limited}, WithTotalTimeout(time.Minute))
	if _, err := client.Ready(context.Background()); statusOf(err) != 429 || len(script.sent) != 1 {
		t.Fatalf("got %v after %d tries", err, len(script.sent))
	}
}

func TestAChangeThatCouldHappenTwice(t *testing.T) {
	ctx := context.Background()
	for _, failure := range []try{lost, away, {status: 500}, {status: 408}} {
		client, script := scriptedClient(t, []try{failure})
		if _, err := client.Inventory.Block(ctx, "ev_1", []string{"A-1"}); err == nil || len(script.sent) != 1 {
			t.Fatalf("%+v: got %v after %d tries, want one", failure, err, len(script.sent))
		}
	}
	client, script := scriptedClient(t, []try{refused, {status: 429, retryAfter: "1"}, done})
	if _, err := client.Inventory.Block(ctx, "ev_1", []string{"A-1"}); err != nil || len(script.sent) != 3 {
		t.Fatalf("got %v after %d tries, want it sent again when the API did nothing", err, len(script.sent))
	}
}

func TestARealSocketThatRefusesOrDrops(t *testing.T) {
	client, server := serveSocket(t, func(int) string { return "" })
	client.maxRetries = 2
	waits := 0
	client.sleep = func(context.Context, time.Duration) error { waits++; return nil }
	ctx := context.Background()
	if _, err := client.Inventory.Block(ctx, "ev_1", []string{"A-1"}); err == nil || waits != 0 {
		t.Fatalf("got %v after %d waits: a dropped change must not go out again", err, waits)
	}
	if got := len(server.requests()); got != 1 {
		t.Fatalf("got %d requests, want 1", got)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	client.baseURL = "http://" + listener.Addr().String()
	listener.Close()
	if _, err := client.Inventory.Block(ctx, "ev_1", []string{"A-1"}); err == nil || waits != 1 {
		t.Fatalf("got %v after %d waits: a refused change must be tried again", err, waits)
	}
}

func TestARefund(t *testing.T) {
	ctx := context.Background()
	refund := func(client *Client) error {
		_, err := client.Orders.RefundEventOrder(ctx, "ev_1", "ord_1", nil)
		return err
	}

	client, script := scriptedClient(t, []try{lost, running, running, running, running, running, done})
	if err := refund(client); err != nil {
		t.Fatalf("a refund waits for the try that is still running: %v", err)
	}
	for _, one := range script.sent {
		if one.key == "" || one.key != script.sent[0].key {
			t.Fatalf("every try must carry one key, got %+v", script.sent)
		}
	}

	client, script = scriptedClient(t, []try{{status: 500, body: `{"error":"internal"}`}, running})
	if err := refund(client); statusOf(err) != 500 || len(script.sent) != 2 {
		t.Fatalf("got %v, want the server error and not the key it left open", err)
	}

	client, script = scriptedClient(t, []try{{status: 502, body: `{"error":"refund_unknown","retryable":false}`}})
	if err := refund(client); statusOf(err) != 502 || len(script.sent) != 1 {
		t.Fatalf("got %v after %d tries, want one when the API says so", err, len(script.sent))
	}

	client, script = scriptedClient(t, []try{away}, WithMaxRetries(1))
	var apiError *APIError
	if err := refund(client); !errors.As(err, &apiError) || apiError.IdempotencyKey != script.sent[0].key {
		t.Fatalf("the error must name the key, got %#v", err)
	}
	client, script = scriptedClient(t, []try{lost}, WithMaxRetries(1))
	var noAnswer *ConnectionError
	if err := refund(client); !errors.As(err, &noAnswer) || noAnswer.IdempotencyKey != script.sent[0].key {
		t.Fatalf("the error must name the key, got %#v", err)
	}
}

func TestAHoldGoesOutAgainWithAKeyOfItsOwn(t *testing.T) {
	ctx := context.Background()
	client, script := scriptedClient(t, []try{lost, held, held, away, held})
	hold := HoldParams{Labels: []string{"A-1"}}
	if _, err := client.Inventory.Hold(ctx, "ev_1", hold); err != nil {
		t.Fatal(err)
	}
	hold.IdempotencyKey = "order-1"
	if _, err := client.Inventory.Hold(ctx, "ev_1", hold); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Inventory.HoldBestAvailable(ctx, "ev_1", BestAvailableParams{Qty: 2}); err != nil {
		t.Fatal(err)
	}
	keys, headers := []any{}, []string{}
	for _, one := range script.sent {
		keys, headers = append(keys, one.body["idempotencyKey"]), append(headers, one.key)
	}
	if keys[0] != keys[1] || keys[3] != keys[4] || keys[1] == keys[2] || keys[2] == keys[3] {
		t.Fatalf("every hold needs one key of its own, got %v", keys)
	}
	if want := []string{"", "", "order-1", "", ""}; !slices.Equal(headers, want) {
		t.Fatalf("got headers %q, want %q", headers, want)
	}

	client, script = scriptedClient(t, []try{lost})
	if _, err := client.Inventory.Hold(ctx, "ev_1", HoldParams{
		Labels: []string{"A-1"}, ReplaceHoldID: "h_0",
	}); err == nil || script.sent[0].body["idempotencyKey"] != nil {
		t.Fatalf("a hold that replaces another one is sent once without a key, got %+v", script.sent)
	}

	client, script = scriptedClient(t, []try{lost, done})
	if _, err := client.Inventory.Release(ctx, "ev_1", []string{"A-1"}, "h_1"); err != nil {
		t.Fatalf("a release goes out again: %v", err)
	}
}

func TestABookingThatALostTryMadeStillNamesItsObjects(t *testing.T) {
	repeated := try{status: 200, body: `{"ok":true,"booked":[],"alreadyBooked":["A-1"]}`}
	client, _ := scriptedClient(t, []try{lost, repeated, repeated})
	for _, want := range []int{1, 0} {
		// Without a lost try the answer is passed on as it is.
		booking, err := client.Inventory.BoxOfficeBook(context.Background(), "ev_1", []string{"A-1"}, "order-1")
		if err != nil {
			t.Fatal(err)
		}
		if booked, _ := booking["booked"].([]any); len(booked) != want {
			t.Fatalf("booked = %v, want %d objects", booking["booked"], want)
		}
	}
}

func TestASeasonOrRunBookingGoesOutAgainUnderItsActionID(t *testing.T) {
	ctx := context.Background()
	calls := map[string]func(*Client) (map[string]any, error){
		"season booking": func(c *Client) (map[string]any, error) {
			return c.Seasons.BookHold(ctx, "sea_1", "sop_1", "book-1", "order-1")
		},
		"season cancel": func(c *Client) (map[string]any, error) {
			return c.Seasons.CancelBooking(ctx, "sea_1", "book-1", SeasonCancelBookingParams{
				CancelActionID: "cancel-1", BookingRef: "order-1", PlanActivationID: "pa_1", RightDisposition: "release",
			})
		},
		"renewal": func(c *Client) (map[string]any, error) {
			return c.Seasons.CommitRenewalOffer(ctx, "sea_1", "sro_1", "commit-1", "order-1", "order-1", "pa_1")
		},
		"run booking": func(c *Client) (map[string]any, error) {
			return c.PerformanceGroups.BookHold(ctx, "pg_1", "pgh_1", "book-1", "order-1")
		},
	}
	for name, call := range calls {
		client, script := scriptedClient(t, []try{
			lost, {status: 503, body: `{"error":"temporarily_unavailable"}`}, {status: 200, body: `{}`},
		})
		if _, err := call(client); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(script.sent) != 3 || !reflect.DeepEqual(script.sent[0].body, script.sent[1].body) ||
			!reflect.DeepEqual(script.sent[0].body, script.sent[2].body) {
			t.Fatalf("%s: sent %+v, want the same body three times", name, script.sent)
		}
	}
}
