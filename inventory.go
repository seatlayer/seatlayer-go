package seatlayer

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// InventoryService covers holds, booking, blocking and availability.
//
// Two complete flows, both first-class:
//
//	browser holds → RetrieveHold for authoritative pricing → charge → Book(holdId)
//	backend books labels directly — box office, phone sales, comps
//
// Never price from what the browser tells you. RetrieveHold is the
// authoritative answer, which is why it is a separate call.
type InventoryService struct{ client *Client }

// TrustedInventoryAccess carries private-allocation authority for trusted
// server inventory mutations.
type TrustedInventoryAccess struct {
	ChannelIDs []string
	// IgnoreChannelRestrictions is a privileged backend override.
	IgnoreChannelRestrictions bool
	// Reason is written to the audit trail for channel use or an override.
	Reason string
}

func (s *InventoryService) path(eventKey, suffix string) string {
	return "/v1/events/" + escape(eventKey) + suffix
}

// HoldParams reserves specific objects by label.
type HoldParams struct {
	Labels []string
	// Selections is the alternative to Labels when you need a tier or a
	// quantity, e.g. a shared table or a GA area.
	Selections []map[string]any
	// TTLMs overrides the event's checkout window for this hold.
	TTLMs          int64
	ReplaceHoldID  string
	IdempotencyKey string
	// ChannelIDs grants access to private allocation inventory.
	ChannelIDs []string
	// IgnoreChannelRestrictions is a privileged backend override.
	IgnoreChannelRestrictions bool
	// Reason is written to the audit trail for channel use or an override.
	Reason string
}

// Hold reserves the named objects.
//
// Safe when an answer gets lost: the SDK sends the same hold again and gets the
// one it already made. A call with ReplaceHoldID is sent once.
func (s *InventoryService) Hold(ctx context.Context, eventKey string, p HoldParams) (map[string]any, error) {
	body := params(
		"labels", sliceOrNil(p.Labels),
		"selections", mapSliceOrNil(p.Selections),
		"ttlMs", int64OrNil(p.TTLMs),
		"replaceHoldId", stringOrNil(p.ReplaceHoldID),
		"channelIds", sliceOrNil(p.ChannelIDs),
		"ignoreChannelRestrictions", boolOrNil(p.IgnoreChannelRestrictions),
		"reason", stringOrNil(p.Reason),
	)
	if p.ReplaceHoldID != "" {
		return s.client.post(ctx, s.path(eventKey, "/hold"), body, p.IdempotencyKey)
	}
	return s.sendHold(ctx, s.path(eventKey, "/hold"), body, p.IdempotencyKey)
}

// sendHold sends a hold with a key of its own in the body, made for this call:
// the API answers a second try with the hold the first one made. The caller's
// key stays the header it always was, which the API reads for standing places
// only.
func (s *InventoryService) sendHold(
	ctx context.Context, path string, body map[string]any, idempotencyKey string,
) (map[string]any, error) {
	body["idempotencyKey"] = newIdempotencyKey()
	held, _, err := s.client.postSafeToRepeat(ctx, path, body, idempotencyKey)
	return held, err
}

// sendBooking sends a booking, which is made once per booking reference however
// often it arrives. When a try before this answer already made it, "booked"
// still names its objects.
func (s *InventoryService) sendBooking(
	ctx context.Context, path string, body map[string]any, idempotencyKey string,
) (map[string]any, error) {
	booking, repeated, err := s.client.postSafeToRepeat(ctx, path, body, idempotencyKey)
	if err != nil || !repeated {
		return booking, err
	}
	if already, ok := booking["alreadyBooked"].([]any); ok {
		booked, _ := booking["booked"].([]any)
		booking["booked"] = append(booked, already...)
	}
	return booking, nil
}

// BestAvailableParams asks us to choose the objects.
type BestAvailableParams struct {
	// Qty is clamped to the server maximum rather than rejected.
	Qty         int
	CategoryKey string
	ZoneID      string
	// TTLMs overrides the event's checkout window. Ignored by BookBestAvailable.
	TTLMs int64
	// BookingRef is required by BookBestAvailable and ignored by HoldBestAvailable.
	BookingRef     string
	IdempotencyKey string
	ChannelIDs     []string
	// IgnoreChannelRestrictions is a privileged backend override.
	IgnoreChannelRestrictions bool
	// Reason is written to the audit trail for channel use or an override.
	Reason string
	// NearLabels picks objects close to these ones: 1 to 10 labels.
	NearLabels []string
	// PreferAisle starts from the aisle.
	PreferAisle bool
	// Accessibility picks only objects with at least one of these needs, such as
	// "wheelchair".
	Accessibility []string
}

// HoldBestAvailable picks the best free objects and holds them.
//
// The picker is the one the buyer widget uses, so a phone order and a web order
// get the same answer for the same inventory. Safe when an answer gets lost,
// like Hold.
func (s *InventoryService) HoldBestAvailable(
	ctx context.Context, eventKey string, p BestAvailableParams,
) (map[string]any, error) {
	body := params(
		"qty", p.Qty,
		"categoryKey", stringOrNil(p.CategoryKey),
		"zoneId", stringOrNil(p.ZoneID),
		"ttlMs", int64OrNil(p.TTLMs),
		"channelIds", sliceOrNil(p.ChannelIDs),
		"ignoreChannelRestrictions", boolOrNil(p.IgnoreChannelRestrictions),
		"reason", stringOrNil(p.Reason),
		"nearLabels", sliceOrNil(p.NearLabels),
		"preferAisle", boolOrNil(p.PreferAisle),
		"accessibility", sliceOrNil(p.Accessibility),
	)
	return s.sendHold(ctx, s.path(eventKey, "/best-available"), body, p.IdempotencyKey)
}

// BookBestAvailable picks and books in one call — the box-office shape.
//
// Prefer this over hold-then-book when payment is already taken: a failure
// between two calls would strand inventory until the TTL expired.
func (s *InventoryService) BookBestAvailable(
	ctx context.Context, eventKey string, p BestAvailableParams,
) (map[string]any, error) {
	bookingRef, err := normalizeBookingRef(p.BookingRef)
	if err != nil {
		// Required so the sale can be reconciled against your own order — caught
		// here rather than as a 400 after a round-trip.
		return nil, errors.New("seatlayer: BookingRef is required for BookBestAvailable")
	}
	body := params(
		"qty", p.Qty,
		"bookingRef", bookingRef,
		"categoryKey", stringOrNil(p.CategoryKey),
		"zoneId", stringOrNil(p.ZoneID),
		"channelIds", sliceOrNil(p.ChannelIDs),
		"ignoreChannelRestrictions", boolOrNil(p.IgnoreChannelRestrictions),
		"reason", stringOrNil(p.Reason),
		"nearLabels", sliceOrNil(p.NearLabels),
		"preferAisle", boolOrNil(p.PreferAisle),
		"accessibility", sliceOrNil(p.Accessibility),
	)
	return s.client.post(ctx, s.path(eventKey, "/best-available-book"), body, p.IdempotencyKey)
}

// ExtendHold pushes an active hold's expiry out by a fresh window.
//
// Use this rather than release-and-re-hold when an order takes longer than the
// checkout window — invoiced sales, a phone order on hold. Releasing first hands
// the seats to whoever is racing for them in between. A hold that is gone,
// expired, or at its renewal cap answers 409 cannot_extend.
func (s *InventoryService) ExtendHold(
	ctx context.Context, eventKey, holdID string, ttlMs int64, access ...TrustedInventoryAccess,
) (map[string]any, error) {
	if len(access) > 1 {
		return nil, errors.New("seatlayer: ExtendHold accepts at most one trusted access value")
	}
	authority := TrustedInventoryAccess{}
	if len(access) == 1 {
		authority = access[0]
	}
	return s.client.post(ctx, s.path(eventKey, "/extend"),
		params(
			"holdId", holdID,
			"ttlMs", int64OrNil(ttlMs),
			"channelIds", sliceOrNil(authority.ChannelIDs),
			"ignoreChannelRestrictions", boolOrNil(authority.IgnoreChannelRestrictions),
			"reason", stringOrNil(authority.Reason),
		), "")
}

// RetrieveHold returns authoritative items and prices. Charge from this, not
// from what the browser sent you.
func (s *InventoryService) RetrieveHold(
	ctx context.Context, eventKey, holdID string,
) (HoldInspection, error) {
	response, err := s.client.get(ctx, s.path(eventKey, "/holds/"+escape(holdID)), nil)
	if err != nil {
		return HoldInspection{}, err
	}
	return decodeResponse[HoldInspection](response)
}

// Release frees held objects before the TTL expires.
//
// Sent again when an answer gets lost: "released" is then empty if the first try
// had already freed them.
func (s *InventoryService) Release(
	ctx context.Context, eventKey string, labels []string, holdID string,
) (map[string]any, error) {
	released, _, err := s.client.postSafeToRepeat(ctx, s.path(eventKey, "/release"),
		params("labels", labels, "holdId", holdID), "")
	return released, err
}

// BookParams books either a held selection or labels outright.
type BookParams struct {
	// HoldID books a previously held selection…
	HoldID string
	// …or Labels books outright, with no prior hold.
	Labels         []string
	BookingRef     string
	IdempotencyKey string
	ChannelIDs     []string
	// IgnoreChannelRestrictions is a privileged backend override.
	IgnoreChannelRestrictions bool
	// Reason is written to the audit trail for channel use or an override.
	Reason string
	// BlockRef books seats set aside with BlockBestAvailable. Send it with Labels
	// and without HoldID.
	BlockRef string
}

// Book confirms a sale. A booking whose answer gets lost is sent again: one
// booking reference books each seat once.
func (s *InventoryService) Book(ctx context.Context, eventKey string, p BookParams) (map[string]any, error) {
	bookingRef, err := normalizeBookingRef(p.BookingRef)
	if err != nil {
		return nil, err
	}
	body := params(
		"holdId", stringOrNil(p.HoldID),
		"labels", sliceOrNil(p.Labels),
		"bookingRef", bookingRef,
		"channelIds", sliceOrNil(p.ChannelIDs),
		"ignoreChannelRestrictions", boolOrNil(p.IgnoreChannelRestrictions),
		"reason", stringOrNil(p.Reason),
		"blockRef", stringOrNil(p.BlockRef),
	)
	return s.sendBooking(ctx, s.path(eventKey, "/book"), body, p.IdempotencyKey)
}

// BoxOfficeBook books named objects as a box-office sale.
func (s *InventoryService) BoxOfficeBook(
	ctx context.Context, eventKey string, labels []string, bookingRef string,
) (map[string]any, error) {
	ref, err := normalizeBookingRef(bookingRef)
	if err != nil {
		return nil, err
	}
	return s.sendBooking(ctx, s.path(eventKey, "/box-book"),
		params("labels", labels, "bookingRef", ref), "")
}

// Unbook reverses a booking. Requires a key with cancel authority.
func (s *InventoryService) Unbook(
	ctx context.Context, eventKey string, labels []string, bookingRef string,
) (map[string]any, error) {
	ref, err := normalizeBookingRef(bookingRef)
	if err != nil {
		return nil, err
	}
	return s.client.post(ctx, s.path(eventKey, "/unbook"),
		params("labels", labels, "bookingRef", ref), "")
}

// Block holds inventory back from sale (house seats, production holds).
func (s *InventoryService) Block(
	ctx context.Context, eventKey string, labels []string, releaseAt ...int64,
) (map[string]any, error) {
	return s.BlockWithReason(ctx, eventKey, labels, "", releaseAt...)
}

// BlockWithReason is Block with a reason, kept in the event's log, up to 280
// characters.
func (s *InventoryService) BlockWithReason(
	ctx context.Context, eventKey string, labels []string, reason string, releaseAt ...int64,
) (map[string]any, error) {
	if len(releaseAt) > 1 {
		return nil, errors.New("seatlayer: Block accepts at most one releaseAt value")
	}
	var release any
	if len(releaseAt) == 1 {
		release = releaseAt[0]
	}
	return s.client.post(ctx, s.path(eventKey, "/block"),
		params("labels", labels, "releaseAt", release, "reason", stringOrNil(reason)), "")
}

// Unblock returns blocked objects to sale.
func (s *InventoryService) Unblock(ctx context.Context, eventKey string, labels []string) (map[string]any, error) {
	return s.client.post(ctx, s.path(eventKey, "/unblock"), params("labels", labels), "")
}

// UnblockAll returns every blocked object in an event to sale.
func (s *InventoryService) UnblockAll(ctx context.Context, eventKey string) (map[string]any, error) {
	return s.client.post(ctx, s.path(eventKey, "/unblock-all"), nil, "")
}

// BlockBestAvailableParams picks the best free objects to block. Zero values
// are left out, except Qty, ReleaseAt and BlockRef.
type BlockBestAvailableParams struct {
	// How many objects to block.
	Qty int
	// When the block ends, in epoch milliseconds.
	ReleaseAt int64
	// Your own reference, up to 160 characters. Send it with the labels to book
	// these seats later.
	BlockRef string
	// Only this category.
	CategoryKey string
	// Only this zone.
	ZoneID string
	// Objects to sit near: 1 to 10 labels.
	NearLabels []string
	// Whether to prefer seats on an aisle.
	PreferAisle bool
	// Only objects with at least one of these accessibility needs, such as
	// "wheelchair".
	Accessibility []string
	// Sales channels to pick from.
	ChannelIDs []string
	// Whether to pick from every channel.
	IgnoreChannelRestrictions bool
	// Reason kept in the event log.
	Reason string
}

// BlockBestAvailable picks the best free objects and blocks them until a set
// time. Send the same BlockRef with the labels to book these seats later. It is
// single-attempt.
func (s *InventoryService) BlockBestAvailable(
	ctx context.Context, eventKey string, p BlockBestAvailableParams,
) (map[string]any, error) {
	body := params(
		"qty", p.Qty,
		"releaseAt", p.ReleaseAt,
		"blockRef", p.BlockRef,
		"categoryKey", stringOrNil(p.CategoryKey),
		"zoneId", stringOrNil(p.ZoneID),
		"nearLabels", sliceOrNil(p.NearLabels),
		"preferAisle", boolOrNil(p.PreferAisle),
		"accessibility", sliceOrNil(p.Accessibility),
		"channelIds", sliceOrNil(p.ChannelIDs),
		"ignoreChannelRestrictions", boolOrNil(p.IgnoreChannelRestrictions),
		"reason", stringOrNil(p.Reason),
	)
	return s.client.post(ctx, s.path(eventKey, "/best-available-block"), body, "")
}

// RetrieveAvailability reads per-object availability rules.
func (s *InventoryService) RetrieveAvailability(ctx context.Context, eventKey string) (map[string]any, error) {
	return s.client.get(ctx, s.path(eventKey, "/availability"), nil)
}

// UpdateAvailability replaces per-object availability rules.
func (s *InventoryService) UpdateAvailability(
	ctx context.Context, eventKey string, fields map[string]any,
) (map[string]any, error) {
	return s.client.post(ctx, s.path(eventKey, "/availability"), fields, "")
}

// BookingListParams filters and pages booking lifecycle records.
type BookingListParams struct {
	Query  string
	State  string
	Limit  int
	Cursor string
	// Channel is a sales channel's id, or "public" for seats sold with no channel.
	Channel string
	// From and To bound the booking time, in epoch milliseconds.
	From int64
	To   int64
}

// ListBookings returns one page of booking lifecycle records, newest first.
func (s *InventoryService) ListBookings(
	ctx context.Context, eventKey string, p BookingListParams,
) (map[string]any, error) {
	query := url.Values{}
	if p.Query != "" {
		query.Set("q", p.Query)
	}
	if p.State != "" {
		query.Set("state", p.State)
	}
	if p.Limit != 0 {
		query.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Cursor != "" {
		query.Set("cursor", p.Cursor)
	}
	setIfNotEmpty(query, "channel", p.Channel)
	setInt64IfNotZero(query, "from", p.From)
	setInt64IfNotZero(query, "to", p.To)
	return s.client.get(ctx, s.path(eventKey, "/bookings"), query)
}

// RetrieveBooking returns a booking lifecycle by its stable reference.
func (s *InventoryService) RetrieveBooking(
	ctx context.Context, eventKey, bookingRef string,
) (map[string]any, error) {
	ref, err := normalizeBookingRef(bookingRef)
	if err != nil {
		return nil, err
	}
	return s.client.get(ctx, s.path(eventKey, "/bookings/"+escape(ref)), nil)
}

// PutUpForResaleParams puts booked objects up for resale.
type PutUpForResaleParams struct {
	// Object labels: 1 to 500.
	Objects []string
	// Your own listing id; the API makes one when it is left out.
	ListingID string
}

// PutUpForResale puts booked objects up for resale. It is single-attempt.
func (s *InventoryService) PutUpForResale(
	ctx context.Context, eventKey string, p PutUpForResaleParams,
) (map[string]any, error) {
	return s.client.put(ctx, s.path(eventKey, "/actions/put-up-for-resale"),
		params("objects", p.Objects, "listingId", stringOrNil(p.ListingID)))
}

// RemoveFromResale takes objects off the resale market. It is single-attempt.
func (s *InventoryService) RemoveFromResale(
	ctx context.Context, eventKey string, objects []string,
) (map[string]any, error) {
	return s.client.put(ctx, s.path(eventKey, "/actions/remove-from-resale"),
		params("objects", objects))
}

// ListResaleListings lists the objects on the resale market now.
func (s *InventoryService) ListResaleListings(
	ctx context.Context, eventKey string,
) (map[string]any, error) {
	return s.client.get(ctx, s.path(eventKey, "/resale-listings"), nil)
}

// RetrieveResaleSummary counts the resale market, and the seats resold since a
// time. A since of 0 counts the last 24 hours.
func (s *InventoryService) RetrieveResaleSummary(
	ctx context.Context, eventKey string, since int64,
) (map[string]any, error) {
	query := url.Values{}
	setInt64IfNotZero(query, "since", since)
	return s.client.get(ctx, s.path(eventKey, "/resale-summary"), query)
}

// BookingChangeListParams pages booking and cancellation activity.
type BookingChangeListParams struct {
	// The "checkpoint" or "nextAfter" of an earlier answer.
	After int64
	// Page size, capped at 200.
	Limit int
}

// ListBookingChanges lists booking and cancellation activity after a
// checkpoint, oldest first. Keep the "checkpoint" of one answer and send it as
// After the next time to read only what is new. Pass nil for the first page.
func (s *InventoryService) ListBookingChanges(
	ctx context.Context, eventKey string, p *BookingChangeListParams,
) (map[string]any, error) {
	query := url.Values{}
	if p != nil {
		setInt64IfNotZero(query, "after", p.After)
		setIntIfPositive(query, "limit", p.Limit)
	}
	return s.client.get(ctx, s.path(eventKey, "/booking-changes"), query)
}

func normalizeBookingRef(value string) (string, error) {
	ref := strings.TrimSpace(value)
	if ref == "" {
		return "", errors.New("seatlayer: BookingRef is required and must be a non-empty stable reference")
	}
	return ref, nil
}

func mapSliceOrNil(value []map[string]any) any {
	if len(value) == 0 {
		return nil
	}
	return value
}
