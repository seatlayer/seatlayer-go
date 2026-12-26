package seatlayer

import (
	"context"
	"testing"
)

// The API refuses "canPublish": null, and reads "disabled": null as false.
func TestUnsetOptionalPointersStayOffTheWire(t *testing.T) {
	cases := []struct {
		name string
		call func(ctx context.Context, c *Client) (any, error)
		body string
	}{
		{"CreateDesignerSession", func(ctx context.Context, c *Client) (any, error) {
			return c.Sessions.CreateDesignerSession(ctx, DesignerSessionParams{
				WorkspaceID: "ws_1", ChartID: "ch_1", AllowedOrigin: "https://example.com",
			})
		}, `{"workspaceId":"ws_1","chartId":"ch_1","allowedOrigin":"https://example.com"}`},
		{"CreateDesignerSessionByYourOwnIDs", func(ctx context.Context, c *Client) (any, error) {
			return c.Sessions.CreateDesignerSession(ctx, DesignerSessionParams{
				Workspace:     &DesignerOwnID{ExternalRef: "club_42", Name: "City Rovers"},
				Chart:         &DesignerOwnID{ExternalRef: "main-ground"},
				Person:        &DesignerPerson{ExternalRef: "user_42"},
				AllowedOrigin: "https://example.com",
			})
		}, `{"workspace":{"externalRef":"club_42","name":"City Rovers"},"chart":{"externalRef":"main-ground"},"person":{"externalRef":"user_42"},"allowedOrigin":"https://example.com"}`},
		{"UpdateWebhook", func(ctx context.Context, c *Client) (any, error) {
			return c.Webhooks.Update(ctx, "wh_1", WebhookUpdateParams{URL: "https://example.com/hook"})
		}, `{"url":"https://example.com/hook"}`},
		{"UpdateChart", func(ctx context.Context, c *Client) (any, error) {
			return c.Charts.Update(ctx, "ch_1", ChartUpdateParams{Name: "Main hall"})
		}, `{"name":"Main hall"}`},
		{"UpdateEventChart", func(ctx context.Context, c *Client) (any, error) {
			return c.Events.UpdateChart(ctx, "ev_1", EventChartUpdateParams{Reason: "New rows"})
		}, `{"reason":"New rows"}`},
		{"UpdateChannel", func(ctx context.Context, c *Client) (any, error) {
			return c.Channels.UpdateChannel(ctx, "ev_1", "ch_1", ChannelUpdateParams{Name: "Partners"})
		}, `{"name":"Partners"}`},
		{"CreateAccessLink", func(ctx context.Context, c *Client) (any, error) {
			return c.Channels.CreateAccessLink(ctx, "ev_1", "ch_1", AccessLinkCreateParams{MaxQuantity: 2})
		}, `{"maxQuantity":2}`},
		{"CreateGroupBuyerAccessSession", func(ctx context.Context, c *Client) (any, error) {
			return c.PerformanceGroups.CreateBuyerAccessSession(ctx, "pg_1", PerformanceGroupBuyerAccessSessionParams{
				AllowedOrigin: "https://example.com", IncludePublic: true,
			})
		}, `{"allowedOrigin":"https://example.com","includePublic":true}`},
		{"CreateHolderImport", func(ctx context.Context, c *Client) (any, error) {
			return c.Seasons.CreateHolderImport(ctx, "sea_1", SeasonHolderImportParams{
				SuccessorPlanActivationID: "pa_1", Rows: []SeasonHolderImportRow{},
			})
		}, `{"successorPlanActivationId":"pa_1","rows":[]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, calls := newTestClient(t, []stub{{status: 200, body: `{}`}})
			if _, err := tc.call(context.Background(), client); err != nil {
				t.Fatal(err)
			}
			assertJSONBody(t, call(t, calls, 0).body, tc.body)
		})
	}
}
