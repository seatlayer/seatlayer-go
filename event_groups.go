package seatlayer

import (
	"context"
	"net/url"
)

// The operations below live on EventsService because they are
// /v1/events/{eventKey}/… routes, like the rest of that service.

// EventGroupBookingsUpdateParams changes an event's group booking settings.
// Zero values are left out and stay as they are.
type EventGroupBookingsUpdateParams struct {
	// Whether groups can book. Nil leaves it out.
	Enabled *bool
	// Smallest group: 2 to 100.
	MinSeats int
	// Largest group: 2 to 100.
	MaxSeats int
	// Percent to pay when booking, 1 to 99, or FieldNull when a group pays for
	// every seat at once.
	FirstPaymentPercent NullableField[int]
	// How many days before the event the last day to pay is: 1 to 365.
	PayByDays int
	// Most seats all groups together keep unpaid: 0 to 5,000. Nil leaves it
	// out.
	MaxUnpaidSeats *int
}

// EventCheckInListParams pages the tickets let in at the door.
type EventCheckInListParams struct {
	// The "nextCursor" of the page before.
	Cursor string
	// Page size. Defaults to 25 and is capped at 100.
	Limit int
}

// RetrieveGroupBookings reads the event's group booking settings.
func (s *EventsService) RetrieveGroupBookings(
	ctx context.Context, eventKey string,
) (map[string]any, error) {
	return s.client.get(ctx, "/v1/events/"+escape(eventKey)+"/group-bookings", nil)
}

// UpdateGroupBookings changes the event's group booking settings. A setting
// left out stays as it is. It is single-attempt.
func (s *EventsService) UpdateGroupBookings(
	ctx context.Context, eventKey string, p EventGroupBookingsUpdateParams,
) (map[string]any, error) {
	body := nullableFields(params(
		"enabled", pointerOrNil(p.Enabled),
		"minSeats", intOrNil(p.MinSeats),
		"maxSeats", intOrNil(p.MaxSeats),
		"payByDays", intOrNil(p.PayByDays),
		"maxUnpaidSeats", pointerOrNil(p.MaxUnpaidSeats),
	),
		fieldRequestValue("firstPaymentPercent", p.FirstPaymentPercent),
	)
	return s.client.put(ctx, "/v1/events/"+escape(eventKey)+"/group-bookings", body)
}

// ListGroups lists the event's groups with what is paid and still to pay.
func (s *EventsService) ListGroups(ctx context.Context, eventKey string) (map[string]any, error) {
	return s.client.get(ctx, "/v1/events/"+escape(eventKey)+"/group-bookings/groups", nil)
}

// SendGroupLeaderLink emails a group's leader a new link and ends the old one.
// It is single-attempt.
func (s *EventsService) SendGroupLeaderLink(
	ctx context.Context, eventKey, groupID string,
) (map[string]any, error) {
	return s.client.post(ctx, "/v1/events/"+escape(eventKey)+"/group-bookings/groups/"+escape(groupID)+"/new-link",
		nil, "")
}

// ListCheckIns lists the tickets let in at the door, newest first. Pass nil for
// the first page.
func (s *EventsService) ListCheckIns(
	ctx context.Context, eventKey string, p *EventCheckInListParams,
) (map[string]any, error) {
	query := url.Values{}
	if p != nil {
		setIfNotEmpty(query, "cursor", p.Cursor)
		setIntIfPositive(query, "limit", p.Limit)
	}
	return s.client.get(ctx, "/v1/events/"+escape(eventKey)+"/check-ins", query)
}
