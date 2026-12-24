package seatlayer

import (
	"context"
	"net/url"
)

// GuestsService manages guest lists: the people invited to an event, their links,
// parties, groups and seats, and the tools they come from. Turn an event into a
// guest-list event with WhoCanBook on Events.Create. Guest lists need an event on
// SeatLayer checkout or a free one.
type GuestsService struct{ client *Client }

// EventGuestsAddParams adds or updates guests.
type EventGuestsAddParams struct {
	// The guests: 1 to 1,000.
	Guests []EventGuestInput
	// "email" or "none": whether SeatLayer emails the guests this call adds
	// their link. Left out, the event's own setting decides.
	Send string
	// IdempotencyKey is reused on every retry. Empty generates one.
	IdempotencyKey string
}

// EventGuestListParams filters and pages an event's guests.
type EventGuestListParams struct {
	// "invited", "opened", "chosen", "cancelled", or "not_chosen" for invited
	// or opened.
	Status string
	// Only guests of this group, any case.
	Group string
	// Only guests from this source: an id, or a kind such as "api" or "file".
	Source string
	// Only the members of this party.
	Party string
	// Part of a name, an email or a reference, or a whole seat.
	Q string
	// Only guests whose seat changed at least once.
	Changed bool
	// Only guests whose seat your team gave.
	GivenByTeam bool
	// Only guests in a party of two or more.
	InParty bool
	// "pending": only guests whose seat has not reached their source yet.
	BackInSource string
	// Only the guests of this partner; "any" for guests of any partner, "none"
	// for your own.
	Partner string
	// On a date of an event series: "all", "some" or "none" of the dates the
	// guest comes are chosen.
	DatesChosen string
	// On a date of an event series: only guests who come this date, an event
	// key or a "YYYY-MM-DD" day.
	Date string
	// Page size. Defaults to 50 and is capped at 200.
	Limit int
	// The "nextCursor" of the page before.
	Cursor string
}

// EventGuestUpdateParams changes a guest. Zero values are left out; use
// FieldNull to clear a value.
type EventGuestUpdateParams struct {
	// New name.
	Name string
	// New email address.
	Email string
	// New phone number, or FieldNull to clear it.
	Phone NullableField[string]
	// New group, or FieldNull for none.
	Group NullableField[string]
	// Seats the guest may choose, or FieldNull for the group's number.
	SeatsAllowed NullableField[int]
	// New language, or FieldNull for the event's.
	Language NullableField[string]
	// Your own text values. Only the ones sent change; nil removes one.
	Extra map[string]*string
	// Partner id or name, or FieldNull to take the guest back.
	Partner NullableField[string]
	// On an event series, the dates the guest comes; FieldNull for every date.
	Dates NullableField[[]string]
}

// EventGuestsImportParams imports the rows of a guest file.
type EventGuestsImportParams struct {
	// Rows read from the file, with its columns matched to guest fields: up to
	// 20,000.
	Rows []EventGuestInput
	// Whether to remove guests an earlier file added that these rows leave out.
	RemoveMissing bool
	// "email" or "none": whether SeatLayer emails the guests this call adds
	// their link. Left out, the event's own setting decides.
	Send string
	// Whether to only answer what the rows would do.
	DryRun bool
	// The file's name, without a path.
	FileName string
	// IdempotencyKey is reused on every retry. Empty generates one.
	IdempotencyKey string
}

// EventGuestPartyCreateParams makes a party of guests who choose together.
type EventGuestPartyCreateParams struct {
	// The guests, 2 to 20, who have not chosen yet.
	GuestIDs []string
	// The guest who chooses for everyone.
	ChooserID string
}

// EventGuestTargetParams names guests by id or by filter: one of the two.
type EventGuestTargetParams struct {
	// These guests: 1 to 1,000.
	GuestIDs []string
	// Every guest these filters find.
	Filter *EventGuestFilter
	// IdempotencyKey is reused on every retry. Empty generates one.
	IdempotencyKey string
}

// EventGuestsBestSeatsParams names the guests who get seats, by id or by
// filter: one of the two.
type EventGuestsBestSeatsParams struct {
	// These guests: 1 to 1,000.
	GuestIDs []string
	// Every guest these filters find.
	Filter *EventGuestFilter
	// The "next" of the call before.
	Cursor string
}

// EventGuestsPartnerParams gives guests to a partner, or takes them back.
type EventGuestsPartnerParams struct {
	// The guests to give: 1 to 1,000.
	GuestIDs []string
	// Partner id or name, or nil to take the guests back.
	Partner *string
	// Whether to only answer what would happen.
	DryRun bool
	// IdempotencyKey is reused on every retry. Empty generates one.
	IdempotencyKey string
}

// EventGuestSourceCreateParams makes a hook address another tool sends guests
// to.
type EventGuestSourceCreateParams struct {
	// "hook".
	Kind string
	// How the tool proves a call is its own: "signature" (the default), "token"
	// or "secret".
	Check string
}

// EventGuestSourceUpdateParams changes a guest source. Zero values are left
// out.
type EventGuestSourceUpdateParams struct {
	// "active" or "paused".
	State string
	// "signature", "token" or "secret".
	Check string
	// Where each guest field is in the tool's message.
	Mapping *EventGuestSourceMapping
}

// GuestEventListParams filters recent guest changes.
type GuestEventListParams struct {
	// Only changes of this kind, such as "guest.seat_chosen".
	Event string
	// Only changes on this event.
	EventKey string
	// How many. Defaults to 25 and is capped at 100.
	Limit int
}

// EventGuestInput is a guest to add or update. A field left out keeps what the
// guest has.
type EventGuestInput struct {
	// The guest's name.
	Name string
	// The guest's email address. The same email is the same guest.
	Email string
	// Phone number, or FieldNull.
	Phone NullableField[string]
	// The group the guest belongs to, or FieldNull.
	Group NullableField[string]
	// Seats the guest may choose, 1 to 20; FieldNull for the group's number.
	SeatsAllowed NullableField[int]
	// Locale tag such as "ko" or "pt-BR", or FieldNull.
	Language NullableField[string]
	// Your own id for the person. The same reference is the same guest.
	Reference NullableField[string]
	// Any text. Guests with the same text choose together, 2 to 20 people.
	Party NullableField[string]
	// Whether this guest chooses for the party.
	PartyChooser bool
	// Seat labels your team chose for the guest.
	Seats []string
	// Up to 10 text values of your own.
	Extra map[string]string
	// Partner id or name to give the guest to.
	Partner NullableField[string]
	// On an event series, the dates the guest comes: event keys or "YYYY-MM-DD"
	// days. FieldNull for every date.
	Dates NullableField[[]string]
}

func (p EventGuestInput) requestValue() map[string]any {
	return nullableFields(params(
		"name", p.Name,
		"email", p.Email,
		"partyChooser", boolOrNil(p.PartyChooser),
		"seats", sliceOrNil(p.Seats),
		"extra", valuesOrNil(p.Extra),
	),
		fieldRequestValue("phone", p.Phone),
		fieldRequestValue("group", p.Group),
		fieldRequestValue("seatsAllowed", p.SeatsAllowed),
		fieldRequestValue("language", p.Language),
		fieldRequestValue("reference", p.Reference),
		fieldRequestValue("party", p.Party),
		fieldRequestValue("partner", p.Partner),
		fieldRequestValue("dates", p.Dates),
	)
}

// EventGuestGroupRule says where one guest group may sit, and how many seats
// each guest chooses.
type EventGuestGroupRule struct {
	// The group's name, or nil for guests with no group.
	Group *string
	// Category keys the group may sit in; empty for any open seat, nil for not
	// decided yet.
	SeatTypes []string
	// Seats each guest of the group chooses, 1 to 20.
	SeatsEach int
	// When the group's seat choice opens, in epoch milliseconds; FieldNull for
	// the list's own time.
	OpensAt NullableField[int64]
}

func (p EventGuestGroupRule) requestValue() map[string]any {
	return nullableFields(params("group", p.Group, "seatTypes", p.SeatTypes, "seatsEach", p.SeatsEach),
		fieldRequestValue("opensAt", p.OpensAt),
	)
}

// EventGuestFilter finds guests by the same filters as the guest list. Filters
// left out match everyone.
type EventGuestFilter struct {
	// "invited", "opened", "chosen", "cancelled", or "not_chosen" for invited
	// or opened.
	Status string
	// Only guests of this group, any case.
	Group string
	// Only guests from this source: an id, or a kind such as "api" or "file".
	Source string
	// Only the members of this party.
	Party string
	// Part of a name, an email or a reference, or a whole seat.
	Q string
	// Only guests whose seat changed at least once.
	Changed bool
	// Only guests whose seat your team gave.
	GivenByTeam bool
	// Only guests in a party of two or more.
	InParty bool
	// "pending": only guests whose seat has not reached their source yet.
	BackInSource string
	// Only the guests of this partner; "any" for guests of any partner, "none"
	// for your own.
	Partner string
}

func (p EventGuestFilter) requestValue() map[string]any {
	return params(
		"status", stringOrNil(p.Status),
		"group", stringOrNil(p.Group),
		"source", stringOrNil(p.Source),
		"party", stringOrNil(p.Party),
		"q", stringOrNil(p.Q),
		"changed", flagOrNil(p.Changed),
		"givenByTeam", flagOrNil(p.GivenByTeam),
		"inParty", flagOrNil(p.InParty),
		"backInSource", stringOrNil(p.BackInSource),
		"partner", stringOrNil(p.Partner),
	)
}

// EventGuestSourceCancel is the field and value that mean a person cancelled in
// the tool.
type EventGuestSourceCancel struct {
	// Dot path of the field.
	Path string
	// Value that means cancelled, any case.
	Value string
}

func (p EventGuestSourceCancel) requestValue() map[string]any {
	return params("path", p.Path, "value", p.Value)
}

// EventGuestSourceMapping says where each guest field is in the tool's message,
// as dot paths such as "answers.email". It needs Email, and Name or both
// FirstName and LastName.
type EventGuestSourceMapping struct {
	// Path of the email address.
	Email string
	// Path of the tool's own id for the person.
	Reference string
	// Path of the full name.
	Name string
	// Path of the first name.
	FirstName string
	// Path of the last name.
	LastName string
	// Path of the group.
	Group string
	// Path of the language.
	Language string
	// Path of the number of seats.
	SeatsAllowed string
	// Up to 10 extra fields: the name on the list, and the path.
	Extra map[string]string
	// How the tool says a person cancelled.
	Cancel *EventGuestSourceCancel
}

func (p EventGuestSourceMapping) requestValue() map[string]any {
	return params(
		"email", p.Email,
		"reference", stringOrNil(p.Reference),
		"name", stringOrNil(p.Name),
		"firstName", stringOrNil(p.FirstName),
		"lastName", stringOrNil(p.LastName),
		"group", stringOrNil(p.Group),
		"language", stringOrNil(p.Language),
		"seatsAllowed", stringOrNil(p.SeatsAllowed),
		"extra", valuesOrNil(p.Extra),
		"cancel", requestValueOrNil(p.Cancel),
	)
}

func (s *GuestsService) path(eventKey, suffix string) string {
	return "/v1/events/" + escape(eventKey) + suffix
}

// Add adds up to 1,000 guests to an event's guest list, or updates them. The
// same email or the same reference is the same guest, never a second one. Rows
// that changed nothing come back in "problems". It is retried safely with one
// Idempotency-Key.
func (s *GuestsService) Add(
	ctx context.Context, eventKey string, p EventGuestsAddParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx, s.path(eventKey, "/guests"),
		params("guests", requestValues(p.Guests), "send", stringOrNil(p.Send)), p.IdempotencyKey)
}

// List lists an event's guests, one page at a time. Pass nil for the first
// page.
func (s *GuestsService) List(
	ctx context.Context, eventKey string, p *EventGuestListParams,
) (map[string]any, error) {
	query := url.Values{}
	if p != nil {
		setIfNotEmpty(query, "status", p.Status)
		setIfNotEmpty(query, "group", p.Group)
		setIfNotEmpty(query, "source", p.Source)
		setIfNotEmpty(query, "party", p.Party)
		setIfNotEmpty(query, "q", p.Q)
		setFlag(query, "changed", p.Changed)
		setFlag(query, "givenByTeam", p.GivenByTeam)
		setFlag(query, "inParty", p.InParty)
		setIfNotEmpty(query, "backInSource", p.BackInSource)
		setIfNotEmpty(query, "partner", p.Partner)
		setIfNotEmpty(query, "datesChosen", p.DatesChosen)
		setIfNotEmpty(query, "date", p.Date)
		setIntIfPositive(query, "limit", p.Limit)
		setIfNotEmpty(query, "cursor", p.Cursor)
	}
	return s.client.get(ctx, s.path(eventKey, "/guests"), query)
}

// Retrieve reads one guest.
func (s *GuestsService) Retrieve(
	ctx context.Context, eventKey, guestID string,
) (map[string]any, error) {
	return s.client.get(ctx, s.path(eventKey, "/guests/"+escape(guestID)), nil)
}

// Update changes a guest's details. A new email address gives the guest a new
// link, and the old one stops. It is single-attempt.
func (s *GuestsService) Update(
	ctx context.Context, eventKey, guestID string, p EventGuestUpdateParams,
) (map[string]any, error) {
	body := nullableFields(params(
		"name", stringOrNil(p.Name),
		"email", stringOrNil(p.Email),
		"extra", valuesOrNil(p.Extra),
	),
		fieldRequestValue("phone", p.Phone),
		fieldRequestValue("group", p.Group),
		fieldRequestValue("seatsAllowed", p.SeatsAllowed),
		fieldRequestValue("language", p.Language),
		fieldRequestValue("partner", p.Partner),
		fieldRequestValue("dates", p.Dates),
	)
	return s.client.patch(ctx, s.path(eventKey, "/guests/"+escape(guestID)), body)
}

// Delete removes a guest: their seats are freed and their link stops. It is
// single-attempt.
func (s *GuestsService) Delete(ctx context.Context, eventKey, guestID string) error {
	_, err := s.client.delete(ctx, s.path(eventKey, "/guests/"+escape(guestID)))
	return err
}

// RotateLink gives a guest a new link; the old one stops working. It is
// single-attempt.
func (s *GuestsService) RotateLink(
	ctx context.Context, eventKey, guestID string,
) (map[string]any, error) {
	return s.client.post(ctx, s.path(eventKey, "/guests/"+escape(guestID)+"/link"), nil, "")
}

// Import imports a guest file's rows, or checks them first. With DryRun the
// answer says what the rows would do, and nothing changes. When the answer has
// "pending", send the same rows again with a new key. It is retried safely with
// one Idempotency-Key.
func (s *GuestsService) Import(
	ctx context.Context, eventKey string, p EventGuestsImportParams,
) (map[string]any, error) {
	body := params(
		"rows", requestValues(p.Rows),
		"removeMissing", boolOrNil(p.RemoveMissing),
		"send", stringOrNil(p.Send),
		"dryRun", boolOrNil(p.DryRun),
		"fileName", stringOrNil(p.FileName),
	)
	return s.client.postHeaderReplay(ctx, s.path(eventKey, "/guests/import"), body, p.IdempotencyKey)
}

// RetrieveSummary counts an event's guests by state, source and group.
func (s *GuestsService) RetrieveSummary(ctx context.Context, eventKey string) (map[string]any, error) {
	return s.client.get(ctx, s.path(eventKey, "/guests/summary"), nil)
}

// ExportCSV downloads an event's guest list as CSV.
func (s *GuestsService) ExportCSV(ctx context.Context, eventKey string) (string, error) {
	return s.client.getText(ctx, s.path(eventKey, "/guests.csv"), nil, "text/csv")
}

// RetrieveGroups reads where each guest group may sit.
func (s *GuestsService) RetrieveGroups(ctx context.Context, eventKey string) (map[string]any, error) {
	return s.client.get(ctx, s.path(eventKey, "/guest-groups"), nil)
}

// ReplaceGroups replaces where each guest group may sit. A group left out has
// no rule afterwards. It is single-attempt.
func (s *GuestsService) ReplaceGroups(
	ctx context.Context, eventKey string, groups []EventGuestGroupRule,
) (map[string]any, error) {
	return s.client.put(ctx, s.path(eventKey, "/guest-groups"),
		params("groups", requestValues(groups)))
}

// CreateParty makes a party of guests who choose together. It is
// single-attempt.
func (s *GuestsService) CreateParty(
	ctx context.Context, eventKey string, p EventGuestPartyCreateParams,
) (map[string]any, error) {
	return s.client.post(ctx, s.path(eventKey, "/parties"),
		params("guestIds", p.GuestIDs, "chooserId", p.ChooserID), "")
}

// UpdateParty lets another person in a party choose. It is single-attempt.
func (s *GuestsService) UpdateParty(
	ctx context.Context, eventKey, partyID string, chooserID string,
) (map[string]any, error) {
	return s.client.patch(ctx, s.path(eventKey, "/parties/"+escape(partyID)),
		params("chooserId", chooserID))
}

// DeleteParty ends a party; each person then chooses alone. It is
// single-attempt.
func (s *GuestsService) DeleteParty(ctx context.Context, eventKey, partyID string) error {
	_, err := s.client.delete(ctx, s.path(eventKey, "/parties/"+escape(partyID)))
	return err
}

// DeletePartyMember takes a guest out of a party. It is single-attempt.
func (s *GuestsService) DeletePartyMember(
	ctx context.Context, eventKey, partyID, guestID string,
) error {
	_, err := s.client.delete(ctx, s.path(eventKey, "/parties/"+escape(partyID)+"/members/"+escape(guestID)))
	return err
}

// SendLinks emails guests their links now. Name the guests by id or by filter.
// A send bigger than the daily email allowance goes out over the next days. It
// is retried safely with one Idempotency-Key.
func (s *GuestsService) SendLinks(
	ctx context.Context, eventKey string, p EventGuestTargetParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx, s.path(eventKey, "/guests/send"),
		params("guestIds", sliceOrNil(p.GuestIDs), "filter", requestValueOrNil(p.Filter)), p.IdempotencyKey)
}

// Remind reminds guests who have not chosen. A guest gets at most one reminder
// a week. It is retried safely with one Idempotency-Key.
func (s *GuestsService) Remind(
	ctx context.Context, eventKey string, p EventGuestTargetParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx, s.path(eventKey, "/guests/reminders"),
		params("guestIds", sliceOrNil(p.GuestIDs), "filter", requestValueOrNil(p.Filter)), p.IdempotencyKey)
}

// ReleaseSeats frees a guest's seats, so they choose again. It is
// single-attempt.
func (s *GuestsService) ReleaseSeats(
	ctx context.Context, eventKey, guestID string,
) (map[string]any, error) {
	return s.client.post(ctx, s.path(eventKey, "/guests/"+escape(guestID)+"/release"), nil, "")
}

// ReplaceSeats moves a guest to other seats in one step. It is single-attempt.
func (s *GuestsService) ReplaceSeats(
	ctx context.Context, eventKey, guestID string, seats []string,
) (map[string]any, error) {
	return s.client.post(ctx, s.path(eventKey, "/guests/"+escape(guestID)+"/move"),
		params("seats", seats), "")
}

// GiveSeats gives one guest these seats. Seats the guest already has are kept.
// It is single-attempt.
func (s *GuestsService) GiveSeats(
	ctx context.Context, eventKey, guestID string, seats []string,
) (map[string]any, error) {
	return s.client.post(ctx, s.path(eventKey, "/guests/"+escape(guestID)+"/seats"),
		params("seats", seats), "")
}

// GiveBestSeats gives the best free seats to guests who have none. One call
// works through 50 guests at most. While "next" is not null, call again with it
// as Cursor. It is single-attempt.
func (s *GuestsService) GiveBestSeats(
	ctx context.Context, eventKey string, p EventGuestsBestSeatsParams,
) (map[string]any, error) {
	body := params(
		"guestIds", sliceOrNil(p.GuestIDs),
		"filter", requestValueOrNil(p.Filter),
		"cursor", stringOrNil(p.Cursor),
	)
	return s.client.post(ctx, s.path(eventKey, "/guests/seat"), body, "")
}

// GiveToPartner gives guests to a partner, or takes them back. A guest in a
// party brings the whole party. With DryRun nothing changes. It is retried
// safely with one Idempotency-Key.
func (s *GuestsService) GiveToPartner(
	ctx context.Context, eventKey string, p EventGuestsPartnerParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx, s.path(eventKey, "/guests/partner"),
		params("guestIds", p.GuestIDs, "partner", p.Partner, "dryRun", boolOrNil(p.DryRun)), p.IdempotencyKey)
}

// ListHistory lists what happened to a guest, and who did it.
func (s *GuestsService) ListHistory(
	ctx context.Context, eventKey, guestID string,
) (map[string]any, error) {
	return s.client.get(ctx, s.path(eventKey, "/guests/"+escape(guestID)+"/history"), nil)
}

// ListSources lists where an event's guests come from.
func (s *GuestsService) ListSources(ctx context.Context, eventKey string) (map[string]any, error) {
	return s.client.get(ctx, s.path(eventKey, "/guest-sources"), nil)
}

// CreateSource makes a hook address another tool sends guests to. The secret is
// returned once. It is single-attempt.
func (s *GuestsService) CreateSource(
	ctx context.Context, eventKey string, p EventGuestSourceCreateParams,
) (map[string]any, error) {
	return s.client.post(ctx, s.path(eventKey, "/guest-sources"),
		params("kind", p.Kind, "check", stringOrNil(p.Check)), "")
}

// UpdateSource pauses or resumes a source, changes how its calls are checked,
// or matches its fields. It is single-attempt.
func (s *GuestsService) UpdateSource(
	ctx context.Context, eventKey, sourceID string, p EventGuestSourceUpdateParams,
) (map[string]any, error) {
	body := params(
		"state", stringOrNil(p.State),
		"check", stringOrNil(p.Check),
		"mapping", requestValueOrNil(p.Mapping),
	)
	return s.client.patch(ctx, s.path(eventKey, "/guest-sources/"+escape(sourceID)), body)
}

// DeleteSource stops a source for good; its guests stay on the list. It is
// single-attempt.
func (s *GuestsService) DeleteSource(
	ctx context.Context, eventKey, sourceID string,
) (map[string]any, error) {
	return s.client.delete(ctx, s.path(eventKey, "/guest-sources/"+escape(sourceID)))
}

// RetrieveSourceSample reads the first message a tool sent, to match its
// fields.
func (s *GuestsService) RetrieveSourceSample(
	ctx context.Context, eventKey, sourceID string,
) (map[string]any, error) {
	return s.client.get(ctx, s.path(eventKey, "/guest-sources/"+escape(sourceID)+"/sample"), nil)
}

// RotateSourceHook gives a hook address a new address and secret. The secret is
// returned once. It is single-attempt.
func (s *GuestsService) RotateSourceHook(
	ctx context.Context, eventKey, sourceID string,
) (map[string]any, error) {
	return s.client.post(ctx, s.path(eventKey, "/guest-sources/"+escape(sourceID)+"/rotate-hook"),
		nil, "")
}

// ListEvents lists recent guest changes, as webhooks send them. Pass nil for
// the first page.
func (s *GuestsService) ListEvents(
	ctx context.Context, p *GuestEventListParams,
) (map[string]any, error) {
	query := url.Values{}
	if p != nil {
		setIfNotEmpty(query, "event", p.Event)
		setIfNotEmpty(query, "eventKey", p.EventKey)
		setIntIfPositive(query, "limit", p.Limit)
	}
	return s.client.get(ctx, "/v1/guest-events", query)
}
