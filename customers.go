package seatlayer

import (
	"context"
)

// CustomersService signs customers in to your ticket site from your own website,
// and out again.
type CustomersService struct{ client *Client }

// CustomerHandoffCreateParams signs a customer in to your ticket site. Zero
// values are left out, except Email.
type CustomerHandoffCreateParams struct {
	// The customer's confirmed email address.
	Email string
	// Their name, kept for a new customer or one with no name yet.
	Name string
	// Your own id for the person, up to 64 characters.
	MemberID string
	// Page of the ticket site to land on. Defaults to "/".
	ReturnPath string
	// Which of your ticket-site addresses to use. Defaults to your own domain.
	Host string
}

// CustomerHandoffRevokeParams names the customer to sign out, by MemberID or by
// Email.
type CustomerHandoffRevokeParams struct {
	// Your own id for the person.
	MemberID string
	// The customer's email address.
	Email string
}

// CreateHandoff makes a one-use link that signs a customer in to your ticket
// site. Send only an email address your own site has confirmed. The link works
// once, for 60 seconds. It is single-attempt.
func (s *CustomersService) CreateHandoff(
	ctx context.Context, p CustomerHandoffCreateParams,
) (map[string]any, error) {
	body := params(
		"email", p.Email,
		"name", stringOrNil(p.Name),
		"memberId", stringOrNil(p.MemberID),
		"returnPath", stringOrNil(p.ReturnPath),
		"host", stringOrNil(p.Host),
	)
	return s.client.post(ctx, "/v1/customer-handoffs", body, "")
}

// RevokeHandoffs signs a customer out of your ticket site and ends their unused
// links. Name the customer by MemberID or by Email. It is single-attempt.
func (s *CustomersService) RevokeHandoffs(
	ctx context.Context, p CustomerHandoffRevokeParams,
) (map[string]any, error) {
	return s.client.post(ctx, "/v1/customer-handoffs/revoke",
		params("memberId", stringOrNil(p.MemberID), "email", stringOrNil(p.Email)), "")
}
