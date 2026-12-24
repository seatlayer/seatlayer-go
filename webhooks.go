package seatlayer

import (
	"context"
	"errors"
	"net/url"
	"strconv"
)

// WebhooksService manages webhook subscriptions. To VERIFY a delivery, see
// VerifyWebhook.
type WebhooksService struct{ client *Client }

// List returns the webhook subscriptions.
func (s *WebhooksService) List(ctx context.Context) (WebhookList, error) {
	response, err := s.client.get(ctx, "/v1/webhooks", nil)
	if err != nil {
		return WebhookList{}, err
	}
	return decodeResponse[WebhookList](response)
}

// Create registers a subscription. The response carries the signing secret once.
func (s *WebhooksService) Create(
	ctx context.Context, targetURL string, events []WebhookEventName,
) (WebhookCreateEnvelope, error) {
	if err := requireWebhookEvents(events); err != nil {
		return WebhookCreateEnvelope{}, err
	}
	response, err := s.client.post(ctx, "/v1/webhooks",
		params("url", targetURL, "events", events), "")
	if err != nil {
		return WebhookCreateEnvelope{}, err
	}
	return decodeResponse[WebhookCreateEnvelope](response)
}

// WebhookUpdateParams describes the only mutable subscription fields.
type WebhookUpdateParams struct {
	URL      string
	Events   []WebhookEventName
	Disabled *bool
}

// Update changes a subscription.
func (s *WebhooksService) Update(
	ctx context.Context, webhookID string, p WebhookUpdateParams,
) (WebhookEnvelope, error) {
	if p.Events != nil {
		if err := requireWebhookEvents(p.Events); err != nil {
			return WebhookEnvelope{}, err
		}
	}
	response, err := s.client.patch(ctx, "/v1/webhooks/"+escape(webhookID), params(
		"url", stringOrNil(p.URL),
		"events", webhookEventsOrNil(p.Events),
		"disabled", pointerOrNil(p.Disabled),
	))
	if err != nil {
		return WebhookEnvelope{}, err
	}
	return decodeResponse[WebhookEnvelope](response)
}

// Delete removes a subscription.
func (s *WebhooksService) Delete(ctx context.Context, webhookID string) error {
	_, err := s.client.delete(ctx, "/v1/webhooks/"+escape(webhookID))
	return err
}

// SendTest sends a test delivery and reads what your address answered. A webhook
// that waits for its first test, or that SeatLayer paused after too many
// failures, turns on when the test works. It is single-attempt.
//
// This is verifyWebhook in the API reference. VerifyWebhook is the function that
// checks a delivery's signature.
func (s *WebhooksService) SendTest(ctx context.Context, webhookID string) (WebhookTestEnvelope, error) {
	response, err := s.client.post(ctx, "/v1/webhooks/"+escape(webhookID)+"/verify", nil, "")
	if err != nil {
		return WebhookTestEnvelope{}, err
	}
	return decodeResponse[WebhookTestEnvelope](response)
}

// RotateSecret replaces a webhook's signing secret. The new secret is returned
// once; the webhook and its history stay as they are. It is single-attempt.
func (s *WebhooksService) RotateSecret(ctx context.Context, webhookID string) (map[string]any, error) {
	return s.client.post(ctx, "/v1/webhooks/"+escape(webhookID)+"/rotate-secret", nil, "")
}

// WebhookDeliveryListParams filters and pages delivery attempts.
type WebhookDeliveryListParams struct {
	Limit  int
	Status WebhookDeliveryStatus
	Before int64
}

// ListDeliveries returns recent delivery attempts for a subscription. The
// optional params value preserves the original no-filter call shape.
func (s *WebhooksService) ListDeliveries(
	ctx context.Context, webhookID string, options ...WebhookDeliveryListParams,
) (WebhookDeliveryPage, error) {
	if len(options) > 1 {
		return WebhookDeliveryPage{}, errors.New(
			"seatlayer: ListDeliveries accepts at most one params value")
	}
	p := WebhookDeliveryListParams{}
	if len(options) == 1 {
		p = options[0]
	}
	query := url.Values{}
	if p.Limit != 0 {
		query.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Status != "" {
		if p.Status != WebhookDeliveryOK && p.Status != WebhookDeliveryFailed {
			return WebhookDeliveryPage{}, errors.New(
				"seatlayer: webhook delivery status must be ok or failed")
		}
		query.Set("status", string(p.Status))
	}
	if p.Before != 0 {
		query.Set("before", strconv.FormatInt(p.Before, 10))
	}
	response, err := s.client.get(ctx, "/v1/webhooks/"+escape(webhookID)+"/deliveries", query)
	if err != nil {
		return WebhookDeliveryPage{}, err
	}
	return decodeResponse[WebhookDeliveryPage](response)
}

// ReplayDelivery sends one stored delivery again, to its own webhook only. It
// is single-attempt.
func (s *WebhooksService) ReplayDelivery(
	ctx context.Context, webhookID, deliveryID string,
) (map[string]any, error) {
	return s.client.post(ctx, "/v1/webhooks/"+escape(webhookID)+"/deliveries/"+escape(deliveryID)+"/retry",
		nil, "")
}

func webhookEventsOrNil(events []WebhookEventName) any {
	if len(events) == 0 {
		return nil
	}
	return events
}

func requireWebhookEvents(events []WebhookEventName) error {
	if len(events) == 0 {
		return errors.New("seatlayer: events must name at least one webhook event")
	}
	return nil
}
