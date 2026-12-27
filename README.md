# SeatLayer Go SDK: seat booking, reserved seating and season ticket API

[![CI](https://github.com/seatlayer/seatlayer-go/actions/workflows/ci.yml/badge.svg)](https://github.com/seatlayer/seatlayer-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/seatlayer/seatlayer-go.svg)](https://pkg.go.dev/github.com/seatlayer/seatlayer-go)
[![License: MIT](https://img.shields.io/badge/license-MIT-111827.svg)](LICENSE)

SeatLayer's official Go module books reserved seats from a plain net/http handler: every call takes
a `context.Context`, errors are values you match with `errors.As`, and long lists come back as
range-over-func iterators. It covers holds, bookings, box office sales, season tickets and webhook
verification with the standard library only, on Go 1.23 and newer.

## What SeatLayer is

SeatLayer is reserved-seat ticketing and seating software: organizers sell with hosted checkout,
a box office, door check-in and season tickets, and platforms add the same seat maps, with 3D
seat views, through the SeatLayer SDK and API. One chart drives the 2D map, the 3D venue and the
view from each seat (3D for venues up to 60,000 seats; the 2D map benchmarked at 200,000 seats).

[Website](https://seatlayer.io/) · [For developers](https://seatlayer.io/developers/) ·
[Season tickets](https://seatlayer.io/season-tickets/) · [Pricing](https://seatlayer.io/pricing/) ·
[Live demo](https://seatlayer.io/demo/)

[SeatLayer module on pkg.go.dev](https://pkg.go.dev/github.com/seatlayer/seatlayer-go) ·
[Go server SDK guide](https://docs.seatlayer.io/server-sdk/go/) ·
[SeatLayer developer platform](https://seatlayer.io/developers/) ·
[SeatLayer JavaScript seat map SDK](https://www.npmjs.com/package/@seatlayer/js) ·
[Server API reference](https://docs.seatlayer.io/server-api/events/)

> **Server-side only.** This package authenticates with your secret key. Never embed it in
> anything a ticket buyer can reach. Browser surfaces get short-lived, origin-bound tokens that
> you mint here.

**How it works:** the buyer picks and holds seats in your website or app with your public key. Your server then reads the hold, takes the payment through your own provider, and books the seats with this SDK and your secret key.

**Start here:** [Quickstart](https://docs.seatlayer.io/start/quickstart/) · [Holds and checkout](https://docs.seatlayer.io/buyer-sdk/holds-and-checkout/) · [Go server SDK guide](https://docs.seatlayer.io/server-sdk/go/) · [SDK catalog](https://docs.seatlayer.io/sdk-catalog.json) · [Pricing](https://seatlayer.io/pricing/): 100 sold seats free every month, then 10¢ down to 5¢ per sold seat. No subscription, and purchased credits never expire. Test mode is free.

## Install the Go seat booking SDK

```bash
go get github.com/seatlayer/seatlayer-go@v1.0.0
```

The module resolves straight from this repository through the Go module proxy, so there is no
registry account to create; the API reference is published on
[pkg.go.dev](https://pkg.go.dev/github.com/seatlayer/seatlayer-go). Requires Go 1.23 or newer (for range-over-func iterators). **No dependencies**: standard library
only.

### Versions

From 1.0.0 on, a 1.x update can add calls, options and answer fields, but it never removes or
renames one, so your code keeps working. An update may drop a Go version that its makers no longer
support.

**Coming from 0.x?** Run `go get github.com/seatlayer/seatlayer-go@v1.0.0`. The import path stays
the same. The [changelog](https://github.com/seatlayer/seatlayer-go/blob/main/CHANGELOG.md) says
what to check in your code.

## Quick start

```go
import (
    "context"
    "os"

    "github.com/seatlayer/seatlayer-go"
)

client, err := seatlayer.New(os.Getenv("SEATLAYER_SECRET_KEY"))
if err != nil {
    return err
}
ctx := context.Background()

// 1. Materialize a published catalog template as the organiser's draft chart.
// Replace this placeholder with a template id from your catalog.
chart, err := client.Templates.InstantiateTemplate(ctx, "your-published-template")
if err != nil {
    return err
}
chartID := chart["meta"].(map[string]any)["id"].(string)
if _, err := client.Charts.Publish(ctx, chartID); err != nil {
    return err
}

// 2. Create an event on it.
event, err := client.Events.Create(ctx, seatlayer.EventCreateParams{
    ChartID: chartID,
    Name:    "Spring Gala",
    Currency: "EUR",  // leave empty to inherit the workspace currency
    Region:  seatlayer.RegionWesternEurope, // India: RegionAsiaPacific
})
if err != nil {
    return err
}
eventKey := event["meta"].(map[string]any)["key"].(string)

// 3. Sell four seats over the phone.
held, err := client.Inventory.HoldBestAvailable(ctx, eventKey, seatlayer.BestAvailableParams{Qty: 4})
if err != nil {
    return err
}
// … take payment against held["items"], which carry authoritative prices …
_, err = client.Inventory.Book(ctx, eventKey, seatlayer.BookParams{
    HoldID:     held["holdId"].(string),
    BookingRef: "order-8842",
})
```

## Event hosting region

Set `EventCreateParams.Region` based on the **event venue**, not your API server or office. It
controls the initial placement of the Event's live inventory; an existing Event
cannot be moved later. Leave it empty to inherit the workspace default (`western-europe` for new accounts).
Set the default through `WorkspaceCreateParams.DefaultRegion` or
`UpdateWithParams(..., WorkspaceUpdateParams{DefaultRegion: ...})`; updates affect only future Events.

- `western-europe`, `eastern-europe`, `north-america-east`, `north-america-west`, `south-america`
- `asia-pacific`, `northeast-asia`, `southeast-asia`, `oceania`, `africa`, `middle-east`

The hint is best effort, not a data-residency guarantee. See the
[full Event region guide](https://docs.seatlayer.io/server-api/event-regions/).

For nullable event-create fields, ordinary scalar fields cover the common value-or-omit case. Use
the `Nullable` overlay when the wire call must contain an explicit JSON null, for example
`Nullable: seatlayer.EventCreateNullableFields{Venue: seatlayer.FieldNull[string]()}`.

Every method takes a `context.Context`. Cancelling it stops retries immediately rather than being
treated as a transient fault to back off through.

## Season tickets (Fixed Renewable Seasons)

`client.Seasons` has all 104 season operations: seasons and their packages, dates and package prices
(per price type, with the `SeasonPriceType…` constants), sales windows, checkout tests, buyer
sessions and booking, holder imports and the holder list, season orders, renewals (offers, quotes,
intents, checkouts and hosted renewal links), date changes and cancellations, season seats, bulk
refunds with their jobs, sales and seat reports, CSV exports, audit and support export. The bulk
refund of a cancelled date is `RefundPerformance`, the release of lapsed offers is
`ReleaseLapsedOffers`, and their jobs are read with `ListBulkJobs` and `RetrieveBulkJob`. Above 100
contracts `CreateRenewalOffers` answers `202` with a `renewal_run` job and its `batchId`, and above
100 holders `CreateHolderImportFromSeason` answers `202` with a `holder_import` job; follow either
with `RetrieveBulkJob`. `ListRenewalOffers` and `RetrieveHostedRenewals` read one page at a time:
pass `SeasonOfferPageParams{Cursor: nextCursor}`. `ExportHoldersCSV` and `ExportOrdersCSV` return
the CSV text unchanged; `DeletePlan` answers `204` and returns only an error.

Before you open sales, run one test hold, booking and cancellation with their
webhooks, then call `client.Seasons.ValidateBuyerRehearsal(ctx, seasonKey)`. It
finds those test records itself, so it takes no body. With your own checkout, until a test like this or a checkout test has passed, opening sales answers with a `checkout_test_missing`
warning. A season hold lists each date's seat, category and quantity but no price:
when you run your own checkout, you set the package price and take the payment,
and you issue the tickets.

```go
checked, err := client.Seasons.Validate(ctx, seatlayer.SeasonSelectionParams{
    SourcePerformanceGroupKeys: []string{"pg_subscription_run"},
})
created, err := client.Seasons.Create(ctx, seatlayer.SeasonCreateParams{
    Name: "2027 subscription",
    SourcePerformanceGroupKeys: []string{"pg_subscription_run"},
    IdempotencyKey: "season-create-2027",
})
```

A `202` answer means the work was accepted and is still running: keep the returned
operation id and poll `RetrieveLifecycle` until it finishes. Bookings,
cancellations and renewal commits are sent once by the SDK, so
give each one your own stable id; sending the same id again is safe. A buyer session is sent once too, and repeating it is not safe: if its answer is lost, revoke
what was created and create one new session.

When SeatLayer takes the Season's payments, renew a holder with no hosted page: read the price,
start a checkout, and send the holder to `payment.url`. For a renewal taken by phone or at the box
office, `CreateRenewalIntent` records the holder's intent before you commit the offer. A decline
can carry the holder's reason.

```go
quote, err := client.Seasons.RetrieveRenewalQuote(ctx, seasonKey, offerID)
if err != nil {
    return err
}
if quote["problem"] == nil {
    started, err := client.Seasons.CreateRenewalCheckout(ctx, seasonKey, offerID,
        seatlayer.SeasonRenewalCheckoutParams{
            ReturnURL:      "https://tickets.yourclub.example/renewed",
            IdempotencyKey: "renew-" + offerID,
        })
    if err != nil {
        return err
    }
    redirect(started["payment"].(map[string]any)["url"].(string))
}

// For one holder's offer:
_, err = client.Holders.DeclineRenewalOffer(ctx, "holder_123", offerID,
    &seatlayer.SeasonRenewalDeclineParams{Reason: "Moving away"})
```

### Season seats

Season seats are the seats a season sets aside on every date before its sales open. A season
buyer's hold then doesn't have to ask each date, and single-ticket buyers see those seats as
unavailable. They are off for every season until you set `InventoryMode` to
`seatlayer.SeasonInventoryModeBlock` on `Create` or `Update`. The season needs one package, and its
sales must not have opened. Turning them on keeps the season's revision.

```go
_, err := client.Seasons.Update(ctx, seasonKey, seatlayer.SeasonUpdateParams{
    ExpectedRevision: revision, InventoryMode: seatlayer.SeasonInventoryModeBlock,
})
answer, err := client.Seasons.SetAsideBlock(ctx, seasonKey, seatlayer.SeasonBlockSetAsideParams{
    ExpectedRevision:     revision,
    KeepForSingleTickets: &seatlayer.SeasonSeatSelection{SectionIDs: []string{"sec_family"}},
})
job := answer["job"].(map[string]any)
for job["state"] == "planning" || job["state"] == "running" {
    time.Sleep(2 * time.Second)
    read, err := client.Seasons.RetrieveBulkJob(ctx, seasonKey, job["jobId"].(string))
    if err != nil {
        return err
    }
    job = read["job"].(map[string]any)
}
block, err := client.Seasons.RetrieveBlock(ctx, seasonKey)
rev := int(block["block"].(map[string]any)["revision"].(float64))

// Release unsold season seats to single sale. Leave At empty to release now.
_, err = client.Seasons.ReleaseBlock(ctx, seasonKey, seatlayer.SeasonBlockReleaseParams{
    ExpectedRevision: rev,
    Scope:            seatlayer.SeasonBlockReleaseScope{All: true},
    At:               "2026-12-01T09:00:00Z",
})
```

- On an active season, block mode turns on by itself once every date has the seats, and
  `WebhookEventSeasonBlockReady` (`season.block.ready`) is sent once. On a draft, `Publish` turns
  it on. `WebhookEventSeasonBlockReleased` (`season.block.released`) is sent once a release has run.
- In block mode, a date cancel (`CreateAmendment`, kind `cancel`) or `MarkPerformancePast` first
  takes the date off every season seat. Until that finishes the answer is a `202`: check it with
  `seatlayer.IsSeasonDateLeavePending(answer)`, then send the same request again after `Retry-After`.
- Refusals come through `*APIError` and its typed wrappers with `Code`, and nothing changes. For
  example `409 season_block_packages` (more than one package), `409 season_block_on_sale` (sales
  have opened), or `409 block_not_ready` from `OpenSales` before block mode is on.
- A partner's seat on a date (one a sales channel sells there) stays out of the block. It is
  listed in the block's `notFreeOnEveryDate` with reason `channel`.

The [Season seats docs](https://docs.seatlayer.io/server-api/seasons/#season-seats) list every refusal.

## Test vs live

Keys carry their own mode. `sk_test_…` keys can only touch test-mode events and `sk_live_…` only
live ones; crossing them returns `403 mode_mismatch`.

```go
client, err := seatlayer.New(os.Getenv("SEATLAYER_SECRET_KEY"))
if err != nil {
    return err
}
if os.Getenv("ENV") == "production" && client.Mode() != "live" {
    return errors.New("refusing to boot production against test-mode seating data")
}
```

A publishable `pk_` key is rejected by `New` with a message naming the mistake, rather than
failing as a `401` three round-trips later.

## Book reserved seats from Go

**Buyer picks seats in the browser.** Your frontend holds them; your backend confirms the price and
books. Never price from what the browser sent you: `RetrieveHold` is authoritative.

```go
import "errors"

hold, err := client.Inventory.RetrieveHold(ctx, eventKey, holdID)
if err != nil {
    return err
}
if len(hold.Items) == 0 {
    return errors.New("hold has no items")
}
currency := hold.Items[0].Currency
total := 0.0
for _, item := range hold.Items {
    if item.Currency != currency {
        return errors.New("a hold must use one currency")
    }
    quantity := 1
    if item.Quantity != nil {
        quantity = *item.Quantity
    }
    total += item.UnitPrice * float64(quantity)
}
// … charge `total` in `currency` …
_, err = client.Inventory.Book(ctx, eventKey, seatlayer.BookParams{
    HoldID: holdID, BookingRef: charge.ID,
})
```

**Your backend picks the seats.** Phone orders, box office, comps.

```go
// Payment already taken: book outright, so nothing is stranded if a second call fails.
_, err := client.Inventory.BookBestAvailable(ctx, eventKey, seatlayer.BestAvailableParams{
    Qty: 2, BookingRef: "phone-1183",
})

// Or name the seats yourself.
_, err = client.Inventory.BoxOfficeBook(ctx, eventKey, []string{"A-1", "A-2"}, "comp-14")
```

## Guest lists and prices

Put named guests on an event and give each one a personal link to choose their seats.
`client.Guests` adds them one by one, from a file or from a tool that sends you rows, gives them
seats, and tells you what changed. The event says who may book: `guests` (only the people on its
list) or `both` (guests choose first, then everyone), with SeatLayer checkout or free bookings.

```go
created, err := client.Events.Create(ctx, seatlayer.EventCreateParams{
    ChartID:     chartID,
    Name:        "Members evening",
    BookingMode: "free",
    WhoCanBook:  "guests",
})
if err != nil {
    return err
}
eventKey := created["meta"].(map[string]any)["key"].(string)

_, err = client.Guests.Add(ctx, eventKey, seatlayer.EventGuestsAddParams{
    Guests: []seatlayer.EventGuestInput{
        {Name: "Sarah", Email: "sarah@example.com", SeatsAllowed: seatlayer.FieldValue(2)},
    },
    Send: "email", // SeatLayer emails each new guest their link
})

chosen, err := client.Guests.List(ctx, eventKey, &seatlayer.EventGuestListParams{Status: "chosen"})
```

Change what an event's tickets cost, or give single seats their own price. The revision you last
read stops two writers overwriting each other.

```go
pricing, err := client.Events.RetrievePricing(ctx, eventKey)
if err != nil {
    return err
}
_, err = client.Events.UpdatePricing(ctx, eventKey, seatlayer.EventPricingUpdateParams{
    ExpectedRevision: int(pricing["revision"].(float64)),
    Categories: []seatlayer.EventCategoryPrice{ // every category, once
        {Key: "stalls", Price: seatlayer.FieldValue(45.0)},
        {Key: "balcony", Price: seatlayer.FieldValue(30.0)},
    },
})
```

`client.Events` also has group discounts (`ReplaceGroupDiscounts`), group bookings
(`UpdateGroupBookings`), and the tickets scanned at the door (`ListCheckIns`).
`Inventory.ListBookingChanges` lists each new booking and cancellation once, and
`Inventory.PutUpForResale` puts a booked seat back on the market. `Customers.CreateHandoff` signs
your own members in to their SeatLayer pages.

## Private and partner sales

Channels reserve inventory for a partner, member group, presale, or other private allocation. A
buyer access session is short-lived and origin-bound, so the browser receives only the allocation
it is allowed to sell; your secret key remains on your server.

```go
_, err := client.Channels.CreateChannel(ctx, eventKey, seatlayer.ChannelCreateParams{
	Name:         "Venue members",
	AccessIntent: "private",
})

_, err = client.Channels.UpdateAssignments(ctx, eventKey, seatlayer.ChannelAssignmentParams{
	Labels:            []string{"A-1", "A-2"},
	AssignmentVersion: 1,
	TargetChannelID:   "ch_members",
})

access, err := client.Channels.CreateBuyerAccessSession(ctx, eventKey,
	seatlayer.BuyerAccessSessionParams{
		ChannelIDs:    []string{"ch_members"},
		IncludePublic: false,
		AllowedOrigin: "https://members.example",
		MaxQuantity:   2,
	})
```

Pass the returned token to the buyer SDK. Trusted backend sale params accept `ChannelIDs`, an
explicit privileged `IgnoreChannelRestrictions` flag, and an audit `Reason`.

## Listing and pagination

`List` returns one `Page` plus a cursor. `All` is a range-over-func iterator that pages as you
consume it. It is deliberately not a slice, because the point of paginating is to *not* hold an
unbounded result set in memory.

```go
// One page, your own paging.
page, err := client.Events.List(ctx, &seatlayer.EventListParams{Limit: 50})
page.Items
page.NextCursor   // "" once exhausted

// Or let the SDK walk it.
for event, err := range client.Events.All(ctx, nil) {
    if err != nil {
        return err
    }
    sync(event)
}
```

The error rides alongside each item so a failed page reaches you. An iterator that silently ended
on error would look identical to a list that finished.

Listing events includes live availability counts by default, which costs the server one round-trip
**per event**. `All` drops them automatically, since walking a whole catalogue is exactly when you don't
want that, and you can control it explicitly:

```go
client.Events.List(ctx, &seatlayer.EventListParams{Limit: 50, NoCounts: true})
```

Set `SeriesKey` to list only the dates of one event series.

## Keeping a hold alive

When an order takes longer than the checkout window (an invoice, a phone sale), extend rather than
release and re-hold. Releasing first hands the seats to whoever is racing for them in between.

```go
_, err := client.Inventory.ExtendHold(ctx, eventKey, holdID, 10*60*1000)

var conflict *seatlayer.ConflictError
if errors.As(err, &conflict) {
    // Gone, expired, or at its renewal cap: the buyer has to re-pick.
}
```

## Embedding the control room

Your secret key never reaches a browser. Mint a scoped token instead.

```go
session, err := client.Sessions.CreateManageSession(ctx, eventKey, seatlayer.ManageSessionParams{
    AllowedOrigin:    "https://box-office.yourplatform.com",
    Capabilities:     []seatlayer.ManageCapability{
        seatlayer.CapabilityView,
        seatlayer.CapabilityBlock,
    },
    ExpiresInSeconds: 3600,
})
```

`Capabilities` is **required** by this SDK even though the raw API safely defaults an omitted list
to view-only (`event:view`). Keeping the field required makes browser authority visible at every
call site. Grant the smallest set the page needs. `event:cancel` puts a booking back on sale; it
does not refund anyone. These six constants (`CapabilityOrdersRead`, `CapabilityRefund`,
`CapabilityTicketsSend`, `CapabilityDoorView`, `CapabilityDoorCheckin`, `CapabilityBoxOffice`)
cover events sold through SeatLayer's checkout: their orders, refunds, ticket sending, door
check-in and box office.

Designer minting returns a `DesignerSessionEnvelope`; the token and the effective safe-mode and
feature policy live under `result.Session`. Pass `SafeModeOptions` only with `Mode: "safe"`.
Name the workspace and the chart by SeatLayer's ids, or by your own with `Workspace` and `Chart`
(`&seatlayer.DesignerOwnID{ExternalRef: "club_42"}`): the first call with a new id makes them.

## Webhooks

Webhook methods expose the wire envelopes directly: `List` returns `WebhookList.Subs`, `Create`
returns `WebhookCreateEnvelope` with the show-once `Secret`, and `Update` returns
`WebhookEnvelope.Sub`. Use the `WebhookEvent…` constants for the event names this version
knows (a newer name works too, as a string) and `WebhookDeliveryListParams` for `limit`, `status`, and `before` filters.

Verify every delivery against the **raw** body. Decoding and re-encoding changes the bytes. In Go
specifically, `encoding/json` marshals map keys in sorted order while a real delivery arrives in
the order we serialised it, so a round trip reorders it and verification fails.

```go
func handleWebhook(w http.ResponseWriter, r *http.Request) {
    payload, err := io.ReadAll(r.Body)   // raw bytes, before any decoding
    if err != nil {
        w.WriteHeader(http.StatusBadRequest)
        return
    }

    event, err := seatlayer.VerifyTimedWebhook(
        payload,
        r.Header.Get("X-SeatLayer-Timed-Signature"),
        os.Getenv("SEATLAYER_WEBHOOK_SECRET"),
        seatlayer.DefaultWebhookTolerance, // five minutes
    )
    if errors.Is(err, seatlayer.ErrWebhookVerification) {
        w.WriteHeader(http.StatusUnauthorized)
        return
    }

    // SeatLayer sends an event again when your endpoint did not answer, so ignore
    // an occurrenceId you have already handled.
    if alreadyProcessed(event["occurrenceId"].(string)) {
        w.WriteHeader(http.StatusOK)
        return
    }

    process(event)
    w.WriteHeader(http.StatusOK)
}
```

`VerifyTimedWebhook` refuses a delivery signed more than five minutes ago, so a captured one cannot
be sent to you again later. The last argument sets another limit. `VerifyWebhook` still checks the
older `X-SeatLayer-Signature` header, which has no time in it. `Webhooks.SendTest` sends a test
delivery to your address and returns what it answered.

## Errors

Errors are values here, not exceptions, so reach for `errors.As`:

```go
_, err := client.Inventory.HoldBestAvailable(ctx, eventKey, seatlayer.BestAvailableParams{Qty: 6})

var conflict *seatlayer.ConflictError
var rateLimit *seatlayer.RateLimitError
var auth *seatlayer.AuthError

switch {
case errors.As(err, &conflict) && conflict.SoldOut():
    return offerAlternativeDates()          // a business outcome, not a bug
case errors.As(err, &rateLimit):
    return retryAfter(rateLimit.RetryAfter)
case errors.As(err, &auth) && auth.ModeMismatch():
    return errors.New("test key pointed at a live event, or the reverse")
case err != nil:
    return err
}
```

| Type | Status | Means |
|---|---|---|
| `AuthError` | 401, 403 | Bad, revoked, or wrong-mode key |
| `NotFoundError` | 404 | No such resource *for this organisation* |
| `ConflictError` | 409 | Inventory moved, or a guard rejected the change |
| `ValidationError` | 422 | Understood and rejected |
| `RateLimitError` | 429 | Over budget; carries `RetryAfter` |
| `ConnectionError` | none | No answer: DNS, TLS, socket, context deadline (unwraps) |

Every API error carries `Status`, `Code`, `Body`, and `RequestID`. Quote the request id in support
requests. `errors.As` with a `*seatlayer.APIError` finds all of them, the types above included.

## Reliability

**When the API is slow or away.** The SDK sends a call again after a dropped connection, a time-out,
and a 408, 429 or 5xx answer. By default it sends it up to five times and waits about 0.5, 1, 2 and
4 seconds in between, or as long as `Retry-After` says (up to 60 seconds after a 429, up to 10 after
other answers). The first try of a read gets 5 seconds, because a server that is just starting can
keep one request waiting while it answers the next one at once. Every other try gets the `Timeout`
of your `http.Client`, and the whole call `WithTotalTimeout`. Only the wait a 429 asks for may go
past the default total; a total you set yourself is never passed.

**What is safe to send again.**

| Call | After a lost answer or a 5xx |
| --- | --- |
| Reads | Sent again |
| The 52 changes with exact header replay (below), refunds among them | Sent again with the same `Idempotency-Key`. While the first try is still running, the SDK waits for its answer |
| `Inventory.Hold`, `Inventory.HoldBestAvailable` | Sent again with a key made for that call, so you get the hold the first try made. A hold with `ReplaceHoldID` is sent once |
| `Inventory.Book`, `Inventory.BoxOfficeBook` | Sent again: one `BookingRef` books each seat once |
| `Seasons.BookHold`, `PerformanceGroups.BookHold`, `Seasons.CommitRenewalOffer`, `Seasons.CancelBooking` | Sent again: your action id names the booking, the renewal or the cancel, so it is made once |
| `Inventory.Release` | Sent again |
| Every other change, and `Do` with a change | Sent once |

A change that is sent once still goes out again when it never reached the API (the connection was
refused) and after a 429, because the API did nothing in both cases.

**When every try fails.** You get the last failure: a `*seatlayer.APIError` with the API's `Status`
and `Code`, or a `*seatlayer.ConnectionError` when there was no usable answer. After a
`*seatlayer.ConnectionError` or a 5xx the change may still have been made. For the 52 changes the
error has `IdempotencyKey`: send the same call with that key to finish it. For a booking send the
same `BookingRef` again, and for a season or run booking the same action id too. For any other
change, read the state first.

**Exact header replay.** Fifty-two mutations use it:
`Charts.Create`, `Charts.Copy`, `Templates.InstantiateTemplate`, `Events.Create`,
`Workspaces.Create`, `PerformanceGroups.Create`, `Seasons.Create`, `Seasons.Update`,
`Seasons.Delete`, `Seasons.CreatePlan`, `Seasons.UpdatePlan`, `Seasons.DeletePlan`,
`Seasons.Publish`, `Seasons.DuplicateToLive`, `Seasons.CreateHolderImport`,
`Seasons.CreateHolderImportFromSeason`, `Seasons.CreateRenewalOffers`, `Seasons.CreateAmendment`,
`Seasons.CreatePerformances`, `Seasons.AttachPerformances`, `Seasons.DeletePerformance`,
`Seasons.MarkPerformancePast`, `Seasons.CreateCheckoutTest`, `Seasons.ReplacePackagePrices`,
`Seasons.ReplaceStandingAreas`, `Seasons.ReplaceTables`, `Seasons.CreateChannel`,
`Seasons.AttachPlanPerformance`, `Seasons.DeletePlanPerformance`, `Seasons.RefundOrder`,
`Seasons.CancelOrder`, `Seasons.CancelOrderDate`, `Seasons.RefundPerformance`,
`Seasons.ReleaseLapsedOffers`, `Seasons.CreateRenewalCheckout`, `Seasons.SetAsideBlock`,
`Seasons.ReleaseBlock`, `Holders.Update`, `Holders.CreateTransfer`, `Holders.CreateReturn`,
`Holders.CreateRenewalCheckout`, `Orders.RefundEventOrder`, `Orders.CancelEventOrder`,
`EventSeries.Create`, `EventSeries.AddDates`, `EventSeries.Update`, `Events.Copy`, `Guests.Add`,
`Guests.Import`, `Guests.SendLinks`, `Guests.Remind`, and `Guests.GiveToPartner`. The SDK generates
one `Idempotency-Key`, or uses yours, and reuses it for every attempt.

```go
client.Events.Create(ctx, seatlayer.EventCreateParams{
    ChartID: chartID, IdempotencyKey: "provision-event-" + eventID,
})
```

```go
client, err := seatlayer.New(
    os.Getenv("SEATLAYER_SECRET_KEY"),
    seatlayer.WithMaxRetries(5),                                       // the most times one call is sent; 1 turns repeats off
    seatlayer.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}), // one try
    seatlayer.WithTotalTimeout(time.Minute),                           // the whole call, with every try and wait
)
```

`Client` is safe for concurrent use.

## Escape hatch

For surface this SDK does not wrap yet, `Do` keeps auth and error mapping. Raw reads are sent
again like any read. Raw changes are sent once, because the SDK cannot know that an unknown
operation is safe to repeat:

```go
client.Do(ctx, http.MethodPost, "/v1/events/ev_1/some-new-route", nil, map[string]any{"qty": 2}, "")
```

## API surface

The client exposes these services. Performance Groups cover runs, sessions, holds, and bookings;
Seasons cover catalogue, plan, sales, buyer-session, booking, renewal, occurrence, reporting,
outbox, and support operations. Event sales settings (checkout choice, payment gateway, sales
readiness and transitions, booking fee, discount codes) live on `Events`. The three CSV exports
return the CSV text as a `string`.

| Service | Methods |
| --- | --- |
| `Charts` | `List` `All` `Create` `Retrieve` `Update` `Delete` `Copy` `Archive` `Unarchive` `Publish` `CreatePanoramaManifestJob` `RetrievePanoramaManifestJob` |
| `Templates` | `InstantiateTemplate` |
| `Events` | `List` `All` `Create` `Retrieve` `RetrieveConfigurationBinding` `UpdateConfigurationBinding` `Update` `Delete` `UpdatePoster` `DeletePoster` `UpdateChart` `Close` `Reopen` `Archive` `ListTicketReleases` `UpdateTicketReleases` `CloseTicketRelease` `RetrieveHoldTTL` `UpdateHoldTTL` `RetrieveReport` `RetrieveLog` `RetrieveBuyerCheckout` `ReplaceBuyerCheckout` `RetrievePaymentGateway` `ReplacePaymentGateway` `RetrieveSalesReadiness` `PreflightSales` `TransitionSales` `RetrieveBookingFee` `ReplaceBookingFee` `ListDiscountCodes` `CreateDiscountCode` `UpdateDiscountCode` `EndDiscountCode` `DeleteDiscountCode` `RetrieveGroupBookings` `UpdateGroupBookings` `ListGroups` `SendGroupLeaderLink` `ListCheckIns` `RetrievePricing` `UpdatePricing` `ListSeatPrices` `UpdateSeatPrices` `DeleteSeatPrices` `ListGroupDiscounts` `ReplaceGroupDiscounts` `ReplaceBookingFeeRule` `Unarchive` `End` `Copy` |
| `Guests` | `Add` `List` `Retrieve` `Update` `Delete` `RotateLink` `Import` `RetrieveSummary` `ExportCSV` `RetrieveGroups` `ReplaceGroups` `CreateParty` `UpdateParty` `DeleteParty` `DeletePartyMember` `SendLinks` `Remind` `ReleaseSeats` `ReplaceSeats` `GiveSeats` `GiveBestSeats` `GiveToPartner` `ListHistory` `ListSources` `CreateSource` `UpdateSource` `DeleteSource` `RetrieveSourceSample` `RotateSourceHook` `ListEvents` |
| `EventSeries` | `Create` `List` `Retrieve` `AddDates` `Update` |
| `Orders` | `List` `Retrieve` `ListTickets` `ListEventOrders` `RetrieveEventOrder` `ExportEventOrdersCSV` `RefundEventOrder` `CancelEventOrder` `ResendEventOrderTickets` |
| `Holders` | `ListCustomers` `Retrieve` `Update` `RevokeSessions` `ListSeasons` `ListTickets` `RetrieveTicket` `CreateTransfer` `ListTransfers` `CancelTransfer` `AcceptTransfer` `CreateReturn` `CreateRenewalCheckout` `DeclineRenewalOffer` |
| `Customers` | `CreateHandoff` `RevokeHandoffs` |
| `Channels` | `ListChannels` `CreateChannel` `UpdateChannel` `UpdateAssignments` `ListAllocation` `RetrieveAccessPreview` `RetrieveReport` `Pause` `Unpause` `Archive` `CreateBuyerAccessSession` `ListBuyerAccessSessions` `RevokeBuyerAccessSession` `CreateAccessLink` `ListAccessLinks` `RotateAccessLink` `RevokeAccessLink` |
| `Inventory` | `Hold` `HoldBestAvailable` `BookBestAvailable` `ExtendHold` `RetrieveHold` `Release` `Book` `BoxOfficeBook` `Unbook` `Block` `Unblock` `UnblockAll` `RetrieveAvailability` `UpdateAvailability` `ListBookings` `RetrieveBooking` `BlockWithReason` `BlockBestAvailable` `PutUpForResale` `RemoveFromResale` `ListResaleListings` `RetrieveResaleSummary` `ListBookingChanges` |
| `Sessions` | `CreateManageSession` `RevokeManageSession` `CreateDesignerSession` `RevokeDesignerSession` |
| `Webhooks` | `List` `Create` `Update` `Delete` `ListDeliveries` `SendTest` `RotateSecret` `ReplayDelivery` |
| `Workspaces` | `List` `Create` `Retrieve` `Update` `UpdateWithParams` |
| `PerformanceGroups` | `List` `Create` `Retrieve` `Delete` `Activate` `Close` `RetrieveLifecycle` `CreateBuyerAccessSession` `ListBuyerAccessSessions` `RevokeBuyerAccessSession` `RetrieveHold` `BookHold` `RetrieveBooking` `Update` |
| `Seasons` | 104 operations for catalogue and Plan lifecycle, performances, package prices, standing areas, whole tables, sales channels and their private links, publishing, checkout tests, sales windows, buyer access and booking, holder imports and the holder list, Season orders, renewals, hosted renewals and renewal checkouts, occurrence amendments and inventory returns, bulk refunds, lapsed-offer releases and their jobs, reports and CSV exports, audit, outbox, and support export |

The client itself has `Me`, which checks the key and reads what it belongs to, and `Ready`.

Full reference: [SeatLayer Go server SDK guide](https://docs.seatlayer.io/server-sdk/go/)

## Frequently asked questions

### What does the SeatLayer API do for a ticketing platform?

SeatLayer gives your Go backend one API for seating charts, live seat holds, booking, box office
sales and season tickets, with official SDKs in Node.js, Python, PHP, Java, Go, Ruby and .NET.
Buyers pick seats on the same SeatLayer map on the web, iOS, Android, Flutter and React Native, and
your server books what they hold with your own order id, so a retried booking never sells a seat
twice. You pay only for sold seats: 100 a month are free, then 10¢ down to 5¢ a seat, with no
subscription, and holds and test mode cost nothing. Its measured results are under Scale evidence
below.

### How much does the SeatLayer API cost?

Building and testing is free: test mode has no time limit, needs no card and uses no credits. Live,
with your own checkout, you pay one credit per confirmed sold seat: the first 100 sold seats each
month are free, then 10¢ down to 5¢ a seat, with no subscription, and purchased credits never
expire. Designing charts, showing the map, holds and releases never use a credit. An event that
sells through SeatLayer's checkout costs $0.50 per ticket instead, and your first 25 tickets are
free.

### How do I book seats from Go?

Create a client with your secret key, read the buyer's hold with `Inventory.RetrieveHold` to get the
real seats and prices, take the payment, then call `client.Inventory.Book` with
`seatlayer.BookParams{HoldID: holdID, BookingRef: orderID}`, using your own order id as `BookingRef`. For phone
orders, the box office and comps, `Inventory.BookBestAvailable` picks and books the best available seats in
one call, with no browser involved. Keep that `BookingRef` for the order: it finds the booking again
in `Inventory.ListBookings` and cancels it with `Inventory.Unbook`.

### How do I stop two buyers taking the same seat?

In the SeatLayer picker, a buyer's seats are held when they go to checkout; with the headless `SeatingChart`, your page calls `hold()`. The hold keeps those seats for that buyer for a set time, which you can change
per event, and every other buyer sees them taken. Your server reads the hold with
`Inventory.RetrieveHold`, charges from the prices it returns rather than anything the browser sent,
and books it; `Inventory.ExtendHold` gives a slow checkout more time without letting the seats go.
If a booking call times out, check `Inventory.ListBookings` for that `BookingRef`, or repeat the exact same
booking with the same hold and `BookingRef`: seats already booked under it are not sold again,
though the repeat can return an empty booked list.

### Can I use my own payment provider?

Yes. Nothing in this SDK takes a payment: your server charges the hold's total through the provider
you already use, then books the seats with your order id as `BookingRef`, and SeatLayer never
touches the money. If you would rather SeatLayer run the checkout for an event
(`Events.ReplaceBuyerCheckout`), buyers pay through one of 14 payment gateways, including Stripe,
PayPal and Square, straight into your own account.

### How do I sell season tickets and renewals through an API?

The season API is in this SDK: `client.Seasons` has all 104 season operations. You create a season
from its dates with `Seasons.Create`, the buyer chooses one seat in the browser `SeasonPicker` and
the season hold takes it on every date at once, and your server books it with `Seasons.BookHold`;
for the next season, `Seasons.CreateRenewalOffers` offers each holder the same seat.
`Seasons.SetAsideBlock` sets season seats aside on every date before sales open, and with your own
checkout each season seat uses one SDK credit per date, like any other sold seat.

### How do I use the Go SDK in a net/http server?

Create one client with `seatlayer.New` at start-up and share it: `Client` is safe for concurrent
use. Pass each request's `r.Context()` to every call, so a cancelled request stops retries at once.
For webhooks, read the raw body with `io.ReadAll(r.Body)` and pass it to `seatlayer.VerifyWebhook`
before any JSON decoding, because decoding and re-encoding changes the bytes.

## Continue your Go integration

- [Follow the Go server SDK guide](https://docs.seatlayer.io/server-sdk/go/)
  for installation, authentication, and the full hold-to-booking flow.
- [Handle errors, retries, and safe booking repeats](https://docs.seatlayer.io/server-sdk/reliability/)
  before connecting a production order flow.
- [Verify SeatLayer webhooks](https://docs.seatlayer.io/server-sdk/webhooks/)
  to react to holds, expiry, and bookings on your server.
- [Browse the SeatLayer server API reference](https://docs.seatlayer.io/server-api/events/)
  for every endpoint behind this SDK.
- [Generate clients from the SeatLayer OpenAPI description](https://docs.seatlayer.io/openapi.json)
  or explore the raw API surface.
- [Point AI coding agents at the SeatLayer docs index](https://docs.seatlayer.io/llms.txt)
  (`llms.txt`) for an agent-readable map of the documentation.
- [Explore every SeatLayer SDK on GitHub](https://github.com/seatlayer)
  across web, mobile, and server.
- [Season ticket API guide](https://seatlayer.io/guides/season-ticket-api/): build a season end to end.
- [Box office](https://seatlayer.io/box-office/): sell at the counter from the same live seats.
- [SDK and API overview](https://seatlayer.io/developers/) and [pricing](https://seatlayer.io/pricing/).

## SeatLayer SDK ecosystem

| Surface | Package or source |
|---|---|
| JavaScript | [`@seatlayer/js`](https://www.npmjs.com/package/@seatlayer/js) |
| React | [`@seatlayer/react`](https://www.npmjs.com/package/@seatlayer/react) |
| Vue | [`@seatlayer/vue`](https://www.npmjs.com/package/@seatlayer/vue) |
| Angular | [`@seatlayer/angular`](https://www.npmjs.com/package/@seatlayer/angular) |
| React Native | [`@seatlayer/react-native`](https://www.npmjs.com/package/@seatlayer/react-native) |
| iOS | [`seatlayer-ios`](https://github.com/seatlayer/seatlayer-ios) |
| Flutter | [`seatlayer`](https://pub.dev/packages/seatlayer) |
| Android | [`seatlayer-android`](https://github.com/seatlayer/seatlayer-android) |
| Server SDKs | [Node.js, Python, PHP, Ruby, .NET, Java, and Go](https://docs.seatlayer.io/server-sdk/install/) |
| Node.js (server) | [`@seatlayer/server`](https://www.npmjs.com/package/@seatlayer/server) |
| Python (server) | [`seatlayer`](https://pypi.org/project/seatlayer/) |
| PHP (server) | [`seatlayer/seatlayer-php`](https://packagist.org/packages/seatlayer/seatlayer-php) |
| Ruby (server) | [`seatlayer`](https://rubygems.org/gems/seatlayer) |
| .NET (server) | [`SeatLayer`](https://www.nuget.org/packages/SeatLayer) |
| Java (server) | [`io.seatlayer:seatlayer-java`](https://central.sonatype.com/artifact/io.seatlayer/seatlayer-java) |
| Go (server) | [`github.com/seatlayer/seatlayer-go`](https://pkg.go.dev/github.com/seatlayer/seatlayer-go) (this module) |

## Scale evidence

Benchmarked on public 100,000-, 150,000- and 200,000-seat venue fixtures on 15 September 2026: 200,000 seats chart-ready in 1.95 s, desktop, local production build. For stadium-size on-sales, SeatLayer Enterprise adds a virtual waiting room inside your own page. In a full-scale benchmark on 15 December 2026, 100,000 buyers arrived for one 36,000-seat event within 11 minutes, with zero server errors. Method, fixtures and run files: https://github.com/seatlayer/seatlayer-performance. Live 200,000-seat stadium demo: https://app.seatlayer.io/demo/play/century-stadium-200k.

## Development

```bash
gofmt -l .          # must be empty
go vet ./...
go test -race ./...
```

## License

MIT
