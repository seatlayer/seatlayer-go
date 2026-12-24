package seatlayer

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ErrWebhookVerification means the delivery did not come from SeatLayer.
// Respond 401 and do not process it.
var ErrWebhookVerification = errors.New("seatlayer: webhook verification failed")

// VerifyWebhook checks a delivery's signature and returns its decoded payload.
//
// payload must be the RAW request body — in net/http that is io.ReadAll(r.Body)
// before any decoding. Re-serialising a decoded body reorders keys and changes
// whitespace, so verification fails; the usual "fix" for that is to disable
// verification, which is why this takes bytes and does the work for you.
//
// Errors wrap ErrWebhookVerification, so callers can test with errors.Is.
//
// NOTE ON REPLAY: this signature covers the body only, so a captured delivery
// stays valid. VerifyTimedWebhook refuses an old one. With either, record each
// event's occurrenceId and ignore repeats: SeatLayer sends an event again when
// your endpoint did not answer.
func VerifyWebhook(payload []byte, signature, secret string) (map[string]any, error) {
	if secret == "" {
		return nil, fmt.Errorf("%w: a signing secret is required", ErrWebhookVerification)
	}
	if signature == "" {
		return nil, fmt.Errorf("%w: missing X-SeatLayer-Signature header", ErrWebhookVerification)
	}

	scheme, provided, found := strings.Cut(signature, "=")
	if !found || scheme != "sha256" || provided == "" {
		return nil, fmt.Errorf(
			"%w: unsupported signature format %q, expected \"sha256=<hex>\"", ErrWebhookVerification, signature)
	}

	return verifiedPayload(payload, "", provided, secret)
}

// DefaultWebhookTolerance is the window VerifyTimedWebhook uses when it is given
// none.
const DefaultWebhookTolerance = 5 * time.Minute

// Anything after v1 is ignored, so a later signature version can be added to the
// header.
var timedSignature = regexp.MustCompile(`^t=([0-9]{1,12}),v1=([0-9a-f]{64})(?:,|$)`)

// VerifyTimedWebhook checks a delivery's timed signature, refuses one sent too
// long ago, and returns its decoded payload. Call it instead of VerifyWebhook.
//
// signature is the X-SeatLayer-Timed-Signature header, which every delivery
// carries, and payload the RAW request body. A delivery more than tolerance from
// your server's clock is refused, so someone who captured one cannot send it
// again later. A tolerance of 0 is DefaultWebhookTolerance. A retry by SeatLayer
// is signed anew, so it passes.
//
// Errors wrap ErrWebhookVerification, so callers can test with errors.Is.
func VerifyTimedWebhook(
	payload []byte, signature, secret string, tolerance time.Duration,
) (map[string]any, error) {
	if secret == "" {
		return nil, fmt.Errorf("%w: a signing secret is required", ErrWebhookVerification)
	}
	if signature == "" {
		return nil, fmt.Errorf("%w: missing X-SeatLayer-Timed-Signature header", ErrWebhookVerification)
	}
	match := timedSignature.FindStringSubmatch(signature)
	if match == nil {
		return nil, fmt.Errorf("%w: unsupported signature format %q, expected \"t=<unix seconds>,v1=<hex>\"",
			ErrWebhookVerification, signature)
	}
	event, err := verifiedPayload(payload, match[1]+".", match[2], secret)
	if err != nil {
		return nil, err
	}

	if tolerance <= 0 {
		tolerance = DefaultWebhookTolerance
	}
	sentAt, err := strconv.ParseInt(match[1], 10, 64)
	if err != nil || time.Since(time.Unix(sentAt, 0)).Abs() > tolerance {
		return nil, fmt.Errorf("%w: the delivery was sent more than %s from this server's clock",
			ErrWebhookVerification, tolerance)
	}
	return event, nil
}

// verifiedPayload decodes payload once provided is the HMAC of prefix and it.
func verifiedPayload(payload []byte, prefix, provided, secret string) (map[string]any, error) {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(prefix))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))

	// hmac.Equal is constant time and handles a length mismatch without leaking
	// which of the two failures occurred.
	if !hmac.Equal([]byte(expected), []byte(provided)) {
		return nil, fmt.Errorf("%w: signature did not match", ErrWebhookVerification)
	}

	var event map[string]any
	if err := json.Unmarshal(payload, &event); err != nil {
		return nil, fmt.Errorf(
			"%w: signature verified but the body is not valid JSON: %v", ErrWebhookVerification, err)
	}
	return event, nil
}
