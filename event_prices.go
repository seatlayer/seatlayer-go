package seatlayer

import (
	"context"
)

// The operations below live on EventsService because they are
// /v1/events/{eventKey}/… routes, like the rest of that service.

// EventPricingUpdateParams replaces an event's ticket-type prices.
type EventPricingUpdateParams struct {
	// Revision from the latest pricing read.
	ExpectedRevision int
	// Every category of the event, with its price or its ticket types' prices.
	Categories []EventCategoryPrice
}

// SeatPricesUpdateParams sets and clears the prices of single seats.
type SeatPricesUpdateParams struct {
	// Revision from the latest price read.
	ExpectedRevision int
	// Seats that get a price of their own.
	Set []SeatPriceSet
	// Seat labels that go back to their ticket type's price.
	Clear []string
}

// EventTierPrice is one ticket type's price in a category.
type EventTierPrice struct {
	// Ticket type id.
	ID string
	// Price in major currency units.
	Price float64
}

func (p EventTierPrice) requestValue() map[string]any {
	return params("id", p.ID, "price", p.Price)
}

// EventCategoryPrice is one category's price, or its ticket types' prices.
type EventCategoryPrice struct {
	// Category key.
	Key string
	// Price in major currency units, for a category without ticket types.
	Price NullableField[float64]
	// Prices of the category's ticket types.
	Tiers []EventTierPrice
}

func (p EventCategoryPrice) requestValue() map[string]any {
	return nullableFields(params("key", p.Key, "tiers", requestValuesOrNil(p.Tiers)),
		fieldRequestValue("price", p.Price),
	)
}

// SeatPriceSet gives seats the same price.
type SeatPriceSet struct {
	// Seat labels: 1 to 10,000.
	Labels []string
	// Price in major currency units. Nil leaves it out.
	Price *float64
	// One price for each ticket type id, for a category with ticket types.
	Tiers map[string]float64
}

func (p SeatPriceSet) requestValue() map[string]any {
	return params("labels", p.Labels, "price", pointerOrNil(p.Price), "tiers", valuesOrNil(p.Tiers))
}

// EventGroupDiscountTicketType is a ticket type a group discount applies to.
type EventGroupDiscountTicketType struct {
	// Category key.
	CategoryKey string
	// Ticket type id; left out or FieldNull, the whole category.
	TierID NullableField[string]
}

func (p EventGroupDiscountTicketType) requestValue() map[string]any {
	return nullableFields(params("categoryKey", p.CategoryKey),
		fieldRequestValue("tierId", p.TierID),
	)
}

// EventGroupDiscountInput is one group discount in a replacement list.
type EventGroupDiscountInput struct {
	// Id of a discount to keep; leave it out for a new one.
	ID string
	// Tickets an order needs: 2 to 100.
	MinTickets int
	// Percent or "amount".
	Kind string
	// Percent off, from 1 to 99, for a Percent discount.
	Percent NullableField[int]
	// Amount off in minor currency units, for an "amount" discount.
	AmountMinor NullableField[int64]
	// Ticket types it applies to; nil, all of them.
	TicketTypes []EventGroupDiscountTicketType
	// Start in epoch milliseconds.
	StartsAt NullableField[int64]
	// End in epoch milliseconds.
	EndsAt NullableField[int64]
}

func (p EventGroupDiscountInput) requestValue() map[string]any {
	return nullableFields(params(
		"id", stringOrNil(p.ID),
		"minTickets", p.MinTickets,
		"kind", p.Kind,
		"ticketTypes", requestValuesOrNil(p.TicketTypes),
	),
		fieldRequestValue("percent", p.Percent),
		fieldRequestValue("amountMinor", p.AmountMinor),
		fieldRequestValue("startsAt", p.StartsAt),
		fieldRequestValue("endsAt", p.EndsAt),
	)
}

// RetrievePricing reads the event's ticket-type prices and their revision.
func (s *EventsService) RetrievePricing(ctx context.Context, eventKey string) (map[string]any, error) {
	return s.client.get(ctx, "/v1/events/"+escape(eventKey)+"/pricing", nil)
}

// UpdatePricing replaces the event's ticket-type prices. Send every category
// once. The expected revision stops two writers overwriting each other. It is
// single-attempt.
func (s *EventsService) UpdatePricing(
	ctx context.Context, eventKey string, p EventPricingUpdateParams,
) (map[string]any, error) {
	body := params(
		"expectedRevision", p.ExpectedRevision,
		"categories", requestValues(p.Categories),
	)
	return s.client.put(ctx, "/v1/events/"+escape(eventKey)+"/pricing", body)
}

// ListSeatPrices lists the seats that have their own price.
func (s *EventsService) ListSeatPrices(ctx context.Context, eventKey string) (map[string]any, error) {
	return s.client.get(ctx, "/v1/events/"+escape(eventKey)+"/seat-prices", nil)
}

// UpdateSeatPrices sets or clears the price of single seats. Send only the
// seats that change. Clears apply before sets. It is single-attempt.
func (s *EventsService) UpdateSeatPrices(
	ctx context.Context, eventKey string, p SeatPricesUpdateParams,
) (map[string]any, error) {
	body := params(
		"expectedRevision", p.ExpectedRevision,
		"set", requestValuesOrNil(p.Set),
		"clear", sliceOrNil(p.Clear),
	)
	return s.client.patch(ctx, "/v1/events/"+escape(eventKey)+"/seat-prices", body)
}

// DeleteSeatPrices clears every seat's own price. It is single-attempt.
func (s *EventsService) DeleteSeatPrices(
	ctx context.Context, eventKey string, expectedRevision int,
) (map[string]any, error) {
	return s.client.deleteBody(ctx, "/v1/events/"+escape(eventKey)+"/seat-prices",
		params("expectedRevision", expectedRevision))
}

// ListGroupDiscounts lists the event's group discounts.
func (s *EventsService) ListGroupDiscounts(
	ctx context.Context, eventKey string,
) (map[string]any, error) {
	return s.client.get(ctx, "/v1/events/"+escape(eventKey)+"/group-discounts", nil)
}

// ReplaceGroupDiscounts replaces the event's group discounts. A discount left
// out is gone; orders that used it stay as they are. It is single-attempt.
func (s *EventsService) ReplaceGroupDiscounts(
	ctx context.Context, eventKey string, groupDiscounts []EventGroupDiscountInput,
) (map[string]any, error) {
	return s.client.put(ctx, "/v1/events/"+escape(eventKey)+"/group-discounts",
		params("groupDiscounts", requestValues(groupDiscounts)))
}
