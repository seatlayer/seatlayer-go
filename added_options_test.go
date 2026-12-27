package seatlayer

import (
	"context"
	"testing"
)

// addedOptionCases are the options added to existing calls in 0.11.0: each is
// sent as its contract describes.
func addedOptionCases() []operationCase {
	return []operationCase{
		{group: "events", name: "Create", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.Create(ctx, EventCreateParams{
				ChartID:        "c_1",
				SalesCloseAt:   1798848000000,
				AutoEndAt:      1798848000000,
				WhoCanBook:     "guests",
				BookingMode:    "free",
				BuyerCheckout:  "seatlayer",
				IdempotencyKey: "event-1",
			})
		}, want: "POST /v1/events",
			body: `{"chartId":"c_1","salesCloseAt":1798848000000,"autoEndAt":1798848000000,` +
				`"whoCanBook":"guests","bookingMode":"free","buyerCheckout":"seatlayer"}`,
			replay: true, key: "event-1"},
		{group: "events", name: "ReplaceBookingFeeRule", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.ReplaceBookingFeeRule(ctx, "ev_1", 100, &EventBookingFeeRule{
				PercentBp:   pointer(500),
				LowestMinor: pointer[int64](150),
				Types:       []EventBookingFeeType{{CategoryKey: "stalls", TierID: "child", FixedMinor: pointer[int64](0), PercentBp: pointer(0)}},
			})
		}, want: "PUT /v1/events/ev_1/booking-fee",
			body: `{"bookingFeeMinor":100,"bookingFeeRule":{"percentBp":500,"lowestMinor":150,` +
				`"types":[{"categoryKey":"stalls","tierId":"child","fixedMinor":0,"percentBp":0}]}}`},
		{group: "events", name: "CreateDiscountCode", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.CreateDiscountCode(ctx, "ev_1", EventDiscountCodeCreateParams{
				Code:            "EARLY",
				Kind:            "percent",
				Percent:         10,
				TicketTypes:     []EventDiscountCodeTicketType{{CategoryKey: "stalls", TierID: "adult"}},
				MinTickets:      4,
				OncePerCustomer: pointer(true),
			})
		}, want: "POST /v1/events/ev_1/discount-codes",
			body: `{"code":"EARLY","kind":"percent","percent":10,"ticketTypes":[{"categoryKey":"stalls",` +
				`"tierId":"adult"}],"minTickets":4,"oncePerCustomer":true}`},
		{group: "events", name: "UpdateDiscountCode", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.UpdateDiscountCode(ctx, "ev_1", "code_1", EventDiscountCodeUpdateParams{
				TicketTypes:     FieldNull[[]EventDiscountCodeTicketType](),
				MinTickets:      FieldNull[int](),
				OncePerCustomer: pointer(false),
			})
		}, want: "PATCH /v1/events/ev_1/discount-codes/code_1",
			body: `{"ticketTypes":null,"minTickets":null,"oncePerCustomer":false}`},
		{group: "inventory", name: "HoldBestAvailable", safe: true, call: func(ctx context.Context, c *Client) (any, error) {
			return c.Inventory.HoldBestAvailable(ctx, "ev_1", BestAvailableParams{
				Qty:           2,
				NearLabels:    []string{"A-1"},
				PreferAisle:   true,
				Accessibility: []string{"wheelchair"},
			})
		}, want: "POST /v1/events/ev_1/best-available",
			body: `{"qty":2,"nearLabels":["A-1"],"preferAisle":true,"accessibility":["wheelchair"]}`},
		{group: "inventory", name: "BookBestAvailable", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Inventory.BookBestAvailable(ctx, "ev_1", BestAvailableParams{
				Qty:           2,
				BookingRef:    "order-1",
				NearLabels:    []string{"A-1"},
				PreferAisle:   true,
				Accessibility: []string{"wheelchair"},
			})
		}, want: "POST /v1/events/ev_1/best-available-book",
			body: `{"qty":2,"bookingRef":"order-1","nearLabels":["A-1"],"preferAisle":true,"accessibility":["wheelchair"]}`},
		{group: "inventory", name: "Book", safe: true, call: func(ctx context.Context, c *Client) (any, error) {
			return c.Inventory.Book(ctx, "ev_1", BookParams{
				Labels:     []string{"A-1", "A-2"},
				BookingRef: "order-1",
				BlockRef:   "offer-1",
			})
		}, want: "POST /v1/events/ev_1/book",
			body: `{"labels":["A-1","A-2"],"bookingRef":"order-1","blockRef":"offer-1"}`},
		{group: "inventory", name: "BlockWithReason", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Inventory.BlockWithReason(ctx, "ev_1", []string{"A-1"}, "House seats")
		}, want: "POST /v1/events/ev_1/block",
			body: `{"labels":["A-1"],"reason":"House seats"}`},
		{group: "inventory", name: "ListBookings", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Inventory.ListBookings(ctx, "ev_1", BookingListParams{
				Channel: "public",
				From:    1798848000000,
				To:      1798848000001,
			})
		}, want: "GET /v1/events/ev_1/bookings?channel=public&from=1798848000000&to=1798848000001"},
		{group: "channels", name: "UpdateChannel", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Channels.UpdateChannel(ctx, "ev_1", "ch_1", ChannelUpdateParams{
				PriceOverrides:         []ChannelPriceOverride{{CategoryKey: "stalls", Price: 25}},
				ExpectedPricingVersion: pointer(3),
				SalesEndAt:             FieldNull[int64](),
			})
		}, want: "PATCH /v1/events/ev_1/channels/ch_1",
			body: `{"priceOverrides":[{"categoryKey":"stalls","tierId":null,"price":25}],` +
				`"expectedPricingVersion":3,"salesEndAt":null}`},
		{group: "sessions", name: "CreateDesignerSession", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Sessions.CreateDesignerSession(ctx, DesignerSessionParams{
				WorkspaceID:   "ws_1",
				ChartID:       "c_1",
				AllowedOrigin: "https://app.example",
				Locale:        "de",
			})
		}, want: "POST /v1/designer/sessions",
			body: `{"workspaceId":"ws_1","chartId":"c_1","allowedOrigin":"https://app.example","locale":"de"}`},
		{group: "webhooks", name: "SendTest", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Webhooks.SendTest(ctx, "wh/1")
		}, want: "POST /v1/webhooks/wh%2F1/verify"},
		{group: "performanceGroups", name: "Create", call: func(ctx context.Context, c *Client) (any, error) {
			return c.PerformanceGroups.Create(ctx, PerformanceGroupCreateParams{
				Name:           "Run",
				EventKeys:      []string{"ev_1", "ev_2"},
				InclusionMode:  "flexible_dates",
				SelectionMode:  "per_performance",
				Audience:       "public",
				CheckoutMode:   FieldValue("seatlayer"),
				IdempotencyKey: "run-1",
			})
		}, want: "POST /v1/performance-groups",
			body: `{"name":"Run","eventKeys":["ev_1","ev_2"],"inclusionMode":"flexible_dates",` +
				`"selectionMode":"per_performance","audience":"public","checkoutMode":"seatlayer"}`,
			replay: true, key: "run-1"},
		{group: "seasons", name: "Validate", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Seasons.Validate(ctx, SeasonSelectionParams{
				EventKeys:   []string{"ev_1", "ev_2"},
				WorkspaceID: "ws_1",
			})
		}, want: "POST /v1/seasons/validate",
			body: `{"eventKeys":["ev_1","ev_2"],"workspaceId":"ws_1"}`},
		{group: "seasons", name: "Create", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Seasons.Create(ctx, SeasonCreateParams{
				Name:           "2027",
				EventKeys:      []string{"ev_1", "ev_2"},
				WorkspaceID:    "ws_1",
				IdempotencyKey: "season-1",
			})
		}, want: "POST /v1/seasons",
			body:   `{"name":"2027","eventKeys":["ev_1","ev_2"],"workspaceId":"ws_1"}`,
			replay: true, key: "season-1"},
		{group: "seasons", name: "Update", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Seasons.Update(ctx, "se_1", SeasonUpdateParams{
				ExpectedRevision: 2,
				SingleTicketsAt:  FieldValue("2027-03-01T18:00:00+01:00"),
				IdempotencyKey:   "season-2",
			})
		}, want: "PATCH /v1/seasons/se_1",
			body:   `{"expectedRevision":2,"singleTicketsAt":"2027-03-01T18:00:00+01:00"}`,
			replay: true, key: "season-2"},
		{group: "seasons", name: "CreateBuyerAccessSession", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Seasons.CreateBuyerAccessSession(ctx, "se_1", SeasonBuyerAccessSessionParams{
				AllowedOrigin:    "https://app.example",
				IncludePublic:    true,
				PlanActivationID: "pa_1",
				Purpose:          "rehearsal",
				BuyerEmail:       FieldValue("sarah@example.com"),
				BuyerName:        FieldNull[string](),
				ChannelIDs:       []string{"chn_1"},
			})
		}, want: "POST /v1/seasons/se_1/buyer-access-sessions",
			body: `{"channelIds":["chn_1"],"allowedOrigin":"https://app.example","includePublic":true,"planActivationId":"pa_1",` +
				`"purpose":"rehearsal","buyerEmail":"sarah@example.com","buyerName":null}`},
		{group: "seasons", name: "CreateAmendment", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Seasons.CreateAmendment(ctx, "se_1", SeasonAmendmentParams{
				EventKey:         "ev_1",
				Kind:             "reschedule",
				StartsAt:         1798848000000,
				PlanActivationID: "pa_1",
				NotifyCustomers:  pointer(true),
				IdempotencyKey:   "amend-1",
			})
		}, want: "POST /v1/seasons/se_1/amendments",
			body: `{"eventKey":"ev_1","kind":"reschedule","startsAt":1798848000000,"planActivationId":"pa_1",` +
				`"notifyCustomers":true}`,
			replay: true, key: "amend-1"},
		{group: "seasons", name: "CreateHolderImportFromSeason", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Seasons.CreateHolderImportFromSeason(ctx, "se_1", SeasonHolderImportFromSeasonParams{
				SourceSeasonID:            "se_0",
				SuccessorPlanActivationID: "pa_1",
				PackageMap:                map[string]string{"pa_0": "pa_1"},
				IdempotencyKey:            "import-1",
			})
		}, want: "POST /v1/seasons/se_1/imports/from-season",
			body:   `{"sourceSeasonId":"se_0","successorPlanActivationId":"pa_1","packageMap":{"pa_0":"pa_1"}}`,
			replay: true, key: "import-1"},
		{group: "seasons", name: "CreatePerformances", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Seasons.CreatePerformances(ctx, "se_1", SeasonPerformancesCreateParams{
				TitlePattern:     "Match {n}",
				Timezone:         "Europe/London",
				Repeat:           "dates",
				Dates:            []int64{1798848000000},
				AttachToPlanKeys: []string{"plan_1"},
				NotifyCustomers:  pointer(true),
				IdempotencyKey:   "dates-1",
			})
		}, want: "POST /v1/seasons/se_1/performances",
			body: `{"titlePattern":"Match {n}","timezone":"Europe/London","repeat":"dates",` +
				`"dates":[1798848000000],"attachToPlanKeys":["plan_1"],"notifyCustomers":true}`,
			replay: true, key: "dates-1"},
		{group: "seasons", name: "AttachPlanPerformance", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Seasons.AttachPlanPerformance(ctx, "se_1", "plan_1", "ev_1", "attach-1", SeasonPlanPerformanceOptions{NotifyCustomers: pointer(true)})
		}, want: "POST /v1/seasons/se_1/plans/plan_1/performances",
			body:   `{"eventKey":"ev_1","notifyCustomers":true}`,
			replay: true, key: "attach-1"},
		{group: "seasons", name: "DeletePlanPerformance", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Seasons.DeletePlanPerformance(ctx, "se_1", "plan_1", "ev_1", "detach-1", SeasonPlanPerformanceOptions{NotifyCustomers: pointer(true)})
		}, want: "DELETE /v1/seasons/se_1/plans/plan_1/performances/ev_1?notifyCustomers=true",
			replay: true, key: "detach-1"},
		{group: "seasons", name: "ListOccurrences", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Seasons.ListOccurrences(ctx, "se_1", "pa_1")
		}, want: "GET /v1/seasons/se_1/occurrences?planActivationId=pa_1"},
		{group: "seasons", name: "ListOutbox", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Seasons.ListOutbox(ctx, "se_1", SeasonOutboxListParams{State: "undelivered", Cursor: "c1"})
		}, want: "GET /v1/seasons/se_1/outbox?cursor=c1&state=undelivered"},
		{group: "orders", name: "List", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Orders.List(ctx, &OrderListParams{Email: "sarah@example.com", Number: "78541876"})
		}, want: "GET /v1/orders?email=sarah%40example.com&number=78541876"},
		{group: "eventSeries", name: "Update", call: func(ctx context.Context, c *Client) (any, error) {
			return c.EventSeries.Update(ctx, "ev_1", EventSeriesUpdateParams{
				SalesOpenAt:    FieldValue[int64](1798848000000),
				Website:        "on",
				IdempotencyKey: "series-1",
			})
		}, want: "PATCH /v1/event-series/ev_1",
			body:   `{"salesOpenAt":1798848000000,"website":"on"}`,
			replay: true, key: "series-1"},
		{group: "client", name: "ReadyDeep", call: func(ctx context.Context, c *Client) (any, error) {
			return c.ReadyDeep(ctx)
		}, want: "GET /health/ready?deep=1"},
	}
}

func TestAddedOptionsSendExactRequests(t *testing.T) {
	assertExactRequests(t, addedOptionCases())
}

func TestAddedOptionsKeepTheirRetryRule(t *testing.T) {
	assertRetryOnlyWhenReplaySafe(t, addedOptionCases())
}

func TestAddedOptionsLeftOutAreNotSent(t *testing.T) {
	ctx := context.Background()
	client, calls := newTestClient(t, []stub{
		{status: 200, body: `{}`}, {status: 200, body: `{}`}, {status: 200, body: `{}`},
		{status: 200, body: `{}`}, {status: 200, body: `{}`}, {status: 200, body: `{}`},
	})
	_, _ = client.Events.Create(ctx, EventCreateParams{ChartID: "c_1"})
	_, _ = client.Events.ReplaceBookingFeeRule(ctx, "ev_1", 150, nil)
	_, _ = client.Inventory.Block(ctx, "ev_1", []string{"A-1"})
	_, _ = client.Channels.UpdateChannel(ctx, "ev_1", "ch_1", ChannelUpdateParams{Name: "Members"})
	_, _ = client.Channels.UpdateChannel(ctx, "ev_1", "ch_1", ChannelUpdateParams{
		PriceOverrides: []ChannelPriceOverride{}, ExpectedPricingVersion: pointer(0),
	})
	_, _ = client.Seasons.DeletePlanPerformance(ctx, "se_1", "plan_1", "ev_1", "")
	for i, want := range []string{
		`{"chartId":"c_1"}`,
		`{"bookingFeeMinor":150,"bookingFeeRule":null}`,
		`{"labels":["A-1"]}`,
		`{"name":"Members"}`,
		`{"priceOverrides":[],"expectedPricingVersion":0}`,
	} {
		assertJSONBody(t, call(t, calls, i).body, want)
	}
	if got := call(t, calls, 5).query; got != "" {
		t.Fatalf("query = %q, want none", got)
	}
}
