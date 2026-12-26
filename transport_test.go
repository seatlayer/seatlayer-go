package seatlayer

import (
	"bufio"
	"context"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// socketServer answers request n with answer(n). An empty answer drops the
// connection, and so does one that promises more than it sends.
type socketServer struct {
	mu sync.Mutex
	// arrived holds "<connection number> <METHOD> <path>" for every request.
	arrived []string
}

func (s *socketServer) requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.arrived)
}

func serveSocket(t *testing.T, answer func(n int) string) (*Client, *socketServer) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &socketServer{}
	go func() {
		for number := 1; ; number++ {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			go server.serve(connection, number, answer)
		}
	}()
	transport := &http.Transport{}
	t.Cleanup(func() {
		transport.CloseIdleConnections()
		listener.Close()
	})
	client, err := New("sk_test_abc", WithBaseURL("http://"+listener.Addr().String()),
		WithHTTPClient(&http.Client{Transport: transport, Timeout: 5 * time.Second}))
	if err != nil {
		t.Fatal(err)
	}
	return client, server
}

func (s *socketServer) serve(connection net.Conn, number int, answer func(n int) string) {
	defer connection.Close()
	reader := bufio.NewReader(connection)
	for {
		request, err := http.ReadRequest(reader)
		if err != nil {
			return
		}
		_, _ = io.Copy(io.Discard, request.Body)
		s.mu.Lock()
		s.arrived = append(s.arrived, strings.Join(
			[]string{strconv.Itoa(number), request.Method, request.URL.Path}, " "))
		reply := answer(len(s.arrived))
		s.mu.Unlock()
		if _, err := io.WriteString(connection, reply); err != nil ||
			reply == "" || strings.Contains(reply, "Content-Length: 100") {
			return
		}
	}
}

const (
	wholeAnswer = "HTTP/1.1 200 OK\r\nContent-Length: 13\r\n\r\n{\"events\":[]}"
	cutAnswer   = "HTTP/1.1 200 OK\r\nContent-Length: 100\r\n\r\n{\"events\":"
	cutConflict = "HTTP/1.1 409 Conflict\r\nContent-Length: 100\r\n\r\n{\"error\":"
)

func TestSingleAttemptMutationIsNotResentOnAClosedConnection(t *testing.T) {
	// The first request on a connection is answered, the next one is dropped:
	// what a mutation meets when the server closes an idle connection.
	client, server := serveSocket(t, func(n int) string {
		if n%2 == 1 {
			return wholeAnswer
		}
		return ""
	})
	ctx := context.Background()
	mutations := []func() error{
		func() error {
			_, err := client.Inventory.Hold(ctx, "gala", HoldParams{
				Labels: []string{"A-1"}, ReplaceHoldID: "h_0", IdempotencyKey: "order-1",
			})
			return err
		},
		func() error {
			_, err := client.Do(ctx, http.MethodPost, "/v1/no-body", nil, nil, "order-2")
			return err
		},
	}
	for _, mutate := range mutations {
		if _, err := client.Ready(ctx); err != nil {
			t.Fatal(err)
		}
		var lost *ConnectionError
		if err := mutate(); !errors.As(err, &lost) {
			t.Fatalf("got %v, want a ConnectionError", err)
		}
	}
	want := []string{
		"1 GET /health/ready", "1 POST /v1/events/gala/hold",
		"2 GET /health/ready", "2 POST /v1/no-body",
	}
	if got := server.requests(); !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCutAnswers(t *testing.T) {
	ctx := context.Background()
	client, server := serveSocket(t, func(n int) string {
		if n == 1 {
			return cutAnswer
		}
		return wholeAnswer
	})
	if _, err := client.Ready(ctx); err != nil {
		t.Fatalf("a read must be retried: %v", err)
	}
	if got := len(server.requests()); got != 2 {
		t.Fatalf("got %d requests, want 2", got)
	}

	client, _ = serveSocket(t, func(int) string { return cutConflict })
	var conflict *ConflictError
	if _, err := client.Events.Close(ctx, "gala"); !errors.As(err, &conflict) {
		t.Fatalf("got %v, want a ConflictError", err)
	}
}

func TestAnswerWait(t *testing.T) {
	for _, c := range []struct {
		status, failures int
		retryAfter       float64
		least, most      time.Duration
		retry            bool
	}{
		{503, 1, 5, 5 * time.Second, 6 * time.Second, true},
		{503, 1, 600, 0, 0, false},
		{429, 1, 60, time.Minute, time.Minute + time.Second, true},
		{429, 1, 3600, 0, 0, false},
		{429, 1, -1, time.Second, 1250 * time.Millisecond, true},
		{500, 1, -1, 500 * time.Millisecond, 625 * time.Millisecond, true},
		{500, 3, 0, 2 * time.Second, 2500 * time.Millisecond, true},
		{500, 40, -1, 8 * time.Second, 9 * time.Second, true},
	} {
		got, retry := answerWait(c.status, c.failures, c.retryAfter)
		if got < c.least || got > c.most || retry != c.retry {
			t.Errorf("answerWait(%d, %d, %v) = %v, %v; want %v to %v, %v",
				c.status, c.failures, c.retryAfter, got, retry, c.least, c.most, c.retry)
		}
	}
}

func TestLongRateLimitComesBackAtOnce(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.Header().Set("Retry-After", "3600")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()
	client, err := New("sk_test_abc", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	var limited *RateLimitError
	if _, err := client.Ready(context.Background()); !errors.As(err, &limited) {
		t.Fatalf("got %v, want a RateLimitError", err)
	}
	if attempts != 1 || limited.RetryAfter != 3600 {
		t.Fatalf("got %d attempts and RetryAfter %v", attempts, limited.RetryAfter)
	}
}

func TestVersionIsTheOneTheChangelogReleases(t *testing.T) {
	changelog, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	release := regexp.MustCompile(`(?m)^## (\d+\.\d+\.\d+)`).FindSubmatch(changelog)
	if release == nil || string(release[1]) != Version {
		t.Fatalf("CHANGELOG.md starts with %q, Version is %q", release, Version)
	}
}

// Over HTTP/2 a request that gets no answer leaves its connection open, and the
// next one would wait on it too.
func TestTheDefaultTransportSpeaksHTTP1(t *testing.T) {
	protocols := make(chan string, 1)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		protocols <- r.Proto
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()

	client, err := New("sk_test_abc", WithBaseURL(server.URL), WithHTTPClient(&http.Client{Timeout: time.Second}))
	if err != nil {
		t.Fatal(err)
	}
	client.httpClient.Transport.(*http.Transport).TLSClientConfig.RootCAs = certificatesOf(server)
	if _, err := client.Ready(context.Background()); err != nil {
		t.Fatal(err)
	}
	if protocol := <-protocols; protocol != "HTTP/1.1" {
		t.Errorf("the request went out as %s, want HTTP/1.1", protocol)
	}

	own := &http.Transport{}
	client, err = New("sk_test_abc", WithHTTPClient(&http.Client{Transport: own}))
	if err != nil || client.httpClient.Transport != own {
		t.Errorf("got transport %v (%v), want the one that was supplied", client.httpClient.Transport, err)
	}
}

func certificatesOf(server *httptest.Server) *x509.CertPool {
	pool := x509.NewCertPool()
	pool.AddCert(server.Certificate())
	return pool
}
