# Changelog

## 1.0.0 (unreleased)

- The first stable version. From here on, a 1.x update can add calls, options and answer fields,
  but it never removes or renames one.
- Coming from 0.13.0, your code needs no change, unless you look for `*APIError` before a specific
  type: see the fix below. From an older version, read the notes of the versions in between.
- New: ten calls for the sales channels of a season, which keep the same seats on every date for
  members, a sponsor or your own shop. `Seasons.CreateChannel` makes one,
  `Seasons.UpdateChannelAssignments` gives it seats, and `Seasons.CreateAccessLink` makes a private
  link that sells them. Others list, change, give seats back, and end a channel or a link.
- New: `Seasons.CreateBuyerAccessSession` takes `ChannelIDs`, the season channels a buyer may take
  seats from.
- Fixed: `errors.As` with an `*APIError` now finds every API error. Before, it missed a 401, 403, 404,
  409, 422 and 429, which are `*AuthError`, `*NotFoundError`, `*ConflictError`, `*ValidationError`
  and `*RateLimitError`. In a `switch`, test for these types before `*APIError`.

## 0.13.0 (2026-12-26)

- Stronger when the API is slow or away for a moment. A call is sent up to five times (was three),
  about 0.5, 1, 2 and 4 seconds apart (was much closer), so an outage of a few seconds no longer
  reaches your code.
- The first try of a read gets 5 seconds, then a second one goes out.
- A kept connection that dies without a word no longer blocks every later call. The SDK now speaks
  HTTP/1.1 unless you supply a `Transport`, so a request that gets no answer takes its connection
  with it.
- `Inventory.Hold`, `Inventory.HoldBestAvailable`, `Inventory.Book`, `Inventory.BoxOfficeBook` and
  `Inventory.Release` are sent again after a lost answer or a 5xx. A hold carries a key of its own
  and a booking its `BookingRef`, so nothing is held or booked twice.
- So are `Seasons.BookHold`, `PerformanceGroups.BookHold`, `Seasons.CommitRenewalOffer` and
  `Seasons.CancelBooking`: your action id names each of them, so it is made once.
- Every other change is sent again when it never reached the API, and after a 429.
- A refund, or another change with an `Idempotency-Key`, whose first try is still running now waits
  for that answer instead of failing with `idempotency_in_progress`. An answer that says
  `retryable: false` is no longer sent again.
- New: `WithTotalTimeout`, the time limit of the whole call. Default 60 seconds.
- New: `IdempotencyKey` on `APIError` and `ConnectionError`, to finish a failed change later with
  the same key.
- New: `alreadyBooked` on a booking's answer names the seats an earlier call with the same
  `BookingRef` had booked.
- New: `Seasons.ListStandingAreas` and `Seasons.ReplaceStandingAreas` choose the standing areas a
  season sells, and how many places in each.
- New: `Seasons.ListTables` and `Seasons.ReplaceTables` choose the categories whose whole tables a
  season sells. A holder import row takes the guests of each table.
- New: `Sessions.CreateDesignerSession` takes `Workspace` and `Chart`: your own ids for the
  workspace and the chart. The first call with a new id makes them. `Person` says who the session is
  for, by your own id.

## 0.12.0 (2026-12-25)

- New: `Inventory.HoldBestAvailable`, `Inventory.BookBestAvailable` and
  `Inventory.BlockBestAvailable` take `Accessibility`: only seats with at least one of these
  accessibility needs. With `wheelchair`, the companion seat beside the space may be picked too.
- New: when too few other seats were free and the pick holds a wheelchair space or a companion seat
  nobody asked for, the answer has `onlyWheelchairPlacesLeft`.

## 0.11.0 (2026-12-24)

- New: guest lists. `Guests` has 30 calls that put named guests on an event (`Guests.Add`), send
  each one a personal link (`Guests.SendLinks`), give them seats (`Guests.GiveBestSeats`), take
  guests from another tool (`Guests.CreateSource`) and list what changed (`Guests.ListEvents`).
- New: event prices (`Events.UpdatePricing`), a price for single seats (`Events.UpdateSeatPrices`),
  group discounts (`Events.ReplaceGroupDiscounts`), group bookings (`Events.UpdateGroupBookings`)
  and the tickets scanned at the door (`Events.ListCheckIns`).
- New: `Events.Copy`, `Events.End` and `Events.Unarchive`; `PerformanceGroups.Update`;
  `Inventory.BlockBestAvailable`; `Inventory.ListBookingChanges`, which lists each new booking and
  cancellation once; and resale (`Inventory.PutUpForResale`).
- New: `Customers.CreateHandoff` signs your own member in to their SeatLayer pages, `Me` reads what
  your key belongs to, and `Charts.CreatePanoramaManifestJob` prepares 360° photos.
- New: `Webhooks.SendTest`, `Webhooks.RotateSecret` and `Webhooks.ReplayDelivery`.
- New: `VerifyTimedWebhook` checks the `X-SeatLayer-Timed-Signature` header and refuses a delivery
  sent more than five minutes ago. `VerifyWebhook` works as before.
- Constants for all 65 webhook events and all 14 manage permissions. A webhook event this version
  does not know is no longer refused here: the API decides.
- New options: `Events.Create` takes `SalesCloseAt`, `AutoEndAt`, `WhoCanBook`, `BookingMode` and
  `BuyerCheckout`; best available takes `NearLabels` and `PreferAisle`; `Inventory.Book` takes
  `BlockRef`; `Inventory.BlockWithReason` takes `Reason`; `Inventory.ListBookings` takes `Channel`,
  `From` and `To`; `Channels.UpdateChannel` takes `PriceOverrides` and `SalesEndAt`;
  `PerformanceGroups.Create` takes `InclusionMode`, `SelectionMode`, `Audience` and `CheckoutMode`;
  `Orders.List` takes `Email` and `Number`; `Sessions.CreateDesignerSession` takes `Locale`. A
  booking fee can depend on the price or the ticket type (`Events.ReplaceBookingFeeRule`), and a
  discount code can be limited to ticket types, a number of tickets, or one use per buyer.
- New options on `Seasons`, among them `WorkspaceID` and `SingleTicketsAt`.
- Fixed: a mutation sent with your own idempotency key could go out twice. `net/http` repeats a
  request with an `Idempotency-Key` header on its own when a kept connection turns out to be
  closed, and for operations without exact replay (`Hold`, `Book`) the API does not promise the
  same answer. Such a mutation now goes out once.
- `Retry-After` is honoured on a `503` as well as a `429`: up to 10 and 60 seconds. When the API
  asks for longer, the error comes back at once instead of blocking the call for that long.
- An error answer cut half-way through its body keeps its status and its typed error.
- Fixed: optional fields left nil were sent as JSON `null`. The API refused
  `Sessions.CreateDesignerSession` without `CanPublish` (422 `invalid_can_publish`) and
  `PerformanceGroups.CreateBuyerAccessSession` without `ChannelIDsByEvent` (422
  `invalid_channel_scope`), and `Webhooks.Update` without `Disabled` turned a paused webhook back
  on. Fields left nil now stay off the wire there and in `Charts.Update`, `Events.UpdateChart`,
  `Channels.UpdateChannel`, `Channels.CreateAccessLink` and `Seasons.CreateHolderImport`.
- Docs: answer `401` (not `400`) to a webhook delivery that fails verification.

## 0.10.0 (2026-12-14)

- Offer prices can have cents. `TicketRelease.Price` and `PreviousPrice`, and the same fields on
  `TicketReleaseReplaceInput`, are now `float64` (were `int`), so `ListTicketReleases` reads an offer
  priced 12.50 and `UpdateTicketReleases` can send one. Whole prices read and send exactly as before.
  **Breaking at compile time:** code that assigns these fields to an `int`, or passes
  `FieldValue(30)` for `PreviousPrice`, needs `float64` (`FieldValue(30.0)`). Version 0.9.0 fails to
  decode an offer list that holds a price with cents; upgrade before your events use such prices.
- The `User-Agent` header now carries the version (`seatlayer-go/0.10.0`); `Version` exports it.

## 0.9.0 (2026-11-11)

- Season seats: `Seasons.SetAsideBlock` (`POST /v1/seasons/:key/block`), `Seasons.RetrieveBlock`
  and `Seasons.ReleaseBlock` (`POST /v1/seasons/:key/block/release`), with
  `SeasonBlockSetAsideParams`, `SeasonBlockReleaseParams`, `SeasonBlockReleaseScope` and
  `SeasonSeatSelection`. Each write answers `{"job": ..., "block": ...}`; follow the job with
  `RetrieveBulkJob` (kinds `season_block_set_aside` and `season_block_release`, read by id, not
  listed). Both writes are retried safely with one Idempotency-Key, generated when none is given.
- `InventoryMode` on season create and update (`SeasonCreateParams`, `SeasonUpdateParams`; opt a
  season into season seats), read back on every season (`"inventoryMode"`). Type
  `SeasonInventoryMode` with `SeasonInventoryModeBlock` and `SeasonInventoryModePerHold`.
- Webhook names `WebhookEventSeasonBlockReady` (`season.block.ready`) and
  `WebhookEventSeasonBlockReleased` (`season.block.released`); `Webhooks.Create` and `Update`
  accept them (58 names).
- A season-seats season's date cancel (`CreateAmendment`) or past date (`MarkPerformancePast`)
  can answer `202` while the date leaves every season seat: `IsSeasonDateLeavePending` recognises
  it.
- New refusals come through `*APIError` and its typed wrappers with `Code`:
  `season_block_not_enabled`, `block_exists`, `block_not_ready`, `season_not_draft_or_active`,
  `block_selection_empty`, `seat_not_in_block`, `season_block_set_aside`, `season_inventory_locked`,
  `date_leave_in_progress`.
  `InventoryMode` can also answer `season_block_packages` (more than one package),
  `season_block_on_sale`, `season_block_exists` and `invalid_inventory_mode`. The set-aside can
  also answer `season_block_packages`, `season_block_one_package`, `plan_not_published`,
  `season_block_undoing`, `chart_unavailable` and `dates_missing`, and the release
  `release_mismatch`. On `503 season_busy` or `season_not_configured`, send the same request again.

- A date its season cancelled never opens again: `Events.TransitionSales` to `testable` or
  `live` and `Events.Reopen` answer `409 season_date_cancelled`, and `EventSeries.Update` with
  `Sales: "on"` leaves it closed as a failed item of the job (`season_date_cancelled`; not in
  `failedDates`).
- `Seasons.CreateAmendment` refuses to move (`reschedule`), postpone or replace a cancelled date,
  and `Seasons.MarkPerformancePast` refuses to mark one as taken place:
  `409 performance_cancelled`.
- `EventSeries.Update` sends only the prices that change: each date keeps its own price for
  every category (or tier) left out, so weekend and weekday prices keep their difference.
- A season's `TransferCutoffHours` / `ReturnCutoffHours` of null means the club default
  (Settings › Ticket site), or until the date starts when the club has none.
- `Holders.CreateTransfer` and `Holders.CreateReturn` are not stopped by the club's customer
  switches in Settings › Ticket site; cut-offs still apply.
- Cancelling a date voids its tickets as a `date_cancel_void` job, named by
  `SeasonDateCancelVoidJobID(amendmentID)` (`sbj_void_…`); follow it with
  `Seasons.RetrieveBulkJob`. `season.ticket.voided` says `date_cancelled` for
  each Season ticket it voids.
- A Season package holds 2 to 50 dates. `SeasonHolderImportRowsPerCall(dates)`
  gives the most rows one `Seasons.CreateHolderImport` call takes (100 up to
  20 dates, 43 at 50); a call with more answers `422 invalid_rows`, a
  `*ValidationError` with `maxRows` in its `Body`.
- `Seasons.Update` answers may carry `singleTicketDates.jobRefused`: why a
  `season_singles` job could not start. The change stands, and sending
  `SingleTickets` true again opens any date still not open. An `Update`
  retried with its first `IdempotencyKey` and `ExpectedRevision` is not
  applied twice.
- An `EventSeries.Create` given up for its key answers `409 create_abandoned`
  (a `*ConflictError`) with a message to send it again with a new idempotency
  key.
- Added the 39 remaining Season operations to `Client.Seasons` (87 in all):
  performances, package updates and prices, `Publish`, checkout tests,
  occurrence inventory returns and reclaims, the holder list, Season order
  refunds, cancellations and resends, hosted renewals and contacts, renewal
  notices, renewal quotes, intents and checkouts, sales and seat reports, seat counts, two CSV exports, bulk
  refunds, and the release of lapsed offers, with their jobs.
- Added `Client.Holders` (holders, their tickets and transfers, and
  `ListCustomers`), `Client.Orders` (organization and event orders, refunds,
  cancellations, resends and the event orders CSV export) and
  `Client.EventSeries` (create, list, retrieve, add dates, update).
- Added `Holders.CreateReturn`: give back a holder's seat on one date, one
  per ticket.
- Added event sales settings to `Client.Events`: buyer checkout, payment
  gateway, sales readiness, preflight and transitions, booking fee, and
  discount codes.
- CSV exports return the CSV text unchanged as a `string`. 204 deletes
  (`Seasons.DeletePlan`, `Events.DeleteDiscountCode`) return only an error.
- 27 of the new mutations use exact header replay, bringing the total to 41.
  Domain-exact and unsupported operations stay single-attempt.
- Added ten `WebhookEvent…` constants: `series.created`,
  `series.dates_added`, `order.paid`, `order.refunded`, `order.cancelled`,
  `customer.created`, `customer.email_changed`,
  `season.ticket.transfer_sent`, `season.ticket.transferred` and
  `season.ticket.transfer_cancelled`.
- Added `Seasons.RefundPerformance` (refund every order of a cancelled date as
  a job, with header replay; `SeasonPerformanceRefundParams`),
  `Seasons.ListBulkJobs`, and `Seasons.RetrieveBulkJob`.
- `SeasonPackagePrice` takes `PriceTypeKey`, with the `SeasonPriceTypeAdult`,
  `…Child`, `…Concession`, `…Senior` and `…Student` constants.
- `SeasonAmendmentParams` takes `Refund` and `Reason`, for the new `postpone`
  and `cancel` kinds.
- `SeasonUpdateParams` takes `CheckoutMode`, `TransferCutoffHours` and
  `ReturnCutoffHours`.
- `SeasonHolderImportRow` takes `HolderEmail` and `HolderName`.
- Webhook create and update accept all 56 public event names, with a
  `WebhookEvent…` constant for each; they used to refuse every Season event
  except the three ticket transfer ones.
- `EventListParams` takes `SeriesKey` to list one event series' dates.
- Added `Seasons.RetrieveRenewalQuote`: what renewing an offer costs, and whether SeatLayer checkout can take it now.
- Added `Seasons.CreateRenewalIntent`: record a holder's intent for a renewal taken by phone or at the box office, so your own checkout can commit.
- Added `Seasons.CreateRenewalCheckout`: a SeatLayer checkout that renews an offer with no hosted page, with header replay (`SeasonRenewalCheckoutParams`).
- Added `Holders.CreateRenewalCheckout`: the same checkout for one of a holder's offers, with header replay.
- Added `Holders.DeclineRenewalOffer`: decline one of a holder's offers, with an optional reason (`SeasonRenewalDeclineParams`; nil sends no body).
- `Seasons.DeclineRenewalOffer` takes an optional `SeasonRenewalDeclineParams` with the holder's `Reason`; existing calls compile unchanged.
- `SeasonUpdateParams` takes `Audience` (`embed_only` or `public`).
- `Seasons.OpenSales` answers `warnings` (`checkout_test_missing` until a checkout test or rehearsal has passed) and can refuse with `409 plan_not_published` or `409 checkout_mode_not_chosen`.
- A cancelled date refunds per date only: `SeasonAmendmentParams.Refund` is `none` or `per_date`, and `SeasonPerformanceRefundParams.Amount` is `per_date` (`full` answers `422 date_refund_per_date_only`; refund a whole order with `Orders.Refund`).
- `EventSeriesDatesParams.RetryFailed` makes the failed dates again (`409 series_busy`, `422 nothing_to_retry`).
- `OrderListParams.HolderRef` lists one holder's orders; orders carry `holderRef` and `customerId`, and `buyer.email` can be null (a box office sale with no email).
- Season holds, give-backs and date cancels can refuse with `performance_cancelled`, `refund_not_started` (503), `missing_manage_capability` (403) or `invalid_refund`; a holder's status can be `reserved`; hosted renewal readiness carries `missingPrices`.
- `EventSeries.Create` takes `FromEventKey`: an event you already set up becomes the first date under its own key, and every other date is a copy of it. Leave `Name` and `ChartKey` empty with it. It refuses with `404 event_not_found`, or `422 event_has_no_date`, `event_in_season`, `event_in_performance_group`, `event_in_series` or `invalid_request`. An empty `Name` or `ChartKey` is now left out of the request.
- Every date of an event series carries the series' plain name (`Hamlet`, not `Hamlet · 3 Nov`); tell dates apart by `startsAt`. `EventSeries.Update` renames each date that carries the series name, and a series name cannot hold `{n}`, `{date}` or `{time}`.
- Added `Seasons.ReleaseLapsedOffers`: release the seats of every lapsed renewal offer as a job (`202 {"job": ...}`), with header replay. An offer extended before its turn is skipped and keeps its seat. Follow it with `RetrieveBulkJob`.
- `Seasons.RetrieveHostedRenewals` and `Seasons.ListRenewalOffers` read one page at a time, newest first: pass one `SeasonOfferPageParams` with `Cursor` (the `nextCursor` of the page before) and `Limit` (1-500 and 1-100). Both answers carry `nextCursor`, null on the last page. Existing calls compile unchanged and read the first page. A bad cursor or limit answers `400 invalid_cursor` or `invalid_limit`.
- `Seasons.CreateRenewalOffers` answers `201 {"offers": [...]}` for 100 contracts or fewer, and `202 {"job": ..., "batchId": ...}` above that: a `renewal_run` job makes the offers. Follow it with `RetrieveBulkJob`, then read the offers with `ListRenewalOffers`. It can refuse with `409 job_mismatch` or `503 season_not_configured`.
- `Seasons.CreateHolderImportFromSeason` answers `202 {"job": ...}` when a commit brings across more than 100 holders: a `holder_import` job, whose `summary` in `RetrieveBulkJob` has the same counts when it completes. It can refuse with `409 job_mismatch`, or `503 job_busy` or `season_not_configured`.
- `Seasons.CreateRenewalNotices` takes up to 20,000 offer ids; more answers `422 too_many_offer_ids`.
- `SeasonRenewalNoticesParams` takes `BatchID` instead of `OfferIDs`: `CreateRenewalNotices` emails every open offer one `CreateRenewalOffers` batch made, such as the batch a `renewal_run` job made.
- Single tickets on a season: `SeasonCreateParams` and `SeasonUpdateParams` take `SingleTickets` (`*bool`; nil leaves it out, and the default is Season only; anything else answers `422 invalid_single_tickets`). Every season read carries `singleTickets`, and a season on sale may carry `singleTicketsNotOpen`. `Seasons.Update`, `OpenSales` and `ResumeSales` answer `singleTicketDates` (`direction`, `opened`, `closed`, `notOpened`, `jobId`) when they open or stop the dates' own sales; a `season_singles` job does it for more than 12 upcoming dates.

## 0.8.0 (2026-09-10)

- Added Event hosting regions: `EventCreateParams.Region` with the
  `EventHostingRegion` constants, `WorkspaceCreateParams.DefaultRegion`, and
  `Workspaces.UpdateWithParams` for changing the default used by future Events.

## 0.7.0 (2026-08-30)

- Added coverage for all 48 Fixed Renewable Season server
  operations under `Client.Seasons`, with exact path encoding and
  operation-specific retry/idempotency behavior.
- Season allocations are identity-only and the API response declares host
  pricing authority. Buyer rehearsal validation sends no evidence body because
  SeatLayer discovers the retained hold, booking, cancellation, and delivered
  webhook chain automatically.

## 0.6.1

- Documentation only. Refreshes the README, adds frequently asked
  questions, and aligns package metadata. No API or behaviour changes.

## 0.6.0 (2026-08-23)

- Added exact immutable Event configuration binding reads and compare-and-set
  attach/detach through `Events.RetrieveConfigurationBinding` and
  `Events.UpdateConfigurationBinding`. Updates remain deliberately single-attempt.

## v0.5.0 (2026-08-21)

- Added `PerformanceGroups`, the trusted server service for fixed two-to-eight
  performance runs. It creates and activates groups, mints one-time browser
  access, retrieves authoritative group holds, and confirms bookings with
  stable action and order references. Browser-only group routes remain outside
  this secret-key SDK.

- Added template instantiation and ticket-release management
  (`Templates.InstantiateTemplate`, `Events.ListTicketReleases`,
  `Events.UpdateTicketReleases`, and `Events.CloseTicketRelease`). Template
  instantiation uses exact header replay; release replacement and close remain
  deliberately single-attempt.

- **Security/reliability:** Mutations now default to a single attempt. Automatic header-replay
  retries are limited to chart create/copy, template instantiation, event create, and workspace create, preventing
  transient failures from duplicating holds or best-available results and from issuing extra
  show-once credentials.
- Aligned event, inventory, webhook, manage-session, and Designer requests with the generated
  public contract. Named Go response types now preserve the webhook `subs`/`sub`, Designer
  `session`, and hold-inspection shapes; event chart acknowledgement, hold-TTL reset, scheduled
  blocks, trusted hold extension, and delivery filters are available.
- Removed unsupported buyer-access-session `State` and `Cursor` fields; that listing accepts only
  `Limit`.
- Added deterministic transport-contract coverage for stable error-code fallback, HTTP status,
  decoded body and `X-Request-ID` exposure, typed 429 `Retry-After` precedence, non-JSON gateway
  failures, and single-attempt unsafe mutations.
- Reached all 71 public operation wrappers with raw event-poster upload/removal and typed hosted
  access-link create/list/rotate/revoke results. One-time capability reveals stay single-attempt.
- Added exact chart copy/metadata params, typed event-log pagination, and explicit-null helpers for
  buyer sessions, channel archive destinations, and workspace creation.

## v0.2.0 (2026-08-12)

- Added channel allocation management and origin-bound buyer access sessions.
- Added channel-aware hold and booking controls, including explicit privileged override reasons.
- Added paginated booking lifecycle reads and encoded booking retrieval.
- Booking and cancellation calls now reject missing or blank stable booking references.
- Expanded the README with private-sale guidance and direct links across the SeatLayer SDK family.

## v0.1.0 (unreleased)

First release of the SeatLayer Go server SDK.

- `Client` with secret-key auth, per-attempt timeouts, and a `Do` escape hatch.
- Services: `Charts`, `Events`, `Inventory`, `Sessions`, `Webhooks`, `Workspaces`.
- Every method takes a `context.Context`; cancellation stops retries immediately
  rather than being treated as a transient fault.
- Automatic `Idempotency-Key` on every mutation, reused across retries so a retried
  booking cannot become two bookings.
- Retries on 429/408/5xx with exponential backoff and full jitter; honours `Retry-After`.
  4xx is never retried.
- Typed errors reachable with `errors.As`: `AuthError` (with `ModeMismatch()`),
  `ConflictError` (with `Conflicts()` and `SoldOut()`), `RateLimitError`,
  `ValidationError`, `NotFoundError`, `ConnectionError` (which unwraps).
- `VerifyWebhook`: raw-body HMAC-SHA256 verification via `hmac.Equal`; errors wrap
  `ErrWebhookVerification` for `errors.Is`.
- `CreateManageSession` requires explicit capabilities; the API's default grants
  `event:cancel`, which reverses paid bookings.
- `BookBestAvailable` requires a `BookingRef` so the sale can be reconciled.
- `New` returns an error on a `pk_` key rather than failing as a 401 later.
- `All()` returns a range-over-func iterator (`iter.Seq2`), paging as you consume it,
  with page errors delivered alongside each item so they cannot be silently dropped.
- Standard library only, no dependencies.

Requires Go 1.23 (for range-over-func iterators).
