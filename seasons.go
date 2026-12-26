package seatlayer

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

// SeasonsService manages Fixed Renewable Seasons from trusted server code.
// Browser selection belongs in the distinct SeasonPicker and receives only a
// scoped buyer token minted through this service.
type SeasonsService struct{ client *Client }

type SeasonListParams struct {
	WorkspaceID    string
	StructureState string
	Limit          int
	Cursor         string
}

func (p *SeasonListParams) query() url.Values {
	values := url.Values{}
	if p == nil {
		return values
	}
	setIfNotEmpty(values, "workspaceId", p.WorkspaceID)
	setIfNotEmpty(values, "structureState", p.StructureState)
	setIfNotEmpty(values, "cursor", p.Cursor)
	if p.Limit > 0 {
		values.Set("limit", strconv.Itoa(p.Limit))
	}
	return values
}

type SeasonSelectionParams struct {
	EventKeys                  []string
	SourcePerformanceGroupKeys []string
	// WorkspaceID is the workspace Validate checks in. Empty is the dates' own.
	WorkspaceID string
}

func (p SeasonSelectionParams) body() map[string]any {
	return params(
		"eventKeys", seasonSliceOrNil(p.EventKeys),
		"sourcePerformanceGroupKeys", seasonSliceOrNil(p.SourcePerformanceGroupKeys),
		"workspaceId", stringOrNil(p.WorkspaceID),
	)
}

// SeasonInventoryMode is how a Season's seats are decided. Every Season answer
// carries it as "inventoryMode": "block" once season seats are turned on for
// it (inventoryMode "block" on create or update) or it sells from its block,
// else "per_hold".
type SeasonInventoryMode string

const (
	// SeasonInventoryModeBlock turns season seats on for the Season.
	SeasonInventoryModeBlock SeasonInventoryMode = "block"
	// SeasonInventoryModePerHold, the default, turns them off.
	SeasonInventoryModePerHold SeasonInventoryMode = "per_hold"
)

type SeasonCreateParams struct {
	Name                       string
	Edition                    NullableField[string]
	EventKeys                  []string
	SourcePerformanceGroupKeys []string
	// SingleTickets makes each date also sell its own single tickets once the
	// Season is on sale. Nil leaves it out: Season only, the default.
	SingleTickets *bool
	// InventoryMode SeasonInventoryModeBlock turns season seats on for this
	// Season. Empty leaves it out: "per_hold", the default. Anything else
	// answers 422 invalid_inventory_mode.
	InventoryMode SeasonInventoryMode
	// WorkspaceID is where the Season is made. Empty is its dates' own workspace.
	WorkspaceID    string
	IdempotencyKey string
}

type SeasonUpdateParams struct {
	ExpectedRevision int
	Name             string
	Edition          NullableField[string]
	// CheckoutMode is who takes the money: "seatlayer" or "server". Empty
	// leaves it unchanged; it cannot go back to undecided, and it is fixed once
	// a live booking exists.
	CheckoutMode string
	// TransferCutoffHours is how many hours (0 to 720) before a date starts its
	// tickets stop being sent to others. FieldNull means the club default
	// (Settings › Ticket site), or until it starts when the club has none.
	TransferCutoffHours NullableField[int]
	// ReturnCutoffHours is how many hours (0 to 720) before a date starts a
	// holder can no longer give a seat back. FieldNull means the club default.
	ReturnCutoffHours NullableField[int]
	// Audience is "embed_only" or "public" (listed on your SeatLayer website;
	// an ended Season cannot become public, 409 sales_ended). Empty leaves it
	// unchanged.
	Audience string
	// SingleTickets turned on while the Season is on sale opens each upcoming
	// date's own sales through its readiness checks; turned off, they stop. The
	// answer's singleTicketDates says which. Nil leaves it unchanged.
	SingleTickets *bool
	// SingleTicketsAt turns SingleTickets on by itself at this time: ISO 8601 with
	// an offset. FieldNull cancels it.
	SingleTicketsAt NullableField[string]
	// InventoryMode SeasonInventoryModeBlock turns season seats on for this
	// Season; SeasonInventoryModePerHold turns them off again, refused with
	// 409 season_block_exists once seats are set aside. It does not change the
	// Season's revision. Refused with 409 season_block_packages (more than one
	// package), 409 season_block_on_sale (sales already opened without season
	// seats), 409 season_not_draft_or_active, or 422 invalid_inventory_mode.
	// Empty leaves it unchanged.
	InventoryMode  SeasonInventoryMode
	IdempotencyKey string
}

type SeasonPlanCreateParams struct {
	Name                       string
	EventKeys                  []string
	SourcePerformanceGroupKeys []string
	IdempotencyKey             string
}

type SeasonDuplicateToLiveParams struct {
	EventKeys      []string
	Name           string
	IdempotencyKey string
}

type SeasonBuyerAccessSessionParams struct {
	AllowedOrigin string
	// IncludePublic may be false only beside ChannelIDs: the buyer then sees those
	// channels' seats alone.
	IncludePublic bool
	// ChannelIDs names the Season channels this buyer may take seats from, up to
	// 20. Each must have the access intent "server".
	ChannelIDs       []string
	ExpiresInSeconds int
	MaxQuantity      NullableField[int]
	BuyerRef         NullableField[string]
	// PlanActivationID picks the package when more than one is published.
	PlanActivationID string
	// Purpose is "sale" (the default), or "rehearsal" to try the sale before it
	// opens.
	Purpose string
	// BuyerEmail and BuyerName prefill SeatLayer checkout.
	BuyerEmail NullableField[string]
	BuyerName  NullableField[string]
}

type SeasonCancelBookingParams struct {
	CancelActionID   string
	BookingRef       string
	PlanActivationID string
	RightDisposition string
}

type SeasonHolderImportRow struct {
	RowID                 string   `json:"rowId"`
	HolderRef             string   `json:"holderRef"`
	PriorPlanActivationID string   `json:"priorPlanActivationId"`
	PriorContractRef      string   `json:"priorContractRef"`
	Labels                []string `json:"labels"`
	ExistingBookingRef    *string  `json:"existingBookingRef,omitempty"`
	// HolderEmail and HolderName are where the holder's renewal emails go.
	HolderEmail *string `json:"holderEmail,omitempty"`
	HolderName  *string `json:"holderName,omitempty"`
	// Guests is the number of guests of each table among Labels, by label. A
	// table sold for a number of guests needs it.
	Guests map[string]int `json:"guests,omitempty"`
}

type SeasonHolderImportParams struct {
	SuccessorPlanActivationID string
	DryRun                    *bool
	Rows                      []SeasonHolderImportRow
	IdempotencyKey            string
}

type SeasonRenewalOffersParams struct {
	SuccessorPlanActivationID string
	DeadlineAt                int64
	ContractIDs               []string
	IdempotencyKey            string
}

type SeasonAmendmentParams struct {
	EventKey string
	// Kind is "reschedule", "replace", "cancel_exception", "postpone" (the
	// date stays with no new time yet), or "cancel" (it will not happen).
	Kind     string
	StartsAt int64
	Name     string
	// Refund, with Kind "cancel" only, refunds each SeatLayer order's share of
	// the date as a job: "none" (the default) or "per_date". A whole-order
	// refund is the order refund. Empty leaves it out.
	Refund string
	// Reason is kept on the refund job. Empty leaves it out.
	Reason string
	// PlanActivationID names the package when more than one is published.
	PlanActivationID string
	EventKeys        []string
	// NotifyCustomers emails everyone with a ticket for the date about a
	// "cancel", a "postpone" or a new time. Off by default, except for the new
	// time of a date whose "postpone" was emailed; false turns that off too.
	NotifyCustomers *bool
	IdempotencyKey  string
}

type SeasonSupportLookupParams struct {
	BookingRef string
	HolderRef  string
}

// SeasonDateCancelVoidJobID names the job voiding a cancelled date's tickets:
// "sbj_void_" and the cancel's amendmentId. Cancelling a date starts it (a
// repeated cancel joins it); follow it with RetrieveBulkJob. Each Season ticket
// it voids is told by season.ticket.voided with reason date_cancelled.
func SeasonDateCancelVoidJobID(amendmentID string) string {
	return "sbj_void_" + amendmentID
}

// SeasonHolderImportRowsPerCall is the most rows one CreateHolderImport call
// takes for a package of dates dates. Each row is fenced on every date: 100 up
// to 20 dates, then 2300 / (dates + 3) rounded down, 43 at 50. A call with more
// answers 422 invalid_rows with maxRows in the error's Body.
func SeasonHolderImportRowsPerCall(dates int) int {
	return max(1, min(100, 2300/(max(1, dates)+3)))
}

// IsSeasonDateLeavePending reports whether an answer is the 202 a season-seats
// season's date cancel (CreateAmendment) or past date (MarkPerformancePast)
// sends while the date is still leaving every season seat: "state" "finishing",
// "code" "block_date_leave_pending", with "eventKey", "shardsLeft" and
// "shardCount". It finishes by itself: send the same request again after
// Retry-After to read how it ended.
func IsSeasonDateLeavePending(answer map[string]any) bool {
	return answer["state"] == "finishing" && answer["code"] == "block_date_leave_pending"
}

func seasonPath(seasonKey, suffix string) string {
	return "/v1/seasons/" + escape(seasonKey) + suffix
}

func seasonSliceOrNil[T any](values []T) any {
	if values == nil {
		return nil
	}
	return values
}

// List returns one cursor page of Seasons.
func (s *SeasonsService) List(ctx context.Context, p *SeasonListParams) (map[string]any, error) {
	return s.client.get(ctx, "/v1/seasons", p.query())
}

// Validate is a read-only compatibility preflight.
func (s *SeasonsService) Validate(ctx context.Context, p SeasonSelectionParams) (map[string]any, error) {
	return s.client.post(ctx, "/v1/seasons/validate", p.body(), "")
}

func (s *SeasonsService) Create(ctx context.Context, p SeasonCreateParams) (map[string]any, error) {
	body := p.SeasonSelectionParams().body()
	body["name"] = p.Name
	if value, present := p.Edition.requestValue(); present {
		body["edition"] = value
	}
	if p.SingleTickets != nil {
		body["singleTickets"] = *p.SingleTickets
	}
	if p.InventoryMode != "" {
		body["inventoryMode"] = string(p.InventoryMode)
	}
	return s.client.postHeaderReplay(ctx, "/v1/seasons", body, p.IdempotencyKey)
}

func (p SeasonCreateParams) SeasonSelectionParams() SeasonSelectionParams {
	return SeasonSelectionParams{
		EventKeys: p.EventKeys, SourcePerformanceGroupKeys: p.SourcePerformanceGroupKeys,
		WorkspaceID: p.WorkspaceID,
	}
}

func (s *SeasonsService) Retrieve(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, ""), nil)
}

// Update changes a Season at ExpectedRevision. The answer's singleTicketDates
// may carry jobRefused: why the season_singles job could not start. The change
// still stands, and sending SingleTickets true again opens any date still not
// open. An exact retry with the same ExpectedRevision and IdempotencyKey is not
// applied twice.
func (s *SeasonsService) Update(
	ctx context.Context, seasonKey string, p SeasonUpdateParams,
) (map[string]any, error) {
	body := params("expectedRevision", p.ExpectedRevision, "name", stringOrNil(p.Name),
		"checkoutMode", stringOrNil(p.CheckoutMode), "audience", stringOrNil(p.Audience),
		"singleTickets", pointerOrNil(p.SingleTickets),
		"inventoryMode", stringOrNil(string(p.InventoryMode)))
	if value, present := p.Edition.requestValue(); present {
		body["edition"] = value
	}
	if value, present := p.TransferCutoffHours.requestValue(); present {
		body["transferCutoffHours"] = value
	}
	if value, present := p.ReturnCutoffHours.requestValue(); present {
		body["returnCutoffHours"] = value
	}
	nullableFields(body, fieldRequestValue("singleTicketsAt", p.SingleTicketsAt))
	return s.client.mutationHeaderReplay(
		ctx, http.MethodPatch, seasonPath(seasonKey, ""), body, p.IdempotencyKey)
}

func (s *SeasonsService) Delete(
	ctx context.Context, seasonKey, idempotencyKey string,
) error {
	_, err := s.client.mutationHeaderReplay(
		ctx, http.MethodDelete, seasonPath(seasonKey, ""), nil, idempotencyKey)
	return err
}

func (s *SeasonsService) Activate(
	ctx context.Context, seasonKey string, expectedRevision int,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/activate"),
		params("expectedRevision", expectedRevision), "")
}

func (s *SeasonsService) Close(
	ctx context.Context, seasonKey string, expectedRevision int,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/close"),
		params("expectedRevision", expectedRevision), "")
}

func (s *SeasonsService) Archive(
	ctx context.Context, seasonKey string, expectedRevision int,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/archive"),
		params("expectedRevision", expectedRevision), "")
}

func (s *SeasonsService) RetrieveLifecycle(
	ctx context.Context, seasonKey, operationID string,
) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/lifecycle/"+escape(operationID)), nil)
}

func (s *SeasonsService) CreatePlan(
	ctx context.Context, seasonKey string, p SeasonPlanCreateParams,
) (map[string]any, error) {
	body := SeasonSelectionParams{
		EventKeys: p.EventKeys, SourcePerformanceGroupKeys: p.SourcePerformanceGroupKeys,
	}.body()
	body["name"] = p.Name
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/plans"), body, p.IdempotencyKey)
}

func (s *SeasonsService) RetrievePlan(
	ctx context.Context, seasonKey, planKey string,
) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/plans/"+escape(planKey)), nil)
}

func (s *SeasonsService) PublishPlan(
	ctx context.Context, seasonKey, planKey string, expectedRevision int,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/plans/"+escape(planKey)+"/publish"),
		params("expectedRevision", expectedRevision), "")
}

func (s *SeasonsService) SupersedePlan(
	ctx context.Context, seasonKey, planKey string, expectedRevision int,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/plans/"+escape(planKey)+"/supersede"),
		params("expectedRevision", expectedRevision), "")
}

func (s *SeasonsService) sales(
	ctx context.Context, seasonKey, action string, expectedRevision int,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/sales/"+action),
		params("expectedRevision", expectedRevision), "")
}

// OpenSales opens the Season's sales. With season seats turned on
// (InventoryMode SeasonInventoryModeBlock) but the seats not set aside yet it
// answers 409 block_not_ready.
func (s *SeasonsService) OpenSales(ctx context.Context, seasonKey string, expectedRevision int) (map[string]any, error) {
	return s.sales(ctx, seasonKey, "open", expectedRevision)
}

func (s *SeasonsService) PauseSales(ctx context.Context, seasonKey string, expectedRevision int) (map[string]any, error) {
	return s.sales(ctx, seasonKey, "pause", expectedRevision)
}

func (s *SeasonsService) ResumeSales(ctx context.Context, seasonKey string, expectedRevision int) (map[string]any, error) {
	return s.sales(ctx, seasonKey, "resume", expectedRevision)
}

func (s *SeasonsService) EndSales(ctx context.Context, seasonKey string, expectedRevision int) (map[string]any, error) {
	return s.sales(ctx, seasonKey, "end", expectedRevision)
}

func (s *SeasonsService) DuplicateToLive(
	ctx context.Context, seasonKey string, p SeasonDuplicateToLiveParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/duplicate-to-live"),
		params("eventKeys", p.EventKeys, "name", stringOrNil(p.Name)), p.IdempotencyKey)
}

// CreateBuyerAccessSession reveals a show-once bearer and is deliberately single-attempt.
func (s *SeasonsService) CreateBuyerAccessSession(
	ctx context.Context, seasonKey string, p SeasonBuyerAccessSessionParams,
) (map[string]any, error) {
	body := params(
		"allowedOrigin", p.AllowedOrigin,
		"includePublic", p.IncludePublic,
		"expiresInSeconds", intOrNil(p.ExpiresInSeconds),
		"planActivationId", stringOrNil(p.PlanActivationID),
		"purpose", stringOrNil(p.Purpose),
	)
	nullableFields(body,
		fieldRequestValue("maxQuantity", p.MaxQuantity),
		fieldRequestValue("buyerRef", p.BuyerRef),
		fieldRequestValue("buyerEmail", p.BuyerEmail),
		fieldRequestValue("buyerName", p.BuyerName),
	)
	if len(p.ChannelIDs) > 0 {
		body["channelIds"] = p.ChannelIDs
	}
	return s.client.post(ctx, seasonPath(seasonKey, "/buyer-access-sessions"), body, "")
}

func (s *SeasonsService) ListBuyerAccessSessions(
	ctx context.Context, seasonKey string, limit int,
) (map[string]any, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	return s.client.get(ctx, seasonPath(seasonKey, "/buyer-access-sessions"), query)
}

func (s *SeasonsService) RevokeBuyerAccessSession(
	ctx context.Context, seasonKey, sessionID string,
) (map[string]any, error) {
	return s.client.delete(ctx, seasonPath(seasonKey, "/buyer-access-sessions/"+escape(sessionID)))
}

func (s *SeasonsService) RetrieveHold(
	ctx context.Context, seasonKey, operationID string,
) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/holds/"+escape(operationID)), nil)
}

// BookHold books a held season seat after your payment. bookActionID names the
// booking, so the SDK sends it again after a lost answer: it is made once.
func (s *SeasonsService) BookHold(
	ctx context.Context, seasonKey, operationID, bookActionID, bookingRef string,
) (map[string]any, error) {
	booking, _, err := s.client.postSafeToRepeat(ctx, seasonPath(seasonKey, "/holds/"+escape(operationID)+"/book"),
		params("bookActionId", bookActionID, "bookingRef", bookingRef), "")
	return booking, err
}

func (s *SeasonsService) RetrieveBooking(
	ctx context.Context, seasonKey, actionID string,
) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/bookings/"+escape(actionID)), nil)
}

// CancelBooking cancels a season booking. CancelActionID names the cancel, so
// the SDK sends it again after a lost answer.
func (s *SeasonsService) CancelBooking(
	ctx context.Context, seasonKey, actionID string, p SeasonCancelBookingParams,
) (map[string]any, error) {
	booking, _, err := s.client.postSafeToRepeat(ctx, seasonPath(seasonKey, "/bookings/"+escape(actionID)+"/cancel"),
		params(
			"cancelActionId", p.CancelActionID,
			"bookingRef", p.BookingRef,
			"planActivationId", p.PlanActivationID,
			"rightDisposition", p.RightDisposition,
		), "")
	return booking, err
}

func (s *SeasonsService) ValidateBuyerRehearsal(
	ctx context.Context, seasonKey string,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/buyer-rehearsals/validate"), nil, "")
}

// CreateHolderImport imports incumbent holders, as a dry run or for real. A
// package holds 2 to 50 dates, and a call takes at most
// SeasonHolderImportRowsPerCall(dates) rows (100 up to 20 dates); more answers
// 422 invalid_rows, a *ValidationError with maxRows in its Body.
func (s *SeasonsService) CreateHolderImport(
	ctx context.Context, seasonKey string, p SeasonHolderImportParams,
) (map[string]any, error) {
	body := params(
		"successorPlanActivationId", p.SuccessorPlanActivationID,
		"dryRun", pointerOrNil(p.DryRun),
		"rows", p.Rows,
	)
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/imports"), body, p.IdempotencyKey)
}

func (s *SeasonsService) RetrieveHolderImport(
	ctx context.Context, seasonKey, importID string,
) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/imports/"+escape(importID)), nil)
}

// CreateRenewalOffers makes one renewal offer per eligible prior Contract.
// For 100 contracts or fewer it answers 201 {"offers": [...]}. Above 100 it
// answers 202 {"job": ..., "batchId": ...}: a renewal_run job makes the offers.
// Follow it with RetrieveBulkJob, then read the offers with ListRenewalOffers.
// It is retried safely with one Idempotency-Key, which answers the same job.
// It can refuse with 409 job_mismatch or 503 season_not_configured.
func (s *SeasonsService) CreateRenewalOffers(
	ctx context.Context, seasonKey string, p SeasonRenewalOffersParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/renewal-offers"),
		params(
			"successorPlanActivationId", stringOrNil(p.SuccessorPlanActivationID),
			"deadlineAt", p.DeadlineAt,
			"contractIds", seasonSliceOrNil(p.ContractIDs),
		), p.IdempotencyKey)
}

// ListRenewalOffers reads one page of renewal offers, newest first; the answer's
// nextCursor reads the next page and is null on the last. Pass one
// SeasonOfferPageParams to page (Limit 1-100, default 100); existing calls
// compile unchanged and read the first page.
func (s *SeasonsService) ListRenewalOffers(
	ctx context.Context, seasonKey string, options ...SeasonOfferPageParams,
) (map[string]any, error) {
	query, err := offerPageQuery("ListRenewalOffers", options)
	if err != nil {
		return nil, err
	}
	return s.client.get(ctx, seasonPath(seasonKey, "/renewal-offers"), query)
}

func (s *SeasonsService) RetrieveRenewalOffer(
	ctx context.Context, seasonKey, offerID string,
) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/renewal-offers/"+escape(offerID)), nil)
}

func (s *SeasonsService) ExtendRenewalOffer(
	ctx context.Context, seasonKey, offerID string, deadlineAt int64,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/renewal-offers/"+escape(offerID)+"/extend"),
		params("deadlineAt", deadlineAt), "")
}

func (s *SeasonsService) InspectRenewalOffer(
	ctx context.Context, seasonKey, offerID string,
) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/renewal-offers/"+escape(offerID)+"/inspect"), nil)
}

// CommitRenewalOffer renews after your own payment. commitActionID names the
// renewal, so the SDK sends it again after a lost answer: it is made once.
func (s *SeasonsService) CommitRenewalOffer(
	ctx context.Context, seasonKey, offerID, commitActionID, orderRef, bookingRef, planActivationID string,
) (map[string]any, error) {
	offer, _, err := s.client.postSafeToRepeat(ctx, seasonPath(seasonKey, "/renewal-offers/"+escape(offerID)+"/commit"),
		params(
			"commitActionId", commitActionID,
			"orderRef", orderRef,
			"bookingRef", bookingRef,
			"planActivationId", planActivationID,
		), "")
	return offer, err
}

// DeclineRenewalOffer declines an offer and releases its seats at once. Pass
// one SeasonRenewalDeclineParams to keep the holder's reason on the offer.
func (s *SeasonsService) DeclineRenewalOffer(
	ctx context.Context, seasonKey, offerID string, options ...SeasonRenewalDeclineParams,
) (map[string]any, error) {
	if len(options) > 1 {
		return nil, errors.New("seatlayer: DeclineRenewalOffer accepts at most one params value")
	}
	body := map[string]any{}
	if len(options) == 1 {
		body = options[0].body()
	}
	return s.client.post(ctx, seasonPath(seasonKey, "/renewal-offers/"+escape(offerID)+"/decline"),
		body, "")
}

func (s *SeasonsService) ReleaseRenewalOffer(
	ctx context.Context, seasonKey, offerID string,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/renewal-offers/"+escape(offerID)+"/release"),
		map[string]any{}, "")
}

// ListOccurrences lists a package's dates. Name its planActivationID when the
// Season has more than one published package.
func (s *SeasonsService) ListOccurrences(
	ctx context.Context, seasonKey string, planActivationID ...string,
) (map[string]any, error) {
	if len(planActivationID) > 1 {
		return nil, errors.New("seatlayer: ListOccurrences accepts at most one planActivationID")
	}
	query := url.Values{}
	if len(planActivationID) == 1 {
		setIfNotEmpty(query, "planActivationId", planActivationID[0])
	}
	return s.client.get(ctx, seasonPath(seasonKey, "/occurrences"), query)
}

// CreateAmendment postpones, reschedules, replaces or cancels one date. A
// "cancel" also voids every live ticket for the date as a date_cancel_void job,
// SeasonDateCancelVoidJobID(amendmentId), which the answer does not name;
// follow it with RetrieveBulkJob. With a Refund, refundJob names the refund job.
// A cancelled date can't be moved (reschedule), postponed or replaced:
// 409 performance_cancelled. On a season-seats season, a "cancel" first takes
// the date off every season seat: while that finishes the answer is a 202
// (check with IsSeasonDateLeavePending); send the same request again to read
// the amendment.
func (s *SeasonsService) CreateAmendment(
	ctx context.Context, seasonKey string, p SeasonAmendmentParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/amendments"),
		params(
			"eventKey", p.EventKey,
			"kind", p.Kind,
			"startsAt", int64OrNil(p.StartsAt),
			"name", stringOrNil(p.Name),
			"refund", stringOrNil(p.Refund),
			"reason", stringOrNil(p.Reason),
			"planActivationId", stringOrNil(p.PlanActivationID),
			"eventKeys", seasonSliceOrNil(p.EventKeys),
			"notifyCustomers", pointerOrNil(p.NotifyCustomers),
		), p.IdempotencyKey)
}

func (s *SeasonsService) ListAmendments(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/amendments"), nil)
}

func (s *SeasonsService) RetrieveAmendment(
	ctx context.Context, seasonKey, amendmentID string,
) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/amendments/"+escape(amendmentID)), nil)
}

func (s *SeasonsService) RetrieveReport(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/reports"), nil)
}

func (s *SeasonsService) ListOperations(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/operations"), nil)
}

func (s *SeasonsService) RetrieveSupportLookup(
	ctx context.Context, seasonKey string, p *SeasonSupportLookupParams,
) (map[string]any, error) {
	query := url.Values{}
	if p != nil {
		setIfNotEmpty(query, "bookingRef", p.BookingRef)
		setIfNotEmpty(query, "holderRef", p.HolderRef)
	}
	return s.client.get(ctx, seasonPath(seasonKey, "/support-lookups"), query)
}

// SeasonOutboxListParams filters and pages a Season's events.
type SeasonOutboxListParams struct {
	// State "undelivered" lists every event not delivered yet, 50 a page. Empty
	// lists the newest 100 of any kind.
	State string
	// Cursor is the "nextCursor" of the page before, with State "undelivered".
	Cursor string
}

// ListOutbox lists a Season's events, newest first. The optional params value
// preserves the original no-argument call shape.
func (s *SeasonsService) ListOutbox(
	ctx context.Context, seasonKey string, options ...SeasonOutboxListParams,
) (map[string]any, error) {
	if len(options) > 1 {
		return nil, errors.New("seatlayer: ListOutbox accepts at most one params value")
	}
	query := url.Values{}
	if len(options) == 1 {
		setIfNotEmpty(query, "state", options[0].State)
		setIfNotEmpty(query, "cursor", options[0].Cursor)
	}
	return s.client.get(ctx, seasonPath(seasonKey, "/outbox"), query)
}

func (s *SeasonsService) ReplayOutbox(
	ctx context.Context, seasonKey, occurrenceID string,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/outbox/"+escape(occurrenceID)+"/replay"),
		map[string]any{}, "")
}

func (s *SeasonsService) ListAudit(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/audit"), nil)
}

func (s *SeasonsService) ExportSupportSnapshot(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/export"), nil)
}

// SeasonHolderImportFromSeasonParams derives renewal rights from a previous
// Season's holders instead of uploaded rows.
type SeasonHolderImportFromSeasonParams struct {
	SourceSeasonID            string
	SuccessorPlanActivationID string
	// DryRun checks the import without committing it. Nil leaves it out.
	DryRun *bool
	// PackageMap says which new package each old one renews into, by plan
	// activation id, when the Season sells more than one.
	PackageMap     map[string]string
	IdempotencyKey string
}

// SeasonPerformancesCreateParams creates performances inside a draft Season
// from a repeat rule.
type SeasonPerformancesCreateParams struct {
	TitlePattern string
	// FirstStartsAt is epoch milliseconds. Zero leaves it out.
	FirstStartsAt int64
	Timezone      string
	// Repeat is one of none, daily, weekly, biweekly or dates.
	Repeat string
	// Count is how many performances to create. Zero leaves it out.
	Count int
	// Dates are epoch milliseconds, used with Repeat "dates".
	Dates           []int64
	Venue           NullableField[string]
	DurationMinutes NullableField[int]
	// Region places live inventory near the venue. Empty leaves it out.
	Region           EventHostingRegion
	AttachToPlanKeys []string
	// NotifyCustomers, with AttachToPlanKeys on a published Season, emails each
	// holder who gets a ticket for the new dates.
	NotifyCustomers *bool
	IdempotencyKey  string
}

// SeasonPerformancesAttachParams attaches existing events to a draft Season.
type SeasonPerformancesAttachParams struct {
	EventKeys        []string
	AttachToPlanKeys []string
	IdempotencyKey   string
}

// SeasonPlanUpdateParams renames or re-scopes a draft package. Empty fields
// are left out.
type SeasonPlanUpdateParams struct {
	Name           string
	EventKeys      []string
	IdempotencyKey string
}

// SeasonCheckoutTestParams scopes a Season checkout test.
type SeasonCheckoutTestParams struct {
	PlanKey string
	// Quantity is the number of seats, 1 to 4. Zero leaves it out.
	Quantity       int
	IdempotencyKey string
}

// The price types a package can price a category for.
const (
	SeasonPriceTypeAdult      = "adult"
	SeasonPriceTypeChild      = "child"
	SeasonPriceTypeConcession = "concession"
	SeasonPriceTypeSenior     = "senior"
	SeasonPriceTypeStudent    = "student"
)

// SeasonPackagePrice is one category price, in minor units, for a package.
type SeasonPackagePrice struct {
	CategoryKey string `json:"categoryKey"`
	// PriceTypeKey is one of the SeasonPriceType constants. Empty leaves it
	// out, which prices the category for adults. Each category takes each type once.
	PriceTypeKey string `json:"priceTypeKey,omitempty"`
	UnitPrice    int64  `json:"unitPrice"`
}

// SeasonPackagePricesParams replaces every category price of a package.
type SeasonPackagePricesParams struct {
	Prices []SeasonPackagePrice
	// Currency is a three-letter code. Empty leaves it out.
	Currency       string
	IdempotencyKey string
}

// SeasonStandingArea is one standing area a Season sells.
type SeasonStandingArea struct {
	// AreaID is the area's id on the floor plan, from ListStandingAreas.
	AreaID string `json:"areaId"`
	// MaxPlaces is the most places the Season may sell here. Zero sets no limit.
	MaxPlaces int `json:"maxPlaces,omitempty"`
}

// SeasonStandingAreasParams replaces the standing areas a Season sells.
type SeasonStandingAreasParams struct {
	Areas          []SeasonStandingArea
	IdempotencyKey string
}

// SeasonTablesParams replaces the categories whose whole tables a Season sells.
type SeasonTablesParams struct {
	CategoryKeys   []string
	IdempotencyKey string
}

// SeasonChannelCreateParams creates a Season sales channel.
type SeasonChannelCreateParams struct {
	Name string
	// AccessIntent says who sells the seats: "hosted_link" a private link,
	// "internal" your own staff, "server" your own website or app, "none" (the
	// default) nobody for now.
	AccessIntent string
	// ReleaseAt is when its free seats go back to Public sale by themselves, in
	// epoch milliseconds. Zero keeps them until you give them back.
	ReleaseAt      int64
	IdempotencyKey string
}

// SeasonChannelUpdateParams changes a Season channel. Empty fields stay as they
// are.
type SeasonChannelUpdateParams struct {
	Name         string
	AccessIntent string
	// ReleaseAt moves the time its free seats go back; FieldNull removes it.
	ReleaseAt NullableField[int64]
}

// SeasonAccessLinkCreateParams configures a private link to a Season channel.
type SeasonAccessLinkCreateParams struct {
	// Label is a name only you see.
	Label string
	// IncludePublic lets the link's buyers take Public sale seats too.
	IncludePublic *bool
	// ExpiresAt is when it stops opening, in epoch milliseconds.
	ExpiresAt      int64
	MaxRedemptions int
	// MaxQuantity is the most season tickets for one buyer.
	MaxQuantity       int
	SessionTTLSeconds int
	Reason            string
}

// SeasonMarkPastParams marks a Season performance as past.
type SeasonMarkPastParams struct {
	Force          bool
	IdempotencyKey string
}

// SeasonInventorySource names where returned seats came from: set exactly one
// of BookingActionID or RenewalOfferID.
type SeasonInventorySource struct {
	BookingActionID string `json:"bookingActionId,omitempty"`
	RenewalOfferID  string `json:"renewalOfferId,omitempty"`
}

// SeasonOccurrenceReturnParams returns one occurrence allocation to Event inventory.
type SeasonOccurrenceReturnParams struct {
	ActionID         string
	BookingRef       string
	PlanActivationID string
	Labels           []string
	Source           SeasonInventorySource
}

// SeasonOccurrenceReclaimParams reclaims returned occurrence inventory.
type SeasonOccurrenceReclaimParams struct {
	ActionID         string
	ReturnActionID   string
	BookingRef       string
	PlanActivationID string
	Labels           []string
	Source           SeasonInventorySource
}

// SeasonHolderListParams filters and pages a Season's holders.
type SeasonHolderListParams struct {
	// Q searches holder name, email, reference, order number or seat.
	Q      string
	Status string
	Cursor string
	Limit  int
}

// SeasonHolderExportParams filters the holders CSV export.
type SeasonHolderExportParams struct {
	// Q searches holder name, email, reference, order number or seat.
	Q      string
	Status string
}

// SeasonOrderDateCancelParams takes back one date of a Season order.
type SeasonOrderDateCancelParams struct {
	ActionID       string
	IdempotencyKey string
}

// SeasonRenewalContactParams sets who a renewal offer is sent to. Use
// FieldNull to clear a value.
type SeasonRenewalContactParams struct {
	Email NullableField[string]
	Name  NullableField[string]
}

// SeasonRenewalNoticesParams limits renewal notices to some offers, at most
// 20,000. Empty OfferIDs leaves the field out.
type SeasonRenewalNoticesParams struct {
	OfferIDs []string
	// BatchID, instead of OfferIDs, emails every open offer one CreateRenewalOffers batch made (its batchId).
	BatchID string
}

// SeasonOfferPageParams pages renewal offers, newest first. Cursor is the
// nextCursor of the page before; empty reads the first page. Limit is the page
// size, 1-100 for ListRenewalOffers and 1-500 for RetrieveHostedRenewals; zero
// leaves it out for the default (100 and 500). A cursor the list did not give
// out, or a limit out of range, answers 400 invalid_cursor or invalid_limit.
type SeasonOfferPageParams struct {
	Cursor string
	Limit  int
}

func offerPageQuery(method string, options []SeasonOfferPageParams) (url.Values, error) {
	if len(options) > 1 {
		return nil, errors.New("seatlayer: " + method + " accepts at most one params value")
	}
	query := url.Values{}
	if len(options) == 1 {
		setIfNotEmpty(query, "cursor", options[0].Cursor)
		if options[0].Limit > 0 {
			query.Set("limit", strconv.Itoa(options[0].Limit))
		}
	}
	return query, nil
}

// SeasonRenewalCheckoutParams starts a SeatLayer checkout that renews an
// offer. ReturnURL is required and must be on one of the organization's
// allowed domains; the buyer comes back there with seatlayer_checkout=success
// or cancelled added. Empty optional fields are left out.
type SeasonRenewalCheckoutParams struct {
	ReturnURL string
	// BuyerEmail is where the tickets go when no email is on file for the
	// holder; the one on file wins.
	BuyerEmail string
	BuyerName  string
	// Provider picks the connected gateway when the organization has more
	// than one.
	Provider       string
	IdempotencyKey string
}

func (p SeasonRenewalCheckoutParams) body() map[string]any {
	return params(
		"returnUrl", p.ReturnURL,
		"buyerEmail", stringOrNil(p.BuyerEmail),
		"buyerName", stringOrNil(p.BuyerName),
		"provider", stringOrNil(p.Provider),
	)
}

// SeasonRenewalDeclineParams gives the holder's reason for declining, 1 to 200
// characters, kept on the offer as declineReason. An empty Reason is left out.
type SeasonRenewalDeclineParams struct {
	Reason string
}

func (p SeasonRenewalDeclineParams) body() map[string]any {
	return params("reason", stringOrNil(p.Reason))
}

// SeasonPerformanceRefundParams refunds every SeatLayer order holding a
// cancelled date.
type SeasonPerformanceRefundParams struct {
	// Amount is "per_date": the date's share of each order, rounded down.
	// "full" is refused (422 date_refund_per_date_only); refund a whole order
	// with Orders.Refund.
	Amount string
	// Reason is kept on the job. Empty leaves it out.
	Reason         string
	IdempotencyKey string
}

// CreateHolderImportFromSeason dry-runs or commits renewal rights derived from
// a previous Season's holders. A dry run answers 200 and a commit of 100
// holders or fewer 201, both {"import": ...}. A commit of more than 100
// holders answers 202 {"job": ...}: a holder_import job brings them across.
// Follow it with RetrieveBulkJob; its summary has the same counts when it
// completes. The same Idempotency-Key answers the same job. It can refuse with
// 409 job_mismatch, or 503 job_busy or season_not_configured.
func (s *SeasonsService) CreateHolderImportFromSeason(
	ctx context.Context, seasonKey string, p SeasonHolderImportFromSeasonParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/imports/from-season"),
		params(
			"sourceSeasonId", p.SourceSeasonID,
			"successorPlanActivationId", p.SuccessorPlanActivationID,
			"dryRun", pointerOrNil(p.DryRun),
			"packageMap", valuesOrNil(p.PackageMap),
		), p.IdempotencyKey)
}

// ListPerformances lists the Season's performances and package membership in
// every lifecycle state.
func (s *SeasonsService) ListPerformances(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/performances"), nil)
}

// CreatePerformances creates performances inside a draft Season from a repeat rule.
func (s *SeasonsService) CreatePerformances(
	ctx context.Context, seasonKey string, p SeasonPerformancesCreateParams,
) (map[string]any, error) {
	body := params(
		"titlePattern", p.TitlePattern,
		"firstStartsAt", int64OrNil(p.FirstStartsAt),
		"timezone", p.Timezone,
		"repeat", p.Repeat,
		"count", intOrNil(p.Count),
		"dates", seasonSliceOrNil(p.Dates),
		"region", stringOrNil(string(p.Region)),
		"attachToPlanKeys", seasonSliceOrNil(p.AttachToPlanKeys),
		"notifyCustomers", pointerOrNil(p.NotifyCustomers),
	)
	nullableFields(body,
		fieldRequestValue("venue", p.Venue),
		fieldRequestValue("durationMinutes", p.DurationMinutes),
	)
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/performances"), body, p.IdempotencyKey)
}

// AttachPerformances attaches existing events to a draft Season and its packages.
func (s *SeasonsService) AttachPerformances(
	ctx context.Context, seasonKey string, p SeasonPerformancesAttachParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/performances/attach"),
		params(
			"eventKeys", p.EventKeys,
			"attachToPlanKeys", seasonSliceOrNil(p.AttachToPlanKeys),
		), p.IdempotencyKey)
}

// DeletePerformance removes a performance from a draft Season and every package.
func (s *SeasonsService) DeletePerformance(
	ctx context.Context, seasonKey, eventKey, idempotencyKey string,
) (map[string]any, error) {
	return s.client.mutationHeaderReplay(ctx, http.MethodDelete,
		seasonPath(seasonKey, "/performances/"+escape(eventKey)), nil, idempotencyKey)
}

// UpdatePlan renames a draft package or changes the performances it covers.
func (s *SeasonsService) UpdatePlan(
	ctx context.Context, seasonKey, planKey string, p SeasonPlanUpdateParams,
) (map[string]any, error) {
	return s.client.mutationHeaderReplay(ctx, http.MethodPatch,
		seasonPath(seasonKey, "/plans/"+escape(planKey)),
		params("name", stringOrNil(p.Name), "eventKeys", seasonSliceOrNil(p.EventKeys)),
		p.IdempotencyKey)
}

// DeletePlan deletes a draft package that is not the last one. The API answers
// 204 with no body, so only an error comes back.
func (s *SeasonsService) DeletePlan(
	ctx context.Context, seasonKey, planKey, idempotencyKey string,
) error {
	_, err := s.client.mutationHeaderReplay(ctx, http.MethodDelete,
		seasonPath(seasonKey, "/plans/"+escape(planKey)), nil, idempotencyKey)
	return err
}

// Publish activates the Season structure and publishes every draft package in
// one retryable call.
func (s *SeasonsService) Publish(
	ctx context.Context, seasonKey, idempotencyKey string,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/publish"), nil, idempotencyKey)
}

// CreateCheckoutTest runs a server-side hold and release to prove the Season
// buyer path. Pass nil to send no body.
func (s *SeasonsService) CreateCheckoutTest(
	ctx context.Context, seasonKey string, p *SeasonCheckoutTestParams,
) (map[string]any, error) {
	var body any
	idempotencyKey := ""
	if p != nil {
		body = params("planKey", stringOrNil(p.PlanKey), "quantity", intOrNil(p.Quantity))
		idempotencyKey = p.IdempotencyKey
	}
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/checkout-tests"), body, idempotencyKey)
}

// ListCheckoutTests lists recent Season checkout tests, newest first.
func (s *SeasonsService) ListCheckoutTests(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/checkout-tests"), nil)
}

// ReplacePackagePrices replaces a package price table, per chart category, in
// minor units.
func (s *SeasonsService) ReplacePackagePrices(
	ctx context.Context, seasonKey, planKey string, p SeasonPackagePricesParams,
) (map[string]any, error) {
	prices := p.Prices
	if prices == nil {
		// prices is required on the wire; an empty list clears them.
		prices = []SeasonPackagePrice{}
	}
	return s.client.mutationHeaderReplay(ctx, http.MethodPut,
		seasonPath(seasonKey, "/plans/"+escape(planKey)+"/prices"),
		params("prices", prices, "currency", stringOrNil(p.Currency)), p.IdempotencyKey)
}

// ListStandingAreas lists the floor plan's standing areas and which of them the
// Season sells.
func (s *SeasonsService) ListStandingAreas(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/standing-areas"), nil)
}

// ReplaceStandingAreas chooses the standing areas a Season sells. An area left
// out stops selling for the Season; places already sold stay sold. It is retried
// safely with one Idempotency-Key.
func (s *SeasonsService) ReplaceStandingAreas(
	ctx context.Context, seasonKey string, p SeasonStandingAreasParams,
) (map[string]any, error) {
	areas := p.Areas
	if areas == nil {
		// areas is required on the wire; an empty list sells none.
		areas = []SeasonStandingArea{}
	}
	return s.client.mutationHeaderReplay(ctx, http.MethodPut,
		seasonPath(seasonKey, "/standing-areas"), params("areas", areas), p.IdempotencyKey)
}

// ListTables lists the floor plan's whole tables by category and which of them
// the Season sells.
func (s *SeasonsService) ListTables(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/tables"), nil)
}

// ReplaceTables chooses the categories whose whole tables a Season sells. No
// category keeps every whole table for single tickets. It is retried safely with
// one Idempotency-Key.
func (s *SeasonsService) ReplaceTables(
	ctx context.Context, seasonKey string, p SeasonTablesParams,
) (map[string]any, error) {
	categories := p.CategoryKeys
	if categories == nil {
		// categoryKeys is required on the wire; an empty list sells none.
		categories = []string{}
	}
	return s.client.mutationHeaderReplay(ctx, http.MethodPut,
		seasonPath(seasonKey, "/tables"), params("categoryKeys", categories), p.IdempotencyKey)
}

// ListChannels lists the Season's sales channels, with what each keeps, sold and
// earned.
func (s *SeasonsService) ListChannels(
	ctx context.Context, seasonKey string,
) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/channels"), nil)
}

// CreateChannel creates a Season sales channel: the same seats kept on every date.
// It is retried safely with one Idempotency-Key.
func (s *SeasonsService) CreateChannel(
	ctx context.Context, seasonKey string, p SeasonChannelCreateParams,
) (map[string]any, error) {
	body := params(
		"name", p.Name,
		"accessIntent", stringOrNil(p.AccessIntent),
		"releaseAt", int64OrNil(p.ReleaseAt),
	)
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/channels"), body, p.IdempotencyKey)
}

// UpdateChannel changes a Season channel.
func (s *SeasonsService) UpdateChannel(
	ctx context.Context, seasonKey, channelID string, p SeasonChannelUpdateParams,
) (map[string]any, error) {
	body := params("name", stringOrNil(p.Name), "accessIntent", stringOrNil(p.AccessIntent))
	nullableFields(body, fieldRequestValue("releaseAt", p.ReleaseAt))
	return s.client.patch(ctx, seasonChannelPath(seasonKey, channelID, ""), body)
}

// ListChannelSeats lists the seat labels of each channel. Seats on Public sale
// are not in it.
func (s *SeasonsService) ListChannelSeats(
	ctx context.Context, seasonKey string,
) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/channels/seats"), nil)
}

// UpdateChannelAssignments gives seats to a channel on every date, up to 5,000 a
// call. An empty channelID gives them back to Public sale. "refused" in the answer
// names each seat that stayed where it was.
func (s *SeasonsService) UpdateChannelAssignments(
	ctx context.Context, seasonKey, channelID string, labels []string,
) (map[string]any, error) {
	body := map[string]any{"channelId": stringOrNil(channelID), "labels": labels}
	return s.client.post(ctx, seasonPath(seasonKey, "/channels/assignments"), body, "")
}

// GiveBackChannelSeats gives a channel's free seats back to Public sale on every
// date now. The channel stays.
func (s *SeasonsService) GiveBackChannelSeats(
	ctx context.Context, seasonKey, channelID string,
) (map[string]any, error) {
	return s.client.post(ctx, seasonChannelPath(seasonKey, channelID, "/give-back"), nil, "")
}

// ArchiveChannel ends a channel: its private links stop at once and its free seats
// go back to Public sale.
func (s *SeasonsService) ArchiveChannel(
	ctx context.Context, seasonKey, channelID string,
) (map[string]any, error) {
	return s.client.post(ctx, seasonChannelPath(seasonKey, channelID, "/archive"), nil, "")
}

// CreateAccessLink creates a private link that sells the channel's seats. Its URL
// is revealed once, so store it at once. The call is sent once.
func (s *SeasonsService) CreateAccessLink(
	ctx context.Context, seasonKey, channelID string, p SeasonAccessLinkCreateParams,
) (AccessLinkReveal, error) {
	body := params(
		"label", stringOrNil(p.Label),
		"includePublic", pointerOrNil(p.IncludePublic),
		"expiresAt", int64OrNil(p.ExpiresAt),
		"maxRedemptions", intOrNil(p.MaxRedemptions),
		"maxQuantity", intOrNil(p.MaxQuantity),
		"sessionTtlSeconds", intOrNil(p.SessionTTLSeconds),
		"reason", stringOrNil(p.Reason),
	)
	response, err := s.client.post(ctx, seasonChannelPath(seasonKey, channelID, "/access-links"), body, "")
	if err != nil {
		return AccessLinkReveal{}, err
	}
	return decodeResponse[AccessLinkReveal](response)
}

// ListAccessLinks lists a channel's private links, never the address itself.
func (s *SeasonsService) ListAccessLinks(
	ctx context.Context, seasonKey, channelID string,
) (map[string]any, error) {
	return s.client.get(ctx, seasonChannelPath(seasonKey, channelID, "/access-links"), nil)
}

// RevokeAccessLink turns a private link off. endActiveSessions also ends the
// visits of buyers who opened it before.
func (s *SeasonsService) RevokeAccessLink(
	ctx context.Context, seasonKey, channelID, linkID string, endActiveSessions bool,
) (map[string]any, error) {
	query := url.Values{}
	if endActiveSessions {
		query.Set("endActiveSessions", "1")
	}
	return s.client.deleteQuery(ctx,
		seasonChannelPath(seasonKey, channelID, "/access-links/"+escape(linkID)), query)
}

func seasonChannelPath(seasonKey, channelID, suffix string) string {
	return seasonPath(seasonKey, "/channels/"+escape(channelID)+suffix)
}

// ListPrices lists every package price table for the Season.
func (s *SeasonsService) ListPrices(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/prices"), nil)
}

// SeasonPlanPerformanceOptions changes how a date joins or leaves a published
// package.
type SeasonPlanPerformanceOptions struct {
	// NotifyCustomers emails each holder who gets a ticket for the date, or whose
	// ticket for it stops working. Nil leaves it out: off, the default.
	NotifyCustomers *bool
}

// AttachPlanPerformance adds a performance to a published package and extends
// its allocations. The optional value preserves the original call shape.
func (s *SeasonsService) AttachPlanPerformance(
	ctx context.Context, seasonKey, planKey, eventKey, idempotencyKey string,
	options ...SeasonPlanPerformanceOptions,
) (map[string]any, error) {
	notify, err := notifyCustomers("AttachPlanPerformance", options)
	if err != nil {
		return nil, err
	}
	return s.client.postHeaderReplay(ctx,
		seasonPath(seasonKey, "/plans/"+escape(planKey)+"/performances"),
		params("eventKey", eventKey, "notifyCustomers", pointerOrNil(notify)), idempotencyKey)
}

// DeletePlanPerformance removes a performance from a published package and
// releases its allocations. The optional value preserves the original call shape.
func (s *SeasonsService) DeletePlanPerformance(
	ctx context.Context, seasonKey, planKey, eventKey, idempotencyKey string,
	options ...SeasonPlanPerformanceOptions,
) (map[string]any, error) {
	notify, err := notifyCustomers("DeletePlanPerformance", options)
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	if notify != nil {
		query.Set("notifyCustomers", strconv.FormatBool(*notify))
	}
	changed, _, err := s.client.do(ctx, http.MethodDelete,
		seasonPath(seasonKey, "/plans/"+escape(planKey)+"/performances/"+escape(eventKey)),
		query, nil, idempotencyKey, repeatReplay)
	return changed, err
}

func notifyCustomers(method string, options []SeasonPlanPerformanceOptions) (*bool, error) {
	if len(options) > 1 {
		return nil, errors.New("seatlayer: " + method + " accepts at most one options value")
	}
	if len(options) == 0 {
		return nil, nil
	}
	return options[0].NotifyCustomers, nil
}

// MarkPerformancePast marks a performance past so it stops blocking new Season sales.
// A cancelled date answers 409 performance_cancelled. On a season-seats season
// the date first leaves every season seat: while that finishes the answer is a
// 202 (check with IsSeasonDateLeavePending).
func (s *SeasonsService) MarkPerformancePast(
	ctx context.Context, seasonKey, eventKey string, p SeasonMarkPastParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx,
		seasonPath(seasonKey, "/performances/"+escape(eventKey)+"/past"),
		params("force", boolOrNil(p.Force)), p.IdempotencyKey)
}

// ReturnOccurrenceInventory returns one Season occurrence allocation to
// ordinary Event inventory. It is single-attempt; ActionID makes a repeat safe.
func (s *SeasonsService) ReturnOccurrenceInventory(
	ctx context.Context, seasonKey, eventKey string, p SeasonOccurrenceReturnParams,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/occurrences/"+escape(eventKey)+"/returns"),
		params(
			"actionId", p.ActionID,
			"bookingRef", p.BookingRef,
			"planActivationId", p.PlanActivationID,
			"labels", p.Labels,
			"source", p.Source,
		), "")
}

// ReclaimOccurrenceInventory reclaims returned occurrence inventory while it is
// still free. It is single-attempt; ActionID makes a repeat safe.
func (s *SeasonsService) ReclaimOccurrenceInventory(
	ctx context.Context, seasonKey, eventKey string, p SeasonOccurrenceReclaimParams,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/occurrences/"+escape(eventKey)+"/reclaims"),
		params(
			"actionId", p.ActionID,
			"returnActionId", p.ReturnActionID,
			"bookingRef", p.BookingRef,
			"planActivationId", p.PlanActivationID,
			"labels", p.Labels,
			"source", p.Source,
		), "")
}

// ListHolders lists Season ticket holders, one cursor page at a time.
func (s *SeasonsService) ListHolders(
	ctx context.Context, seasonKey string, p *SeasonHolderListParams,
) (map[string]any, error) {
	query := url.Values{}
	if p != nil {
		setIfNotEmpty(query, "q", p.Q)
		setIfNotEmpty(query, "status", p.Status)
		setIfNotEmpty(query, "cursor", p.Cursor)
		if p.Limit > 0 {
			query.Set("limit", strconv.Itoa(p.Limit))
		}
	}
	return s.client.get(ctx, seasonPath(seasonKey, "/holders"), query)
}

// RefundOrder refunds a Season order in full or in part through its payment
// provider. Pass nil to refund what is left.
func (s *SeasonsService) RefundOrder(
	ctx context.Context, seasonKey, orderID string, p *OrderRefundParams,
) (map[string]any, error) {
	body, idempotencyKey := p.request()
	return s.client.postHeaderReplay(ctx,
		seasonPath(seasonKey, "/orders/"+escape(orderID)+"/refund"), body, idempotencyKey)
}

// CancelOrder cancels a Season order without moving money and releases every date.
func (s *SeasonsService) CancelOrder(
	ctx context.Context, seasonKey, orderID string, p OrderCancelParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx,
		seasonPath(seasonKey, "/orders/"+escape(orderID)+"/cancel"), p.body(), p.IdempotencyKey)
}

// CancelOrderDate takes back one date of a Season order and puts its seats back
// on sale. Pass nil to send no body.
func (s *SeasonsService) CancelOrderDate(
	ctx context.Context, seasonKey, orderID, eventKey string, p *SeasonOrderDateCancelParams,
) (map[string]any, error) {
	var body any
	idempotencyKey := ""
	if p != nil {
		body = params("actionId", stringOrNil(p.ActionID))
		idempotencyKey = p.IdempotencyKey
	}
	return s.client.postHeaderReplay(ctx,
		seasonPath(seasonKey, "/orders/"+escape(orderID)+"/dates/"+escape(eventKey)+"/cancel"),
		body, idempotencyKey)
}

// ResendOrderTickets emails a Season order's tickets again. It has no replay
// contract, so it is single-attempt. Pass nil to send no body.
func (s *SeasonsService) ResendOrderTickets(
	ctx context.Context, seasonKey, orderID string, p *OrderResendParams,
) (map[string]any, error) {
	return s.client.post(ctx,
		seasonPath(seasonKey, "/orders/"+escape(orderID)+"/resend"), p.body(), "")
}

// RetrieveHostedRenewals reads renewal links, payments and emails for one page
// of renewal offers, newest first; the answer's nextCursor reads the next page
// and is null on the last. Pass one SeasonOfferPageParams to page (Limit 1-500,
// default 500).
func (s *SeasonsService) RetrieveHostedRenewals(
	ctx context.Context, seasonKey string, options ...SeasonOfferPageParams,
) (map[string]any, error) {
	query, err := offerPageQuery("RetrieveHostedRenewals", options)
	if err != nil {
		return nil, err
	}
	return s.client.get(ctx, seasonPath(seasonKey, "/renewal-hosted"), query)
}

// RotateRenewalOfferLink makes a new renewal link for one holder; the old link
// stops working. The link is shown once, so this is deliberately single-attempt.
func (s *SeasonsService) RotateRenewalOfferLink(
	ctx context.Context, seasonKey, offerID string,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/renewal-offers/"+escape(offerID)+"/link"), nil, "")
}

// UpdateRenewalOfferContact sets the name and email a renewal offer is sent to.
// It is single-attempt.
func (s *SeasonsService) UpdateRenewalOfferContact(
	ctx context.Context, seasonKey, offerID string, p SeasonRenewalContactParams,
) (map[string]any, error) {
	body := nullableFields(map[string]any{},
		fieldRequestValue("email", p.Email),
		fieldRequestValue("name", p.Name),
	)
	return s.client.post(ctx, seasonPath(seasonKey, "/renewal-offers/"+escape(offerID)+"/contact"), body, "")
}

// CreateRenewalNotices emails renewal invitations now and reminders before the
// deadline. It is single-attempt. Pass nil to send no body, which emails every
// open offer. It takes up to 20,000 offer ids; more answers 422
// too_many_offer_ids.
func (s *SeasonsService) CreateRenewalNotices(
	ctx context.Context, seasonKey string, p *SeasonRenewalNoticesParams,
) (map[string]any, error) {
	var body any
	if p != nil {
		body = params("offerIds", seasonSliceOrNil(p.OfferIDs), "batchId", stringOrNil(p.BatchID))
	}
	return s.client.post(ctx, seasonPath(seasonKey, "/renewal-notices"), body, "")
}

// ResendRenewalOffer sends one holder a new renewal invitation. It has no
// replay contract, so it is single-attempt.
func (s *SeasonsService) ResendRenewalOffer(
	ctx context.Context, seasonKey, offerID string,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/renewal-offers/"+escape(offerID)+"/resend"), nil, "")
}

// RetrieveRenewalQuote reads what renewing an offer costs, priced as the
// SeatLayer checkout will charge it. "problem" is null when SeatLayer checkout
// can take the renewal now; otherwise it says why not.
func (s *SeasonsService) RetrieveRenewalQuote(
	ctx context.Context, seasonKey, offerID string,
) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/renewal-offers/"+escape(offerID)+"/quote"), nil)
}

// CreateRenewalIntent records that the holder means to renew, for a renewal
// taken by phone or at the box office, so your own checkout can commit the
// offer. A repeat answers the same offer. It is single-attempt.
func (s *SeasonsService) CreateRenewalIntent(
	ctx context.Context, seasonKey, offerID string,
) (map[string]any, error) {
	return s.client.post(ctx, seasonPath(seasonKey, "/renewal-offers/"+escape(offerID)+"/intent"), nil, "")
}

// CreateRenewalCheckout starts a SeatLayer checkout that renews an offer, with
// no hosted page. Send the buyer to payment.url; paying renews the offer. A
// repeat with the same Idempotency-Key answers the same order.
func (s *SeasonsService) CreateRenewalCheckout(
	ctx context.Context, seasonKey, offerID string, p SeasonRenewalCheckoutParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx,
		seasonPath(seasonKey, "/renewal-offers/"+escape(offerID)+"/checkout"), p.body(), p.IdempotencyKey)
}

// RetrieveSalesReport reads Season money, seats, holders and renewals as totals.
func (s *SeasonsService) RetrieveSalesReport(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/reports/sales"), nil)
}

// RetrieveSeatsReport reads the seats still free per package and per date.
func (s *SeasonsService) RetrieveSeatsReport(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/reports/seats"), nil)
}

// ExportHoldersCSV downloads every Season ticket holder as CSV text with a
// header row, returned unchanged.
func (s *SeasonsService) ExportHoldersCSV(
	ctx context.Context, seasonKey string, p *SeasonHolderExportParams,
) (string, error) {
	query := url.Values{}
	if p != nil {
		setIfNotEmpty(query, "q", p.Q)
		setIfNotEmpty(query, "status", p.Status)
	}
	return s.client.getText(ctx, seasonPath(seasonKey, "/reports/holders.csv"), query, "text/csv")
}

// ExportOrdersCSV downloads every Season order SeatLayer took as CSV text with
// a header row, returned unchanged.
func (s *SeasonsService) ExportOrdersCSV(ctx context.Context, seasonKey string) (string, error) {
	return s.client.getText(ctx, seasonPath(seasonKey, "/reports/orders.csv"), nil, "text/csv")
}

// RetrieveSeatCounts reads Season seats sold per package and per date.
func (s *SeasonsService) RetrieveSeatCounts(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/seat-counts"), nil)
}

// RefundPerformance refunds every SeatLayer order holding a cancelled date, as
// a job; the answer is {"job": ...}. Follow it with RetrieveBulkJob. It is
// retried safely with one Idempotency-Key, which replays the same job.
func (s *SeasonsService) RefundPerformance(
	ctx context.Context, seasonKey, eventKey string, p SeasonPerformanceRefundParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx,
		seasonPath(seasonKey, "/performances/"+escape(eventKey)+"/refunds"),
		params("amount", p.Amount, "reason", stringOrNil(p.Reason)), p.IdempotencyKey)
}

// ReleaseLapsedOffers releases the seats of every lapsed renewal offer, as a
// job; the answer is 202 {"job": ...}. An offer extended before its turn is
// skipped and keeps its seat. Follow it with RetrieveBulkJob. It is retried
// safely with one Idempotency-Key, which replays the same job; an empty
// idempotencyKey generates one.
func (s *SeasonsService) ReleaseLapsedOffers(
	ctx context.Context, seasonKey, idempotencyKey string,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx,
		seasonPath(seasonKey, "/renewal-offers/release-lapsed"), nil, idempotencyKey)
}

// ListBulkJobs lists the Season's bulk jobs, newest first (100 at most).
func (s *SeasonsService) ListBulkJobs(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/jobs"), nil)
}

// RetrieveBulkJob reads one bulk job with its counts and up to 500 failed items.
// Its summary is what the job ended with, empty until it completes: for a
// holder_import job the bring-across counts, for a renewal_run job batchId,
// offered, skipped and failed.
func (s *SeasonsService) RetrieveBulkJob(ctx context.Context, seasonKey, jobID string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/jobs/"+escape(jobID)), nil)
}

// SeasonSeatSelection names seats kept for single tickets, or released: by
// section, category or label.
type SeasonSeatSelection struct {
	SectionIDs   []string `json:"sectionIds,omitempty"`
	CategoryKeys []string `json:"categoryKeys,omitempty"`
	Labels       []string `json:"labels,omitempty"`
}

// SeasonBlockSetAsideParams sets a Season's seats aside on every date.
type SeasonBlockSetAsideParams struct {
	// ExpectedRevision is the Season revision you read; another answers 409
	// revision_mismatch.
	ExpectedRevision int
	// KeepForSingleTickets is left out of the block. Nil keeps nothing back:
	// the block is every seat the packages price.
	KeepForSingleTickets *SeasonSeatSelection
	IdempotencyKey       string
}

// SeasonBlockReleaseScope is what a release covers: All, or one of the lists.
type SeasonBlockReleaseScope struct {
	All          bool     `json:"all,omitempty"`
	SectionIDs   []string `json:"sectionIds,omitempty"`
	CategoryKeys []string `json:"categoryKeys,omitempty"`
	Labels       []string `json:"labels,omitempty"`
}

// SeasonBlockReleaseParams releases season seats to single sale.
type SeasonBlockReleaseParams struct {
	ExpectedRevision int
	Scope            SeasonBlockReleaseScope
	// EventKeys limits the release to these dates. Empty: every date still to come.
	EventKeys []string
	// At is an ISO time to release at. Empty: now.
	At             string
	Reason         string
	IdempotencyKey string
}

// SetAsideBlock sets the Season's seats aside on every date: every seat its
// packages price, minus KeepForSingleTickets. The answer is 202 {"job": ...,
// "block": ...}: a season_block_set_aside job to follow with RetrieveBulkJob.
// On an active Season block mode turns on by itself once every date has the
// seats (season.block.ready); on a draft, Publish turns it on. Season seats
// must be on for the Season (409 season_block_not_enabled otherwise). It is
// retried safely with one Idempotency-Key, which replays the same answer; an
// empty IdempotencyKey generates one.
func (s *SeasonsService) SetAsideBlock(
	ctx context.Context, seasonKey string, p SeasonBlockSetAsideParams,
) (map[string]any, error) {
	body := params("expectedRevision", p.ExpectedRevision)
	if p.KeepForSingleTickets != nil {
		body["keepForSingleTickets"] = p.KeepForSingleTickets
	}
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/block"), body, p.IdempotencyKey)
}

// RetrieveBlock reads the Season's seats set aside on every date: "block" with
// its "mode" ("block" once on, else "per_hold"), "state", "counts" and each
// date's "state".
func (s *SeasonsService) RetrieveBlock(ctx context.Context, seasonKey string) (map[string]any, error) {
	return s.client.get(ctx, seasonPath(seasonKey, "/block"), nil)
}

// ReleaseBlock releases season seats to single sale: every unsold seat
// (Scope.All), or the sections, categories or seats named. The answer is 202
// {"job": ..., "block": ...}: a season_block_release job to follow with
// RetrieveBulkJob. season.block.released is sent once it has run on every
// date. It is retried safely with one Idempotency-Key, which replays the same
// release; an empty IdempotencyKey generates one.
func (s *SeasonsService) ReleaseBlock(
	ctx context.Context, seasonKey string, p SeasonBlockReleaseParams,
) (map[string]any, error) {
	return s.client.postHeaderReplay(ctx, seasonPath(seasonKey, "/block/release"),
		params(
			"expectedRevision", p.ExpectedRevision,
			"scope", p.Scope,
			"eventKeys", sliceOrNil(p.EventKeys),
			"at", stringOrNil(p.At),
			"reason", stringOrNil(p.Reason),
		), p.IdempotencyKey)
}
