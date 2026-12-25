package seatlayer

import (
	"context"
	"errors"
	"testing"
)

func pointer[T any](value T) *T { return &value }

// guestsPricesCases are the calls added in 0.11.0: each one's exact request, as
// its contract describes it, and its replay class.
func guestsPricesCases() []operationCase {
	return []operationCase{
		{group: "client", name: "Me", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Me(ctx)
		}, want: "GET /v1/me"},
		{group: "charts", name: "CreatePanoramaManifestJob", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Charts.CreatePanoramaManifestJob(ctx, "c/1", PanoramaManifestJobCreateParams{
				Text:              "scope,key\n",
				Format:            "csv",
				ExpectedUpdatedAt: 1798848000000,
			})
		}, want: "POST /v1/charts/c%2F1/panorama-manifests",
			body: `{"text":"scope,key\n","format":"csv","expectedUpdatedAt":1798848000000}`},
		{group: "charts", name: "RetrievePanoramaManifestJob", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Charts.RetrievePanoramaManifestJob(ctx, "c/1", "job/1")
		}, want: "GET /v1/charts/c%2F1/panorama-manifests/job%2F1"},
		{group: "events", name: "Copy", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.Copy(ctx, "ev a/1", &EventCopyParams{
				Name:           "New name",
				Slug:           "gala-2",
				StartsAt:       FieldNull[int64](),
				CopyBlocks:     pointer(false),
				CopyChannels:   pointer(true),
				IdempotencyKey: "copy-event-1",
			})
		}, want: "POST /v1/events/ev%20a%2F1/duplicate",
			body: `{"name":"New name","slug":"gala-2","startsAt":null,"copyBlocks":false,` +
				`"copyChannels":true}`,
			replay: true, key: "copy-event-1"},
		{group: "events", name: "End", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.End(ctx, "ev a/1")
		}, want: "POST /v1/events/ev%20a%2F1/end"},
		{group: "events", name: "Unarchive", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.Unarchive(ctx, "ev a/1")
		}, want: "POST /v1/events/ev%20a%2F1/unarchive"},
		{group: "events", name: "RetrievePricing", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.RetrievePricing(ctx, "ev a/1")
		}, want: "GET /v1/events/ev%20a%2F1/pricing"},
		{group: "events", name: "UpdatePricing", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.UpdatePricing(ctx, "ev a/1", EventPricingUpdateParams{
				ExpectedRevision: 7,
				Categories: []EventCategoryPrice{
					{Key: "std", Price: FieldValue[float64](30)},
					{Key: "vip", Price: FieldNull[float64]()},
					{
						Key: "circle",
						Tiers: []EventTierPrice{
							{ID: "adult", Price: 40},
							{ID: "child", Price: 20.5},
						},
					},
				},
			})
		}, want: "PUT /v1/events/ev%20a%2F1/pricing",
			body: `{"expectedRevision":7,"categories":[{"key":"std","price":30},{"key":"vip","price":null},` +
				`{"key":"circle","tiers":[{"id":"adult","price":40},{"id":"child","price":20.5}]}]}`},
		{group: "events", name: "ListSeatPrices", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.ListSeatPrices(ctx, "ev a/1")
		}, want: "GET /v1/events/ev%20a%2F1/seat-prices"},
		{group: "events", name: "UpdateSeatPrices", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.UpdateSeatPrices(ctx, "ev a/1", SeatPricesUpdateParams{
				ExpectedRevision: 7,
				Set: []SeatPriceSet{
					{Labels: []string{"A-1", "A-2"}, Price: pointer[float64](0)},
					{Labels: []string{"B-1"}, Tiers: map[string]float64{"adult": 150}},
				},
				Clear: []string{"C-1"},
			})
		}, want: "PATCH /v1/events/ev%20a%2F1/seat-prices",
			body: `{"expectedRevision":7,"set":[{"labels":["A-1","A-2"],"price":0},{"labels":["B-1"],` +
				`"tiers":{"adult":150}}],"clear":["C-1"]}`},
		{group: "events", name: "DeleteSeatPrices", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.DeleteSeatPrices(ctx, "ev a/1", 7)
		}, want: "DELETE /v1/events/ev%20a%2F1/seat-prices",
			body: `{"expectedRevision":7}`},
		{group: "events", name: "ListGroupDiscounts", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.ListGroupDiscounts(ctx, "ev a/1")
		}, want: "GET /v1/events/ev%20a%2F1/group-discounts"},
		{group: "events", name: "ReplaceGroupDiscounts", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.ReplaceGroupDiscounts(ctx, "ev a/1", []EventGroupDiscountInput{
				{MinTickets: 4, Kind: "percent", Percent: FieldValue(10)},
				{
					ID:          "gd_1",
					MinTickets:  10,
					Kind:        "amount",
					AmountMinor: FieldValue[int64](1000),
					TicketTypes: []EventGroupDiscountTicketType{
						{CategoryKey: "stalls", TierID: FieldNull[string]()},
						{CategoryKey: "circle", TierID: FieldValue("adult")},
					},
					StartsAt: FieldValue[int64](1798848000000),
					EndsAt:   FieldNull[int64](),
				},
			})
		}, want: "PUT /v1/events/ev%20a%2F1/group-discounts",
			body: `{"groupDiscounts":[{"minTickets":4,"kind":"percent","percent":10},{"id":"gd_1",` +
				`"minTickets":10,"kind":"amount","amountMinor":1000,` +
				`"ticketTypes":[{"categoryKey":"stalls","tierId":null},{"categoryKey":"circle",` +
				`"tierId":"adult"}],"startsAt":1798848000000,"endsAt":null}]}`},
		{group: "events", name: "RetrieveGroupBookings", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.RetrieveGroupBookings(ctx, "ev a/1")
		}, want: "GET /v1/events/ev%20a%2F1/group-bookings"},
		{group: "events", name: "UpdateGroupBookings", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.UpdateGroupBookings(ctx, "ev a/1", EventGroupBookingsUpdateParams{
				Enabled:             pointer(true),
				MinSeats:            10,
				MaxSeats:            30,
				FirstPaymentPercent: FieldNull[int](),
				PayByDays:           14,
				MaxUnpaidSeats:      pointer(0),
			})
		}, want: "PUT /v1/events/ev%20a%2F1/group-bookings",
			body: `{"enabled":true,"minSeats":10,"maxSeats":30,"firstPaymentPercent":null,"payByDays":14,` +
				`"maxUnpaidSeats":0}`},
		{group: "events", name: "ListGroups", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.ListGroups(ctx, "ev a/1")
		}, want: "GET /v1/events/ev%20a%2F1/group-bookings/groups"},
		{group: "events", name: "SendGroupLeaderLink", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.SendGroupLeaderLink(ctx, "ev a/1", "grp/1")
		}, want: "POST /v1/events/ev%20a%2F1/group-bookings/groups/grp%2F1/new-link"},
		{group: "events", name: "ListCheckIns", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Events.ListCheckIns(ctx, "ev a/1", &EventCheckInListParams{
				Cursor: "c/1",
				Limit:  10,
			})
		}, want: "GET /v1/events/ev%20a%2F1/check-ins?cursor=c%2F1&limit=10"},
		{group: "inventory", name: "BlockBestAvailable", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Inventory.BlockBestAvailable(ctx, "ev a/1", BlockBestAvailableParams{
				Qty:                       3,
				ReleaseAt:                 1798848000000,
				BlockRef:                  "offer-1",
				CategoryKey:               "stalls",
				ZoneID:                    "zone-1",
				NearLabels:                []string{"A-1"},
				PreferAisle:               true,
				Accessibility:             []string{"step-free"},
				ChannelIDs:                []string{"ch_1"},
				IgnoreChannelRestrictions: true,
				Reason:                    "Reseat",
			})
		}, want: "POST /v1/events/ev%20a%2F1/best-available-block",
			body: `{"qty":3,"releaseAt":1798848000000,"blockRef":"offer-1","categoryKey":"stalls",` +
				`"zoneId":"zone-1","nearLabels":["A-1"],"preferAisle":true,"accessibility":["step-free"],"channelIds":["ch_1"],` +
				`"ignoreChannelRestrictions":true,"reason":"Reseat"}`},
		{group: "inventory", name: "PutUpForResale", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Inventory.PutUpForResale(ctx, "ev a/1", PutUpForResaleParams{
				Objects:   []string{"A-1", "A-2"},
				ListingID: "listing-1",
			})
		}, want: "PUT /v1/events/ev%20a%2F1/actions/put-up-for-resale",
			body: `{"objects":["A-1","A-2"],"listingId":"listing-1"}`},
		{group: "inventory", name: "RemoveFromResale", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Inventory.RemoveFromResale(ctx, "ev a/1", []string{"A-1", "A-2"})
		}, want: "PUT /v1/events/ev%20a%2F1/actions/remove-from-resale",
			body: `{"objects":["A-1","A-2"]}`},
		{group: "inventory", name: "ListResaleListings", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Inventory.ListResaleListings(ctx, "ev a/1")
		}, want: "GET /v1/events/ev%20a%2F1/resale-listings"},
		{group: "inventory", name: "RetrieveResaleSummary", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Inventory.RetrieveResaleSummary(ctx, "ev a/1", 1798848000000)
		}, want: "GET /v1/events/ev%20a%2F1/resale-summary?since=1798848000000"},
		{group: "inventory", name: "ListBookingChanges", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Inventory.ListBookingChanges(ctx, "ev a/1", &BookingChangeListParams{
				After: 41,
				Limit: 10,
			})
		}, want: "GET /v1/events/ev%20a%2F1/booking-changes?after=41&limit=10"},
		{group: "webhooks", name: "RotateSecret", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Webhooks.RotateSecret(ctx, "wh/1")
		}, want: "POST /v1/webhooks/wh%2F1/rotate-secret"},
		{group: "webhooks", name: "ReplayDelivery", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Webhooks.ReplayDelivery(ctx, "wh/1", "del/1")
		}, want: "POST /v1/webhooks/wh%2F1/deliveries/del%2F1/retry"},
		{group: "performance_groups", name: "Update", call: func(ctx context.Context, c *Client) (any, error) {
			return c.PerformanceGroups.Update(ctx, "pg/1", PerformanceGroupUpdateParams{
				ExpectedRevision: 7,
				Name:             "New name",
				ExternalRef:      FieldNull[string](),
				SelectionMode:    "same_seat",
				Audience:         "public",
				SalesState:       "open",
				CheckoutMode:     FieldValue("integrator"),
			})
		}, want: "PATCH /v1/performance-groups/pg%2F1",
			body: `{"expectedRevision":7,"name":"New name","externalRef":null,"selectionMode":"same_seat",` +
				`"audience":"public","salesState":"open","checkoutMode":"integrator"}`},
		{group: "customers", name: "CreateHandoff", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Customers.CreateHandoff(ctx, CustomerHandoffCreateParams{
				Email:      "priya@example.com",
				Name:       "New name",
				MemberID:   "8821",
				ReturnPath: "/spring-gala",
				Host:       "tickets.example.com",
			})
		}, want: "POST /v1/customer-handoffs",
			body: `{"email":"priya@example.com","name":"New name","memberId":"8821",` +
				`"returnPath":"/spring-gala","host":"tickets.example.com"}`},
		{group: "customers", name: "RevokeHandoffs", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Customers.RevokeHandoffs(ctx, CustomerHandoffRevokeParams{
				MemberID: "8821",
				Email:    "priya@example.com",
			})
		}, want: "POST /v1/customer-handoffs/revoke",
			body: `{"memberId":"8821","email":"priya@example.com"}`},
		{group: "guests", name: "Add", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.Add(ctx, "ev a/1", EventGuestsAddParams{
				Guests: []EventGuestInput{
					{
						Name:         "Sarah Mitchell",
						Email:        "sarah@example.com",
						Phone:        FieldValue("+44 20 7946 0000"),
						Group:        FieldValue("Diamond"),
						SeatsAllowed: FieldValue(2),
						Language:     FieldValue("ko"),
						Reference:    FieldValue("CRM-1"),
						Party:        FieldValue("table 4"),
						PartyChooser: true,
						Seats:        []string{"H-14-25"},
						Extra:        map[string]string{"Country": "Korea"},
						Partner:      FieldValue("porg_1"),
						Dates:        FieldValue([]string{"2027-02-01"}),
					},
					{
						Name:  "Alex Kim",
						Email: "alex@example.com",
						Phone: FieldNull[string](),
						Dates: FieldNull[[]string](),
					},
				},
				Send:           "none",
				IdempotencyKey: "add-event-guests-1",
			})
		}, want: "POST /v1/events/ev%20a%2F1/guests",
			body: `{"guests":[{"name":"Sarah Mitchell","email":"sarah@example.com",` +
				`"phone":"+44 20 7946 0000","group":"Diamond","seatsAllowed":2,"language":"ko",` +
				`"reference":"CRM-1","party":"table 4","partyChooser":true,"seats":["H-14-25"],` +
				`"extra":{"Country":"Korea"},"partner":"porg_1","dates":["2027-02-01"]},` +
				`{"name":"Alex Kim","email":"alex@example.com","phone":null,"dates":null}],"send":"none"}`,
			replay: true, key: "add-event-guests-1"},
		{group: "guests", name: "List", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.List(ctx, "ev a/1", &EventGuestListParams{
				Status:       "not_chosen",
				Group:        "Diamond",
				Source:       "api",
				Party:        "pty_1",
				Q:            "sar ah",
				Changed:      true,
				GivenByTeam:  true,
				InParty:      true,
				BackInSource: "pending",
				Partner:      "none",
				DatesChosen:  "some",
				Date:         "2027-02-01",
				Limit:        10,
				Cursor:       "c/1",
			})
		}, want: "GET /v1/events/ev%20a%2F1/guests?" +
			"backInSource=pending&changed=1&cursor=c%2F1&date=2027-02-01&datesChosen=some&" +
			"givenByTeam=1&group=Diamond&inParty=1&limit=10&partner=none&party=pty_1&q=sar+ah&source=api&status=not_chosen"},
		{group: "guests", name: "Retrieve", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.Retrieve(ctx, "ev a/1", "gst/1")
		}, want: "GET /v1/events/ev%20a%2F1/guests/gst%2F1"},
		{group: "guests", name: "Update", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.Update(ctx, "ev a/1", "gst/1", EventGuestUpdateParams{
				Name:         "New name",
				Email:        "priya@example.com",
				Phone:        FieldNull[string](),
				Group:        FieldValue("Diamond"),
				SeatsAllowed: FieldValue(2),
				Language:     FieldNull[string](),
				Extra:        map[string]*string{"Country": nil, "Diet": pointer("vegan")},
				Partner:      FieldNull[string](),
				Dates:        FieldValue([]string{"ev_1"}),
			})
		}, want: "PATCH /v1/events/ev%20a%2F1/guests/gst%2F1",
			body: `{"name":"New name","email":"priya@example.com","phone":null,"group":"Diamond",` +
				`"seatsAllowed":2,"language":null,"extra":{"Country":null,"Diet":"vegan"},"partner":null,` +
				`"dates":["ev_1"]}`},
		{group: "guests", name: "Delete", call: func(ctx context.Context, c *Client) (any, error) {
			return nil, c.Guests.Delete(ctx, "ev a/1", "gst/1")
		}, want: "DELETE /v1/events/ev%20a%2F1/guests/gst%2F1",
			status: 204},
		{group: "guests", name: "RotateLink", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.RotateLink(ctx, "ev a/1", "gst/1")
		}, want: "POST /v1/events/ev%20a%2F1/guests/gst%2F1/link"},
		{group: "guests", name: "Import", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.Import(ctx, "ev a/1", EventGuestsImportParams{
				Rows: []EventGuestInput{
					{
						Name:         "Sarah Mitchell",
						Email:        "sarah@example.com",
						Phone:        FieldValue("+44 20 7946 0000"),
						Group:        FieldValue("Diamond"),
						SeatsAllowed: FieldValue(2),
						Language:     FieldValue("ko"),
						Reference:    FieldValue("CRM-1"),
						Party:        FieldValue("table 4"),
						PartyChooser: true,
						Seats:        []string{"H-14-25"},
						Extra:        map[string]string{"Country": "Korea"},
						Partner:      FieldValue("porg_1"),
						Dates:        FieldValue([]string{"2027-02-01"}),
					},
					{
						Name:  "Alex Kim",
						Email: "alex@example.com",
						Phone: FieldNull[string](),
						Dates: FieldNull[[]string](),
					},
				},
				RemoveMissing:  true,
				Send:           "none",
				DryRun:         true,
				FileName:       "guests.xlsx",
				IdempotencyKey: "import-event-guests-1",
			})
		}, want: "POST /v1/events/ev%20a%2F1/guests/import",
			body: `{"rows":[{"name":"Sarah Mitchell","email":"sarah@example.com",` +
				`"phone":"+44 20 7946 0000","group":"Diamond","seatsAllowed":2,"language":"ko",` +
				`"reference":"CRM-1","party":"table 4","partyChooser":true,"seats":["H-14-25"],` +
				`"extra":{"Country":"Korea"},"partner":"porg_1","dates":["2027-02-01"]},` +
				`{"name":"Alex Kim","email":"alex@example.com","phone":null,"dates":null}],` +
				`"removeMissing":true,"send":"none","dryRun":true,"fileName":"guests.xlsx"}`,
			replay: true, key: "import-event-guests-1"},
		{group: "guests", name: "RetrieveSummary", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.RetrieveSummary(ctx, "ev a/1")
		}, want: "GET /v1/events/ev%20a%2F1/guests/summary"},
		{group: "guests", name: "ExportCSV", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.ExportCSV(ctx, "ev a/1")
		}, want: "GET /v1/events/ev%20a%2F1/guests.csv",
			response: "name,email\n"},
		{group: "guests", name: "RetrieveGroups", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.RetrieveGroups(ctx, "ev a/1")
		}, want: "GET /v1/events/ev%20a%2F1/guest-groups"},
		{group: "guests", name: "ReplaceGroups", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.ReplaceGroups(ctx, "ev a/1", []EventGuestGroupRule{
				{
					Group:     pointer("Diamond"),
					SeatTypes: []string{"vip"},
					SeatsEach: 2,
					OpensAt:   FieldValue[int64](1798848000000),
				},
				{Group: nil, SeatTypes: nil, SeatsEach: 1},
			})
		}, want: "PUT /v1/events/ev%20a%2F1/guest-groups",
			body: `{"groups":[{"group":"Diamond","seatTypes":["vip"],"seatsEach":2,` +
				`"opensAt":1798848000000},{"group":null,"seatTypes":null,"seatsEach":1}]}`},
		{group: "guests", name: "CreateParty", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.CreateParty(ctx, "ev a/1", EventGuestPartyCreateParams{
				GuestIDs:  []string{"gst_1", "gst_2"},
				ChooserID: "gst_1",
			})
		}, want: "POST /v1/events/ev%20a%2F1/parties",
			body: `{"guestIds":["gst_1","gst_2"],"chooserId":"gst_1"}`},
		{group: "guests", name: "UpdateParty", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.UpdateParty(ctx, "ev a/1", "pty/1", "gst_1")
		}, want: "PATCH /v1/events/ev%20a%2F1/parties/pty%2F1",
			body: `{"chooserId":"gst_1"}`},
		{group: "guests", name: "DeleteParty", call: func(ctx context.Context, c *Client) (any, error) {
			return nil, c.Guests.DeleteParty(ctx, "ev a/1", "pty/1")
		}, want: "DELETE /v1/events/ev%20a%2F1/parties/pty%2F1",
			status: 204},
		{group: "guests", name: "DeletePartyMember", call: func(ctx context.Context, c *Client) (any, error) {
			return nil, c.Guests.DeletePartyMember(ctx, "ev a/1", "pty/1", "gst/1")
		}, want: "DELETE /v1/events/ev%20a%2F1/parties/pty%2F1/members/gst%2F1",
			status: 204},
		{group: "guests", name: "SendLinks", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.SendLinks(ctx, "ev a/1", EventGuestTargetParams{
				Filter:         &EventGuestFilter{Status: "not_chosen", Group: "Diamond", Changed: true},
				IdempotencyKey: "send-event-guest-links-1",
			})
		}, want: "POST /v1/events/ev%20a%2F1/guests/send",
			body:   `{"filter":{"status":"not_chosen","group":"Diamond","changed":1}}`,
			replay: true, key: "send-event-guest-links-1"},
		{group: "guests", name: "Remind", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.Remind(ctx, "ev a/1", EventGuestTargetParams{
				Filter:         &EventGuestFilter{Status: "not_chosen", Group: "Diamond", Changed: true},
				IdempotencyKey: "remind-event-guests-1",
			})
		}, want: "POST /v1/events/ev%20a%2F1/guests/reminders",
			body:   `{"filter":{"status":"not_chosen","group":"Diamond","changed":1}}`,
			replay: true, key: "remind-event-guests-1"},
		{group: "guests", name: "ReleaseSeats", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.ReleaseSeats(ctx, "ev a/1", "gst/1")
		}, want: "POST /v1/events/ev%20a%2F1/guests/gst%2F1/release"},
		{group: "guests", name: "ReplaceSeats", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.ReplaceSeats(ctx, "ev a/1", "gst/1", []string{"H-14-25", "H-14-26"})
		}, want: "POST /v1/events/ev%20a%2F1/guests/gst%2F1/move",
			body: `{"seats":["H-14-25","H-14-26"]}`},
		{group: "guests", name: "GiveSeats", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.GiveSeats(ctx, "ev a/1", "gst/1", []string{"H-14-25", "H-14-26"})
		}, want: "POST /v1/events/ev%20a%2F1/guests/gst%2F1/seats",
			body: `{"seats":["H-14-25","H-14-26"]}`},
		{group: "guests", name: "GiveBestSeats", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.GiveBestSeats(ctx, "ev a/1", EventGuestsBestSeatsParams{
				Filter: &EventGuestFilter{Status: "not_chosen", Group: "Diamond", Changed: true},
				Cursor: "c/1",
			})
		}, want: "POST /v1/events/ev%20a%2F1/guests/seat",
			body: `{"filter":{"status":"not_chosen","group":"Diamond","changed":1},"cursor":"c/1"}`},
		{group: "guests", name: "GiveToPartner", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.GiveToPartner(ctx, "ev a/1", EventGuestsPartnerParams{
				GuestIDs:       []string{"gst_1", "gst_2"},
				Partner:        nil,
				DryRun:         true,
				IdempotencyKey: "give-event-guests-to-partner-1",
			})
		}, want: "POST /v1/events/ev%20a%2F1/guests/partner",
			body:   `{"guestIds":["gst_1","gst_2"],"partner":null,"dryRun":true}`,
			replay: true, key: "give-event-guests-to-partner-1"},
		{group: "guests", name: "ListHistory", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.ListHistory(ctx, "ev a/1", "gst/1")
		}, want: "GET /v1/events/ev%20a%2F1/guests/gst%2F1/history"},
		{group: "guests", name: "ListSources", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.ListSources(ctx, "ev a/1")
		}, want: "GET /v1/events/ev%20a%2F1/guest-sources"},
		{group: "guests", name: "CreateSource", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.CreateSource(ctx, "ev a/1", EventGuestSourceCreateParams{
				Kind:  "hook",
				Check: "signature",
			})
		}, want: "POST /v1/events/ev%20a%2F1/guest-sources",
			body: `{"kind":"hook","check":"signature"}`},
		{group: "guests", name: "UpdateSource", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.UpdateSource(ctx, "ev a/1", "src/1", EventGuestSourceUpdateParams{
				State: "paused",
				Check: "signature",
				Mapping: &EventGuestSourceMapping{
					Email:     "answers.email",
					FirstName: "answers.first",
					LastName:  "answers.last",
					Extra:     map[string]string{"Country": "answers.country"},
					Cancel:    &EventGuestSourceCancel{Path: "status", Value: "cancelled"},
				},
			})
		}, want: "PATCH /v1/events/ev%20a%2F1/guest-sources/src%2F1",
			body: `{"state":"paused","check":"signature","mapping":{"email":"answers.email",` +
				`"firstName":"answers.first","lastName":"answers.last",` +
				`"extra":{"Country":"answers.country"},"cancel":{"path":"status","value":"cancelled"}}}`},
		{group: "guests", name: "DeleteSource", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.DeleteSource(ctx, "ev a/1", "src/1")
		}, want: "DELETE /v1/events/ev%20a%2F1/guest-sources/src%2F1"},
		{group: "guests", name: "RetrieveSourceSample", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.RetrieveSourceSample(ctx, "ev a/1", "src/1")
		}, want: "GET /v1/events/ev%20a%2F1/guest-sources/src%2F1/sample"},
		{group: "guests", name: "RotateSourceHook", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.RotateSourceHook(ctx, "ev a/1", "src/1")
		}, want: "POST /v1/events/ev%20a%2F1/guest-sources/src%2F1/rotate-hook"},
		{group: "guests", name: "ListEvents", call: func(ctx context.Context, c *Client) (any, error) {
			return c.Guests.ListEvents(ctx, &GuestEventListParams{
				Event:    "guest.added",
				EventKey: "ev_1",
				Limit:    10,
			})
		}, want: "GET /v1/guest-events?event=guest.added&eventKey=ev_1&limit=10"},
	}
}

func TestGuestsPricesOperationsSendExactRequests(t *testing.T) {
	if got := len(guestsPricesCases()); got != 59 {
		t.Fatalf("operation cases = %d, want 59", got)
	}
	assertExactRequests(t, guestsPricesCases())
}

func TestGuestsPricesOperationsRetryOnlyWhenReplaySafe(t *testing.T) {
	assertRetryOnlyWhenReplaySafe(t, guestsPricesCases())
}

func TestExportGuestsReturnsTheCSVAsText(t *testing.T) {
	client, _ := newTestClient(t, []stub{{status: 200, body: "name,email\nSarah,sarah@example.com\n"}})
	csv, err := client.Guests.ExportCSV(context.Background(), "ev_1")
	if err != nil || csv != "name,email\nSarah,sarah@example.com\n" {
		t.Fatalf("csv = %q, err = %v", csv, err)
	}
}

func TestCopyWithoutParamsSendsNoBody(t *testing.T) {
	client, calls := newTestClient(t, []stub{{status: 201, body: `{}`}})
	if _, err := client.Events.Copy(context.Background(), "ev_1", nil); err != nil {
		t.Fatal(err)
	}
	got := call(t, calls, 0)
	assertJSONBody(t, got.body, "")
	if got.header.Get("Idempotency-Key") == "" {
		t.Fatal("copy sent no Idempotency-Key")
	}
}

// A list that must be sent is sent as [] when it is empty: that is how the last
// discount or group rule is removed.
func TestReplacingWithNothingSendsAnEmptyList(t *testing.T) {
	client, calls := newTestClient(t, []stub{{status: 200, body: `{}`}, {status: 200, body: `{}`}})
	ctx := context.Background()
	_, discounts := client.Events.ReplaceGroupDiscounts(ctx, "ev_1", nil)
	_, groups := client.Guests.ReplaceGroups(ctx, "ev_1", nil)
	if err := errors.Join(discounts, groups); err != nil {
		t.Fatal(err)
	}
	assertJSONBody(t, call(t, calls, 0).body, `{"groupDiscounts":[]}`)
	assertJSONBody(t, call(t, calls, 1).body, `{"groups":[]}`)
}
