package lettermint

import (
	"context"
	"iter"
)

// RoutesService manages the routes of a project. Needs a team token.
type RoutesService struct {
	service
	// InboundRules manages the inbound rules of an inbound route.
	InboundRules *InboundRulesService
}

// List returns one page of the routes of a project. Pass nil for no query
// parameters.
func (s *RoutesService) List(ctx context.Context, projectID string, query *ListRoutesQuery, options ...RequestOption) (*ListRoutesResponse, error) {
	return callJSON[ListRoutesResponse](ctx, s.t, opListRoutes, callArgs{label: "Routes.List", path: []string{projectID}, query: query, options: requestOptions(options)})
}

// Iterate yields every route of a project, following next_cursor.
func (s *RoutesService) Iterate(ctx context.Context, projectID string, query *ListRoutesQuery, options ...RequestOption) iter.Seq2[RouteListData, error] {
	return iterate[RouteListData](ctx, s.t, opListRoutes, callArgs{label: "Routes.Iterate", path: []string{projectID}, query: query, options: requestOptions(options)})
}

// Create adds a route to a project.
func (s *RoutesService) Create(ctx context.Context, projectID string, body StoreRouteData, options ...RequestOption) (*RouteMutationResponse, error) {
	return callJSON[RouteMutationResponse](ctx, s.t, opCreateRoute, callArgs{label: "Routes.Create", path: []string{projectID}, body: body, options: requestOptions(options)})
}

// Retrieve returns a route. Pass nil for no query parameters.
func (s *RoutesService) Retrieve(ctx context.Context, routeID string, query *GetRouteQuery, options ...RequestOption) (*RouteData, error) {
	return callJSON[RouteData](ctx, s.t, opGetRoute, callArgs{label: "Routes.Retrieve", path: []string{routeID}, query: query, options: requestOptions(options)})
}

// Update changes a route.
func (s *RoutesService) Update(ctx context.Context, routeID string, body UpdateRouteData, options ...RequestOption) (*RouteMutationResponse, error) {
	return callJSON[RouteMutationResponse](ctx, s.t, opUpdateRoute, callArgs{label: "Routes.Update", path: []string{routeID}, body: body, options: requestOptions(options)})
}

// Delete removes a route.
func (s *RoutesService) Delete(ctx context.Context, routeID string, options ...RequestOption) (*MessageResponse, error) {
	return callJSON[MessageResponse](ctx, s.t, opDeleteRoute, callArgs{label: "Routes.Delete", path: []string{routeID}, options: requestOptions(options)})
}

// VerifyInboundDomain checks the DNS records of the route's inbound domain.
func (s *RoutesService) VerifyInboundDomain(ctx context.Context, routeID string, options ...RequestOption) (*InboundDomainVerificationResponse, error) {
	return callJSON[InboundDomainVerificationResponse](ctx, s.t, opVerifyRouteInboundDomain, callArgs{label: "Routes.VerifyInboundDomain", path: []string{routeID}, options: requestOptions(options)})
}

// InboundRulesService manages the inbound rules of an inbound route. A rule
// applies one action (allow, quarantine or reject) to messages whose From
// address matches one of its senders: an email address, or a domain together
// with its subdomains. Rules are checked in order, and the first matching rule
// decides. Messages that no rule matches follow the route's
// InboundUnmatchedAction. Needs a team token.
type InboundRulesService struct{ service }

// List returns the inbound rules of a route, in the order they are checked.
// The list is not paginated: a route has at most 50 rules.
func (s *InboundRulesService) List(ctx context.Context, routeID string, options ...RequestOption) (*InboundRuleListResponse, error) {
	return callJSON[InboundRuleListResponse](ctx, s.t, opListRouteInboundRules, callArgs{label: "Routes.InboundRules.List", path: []string{routeID}, options: requestOptions(options)})
}

// Create adds an inbound rule to a route. Action and Senders (1 to 1,000
// email addresses or domains) are required. Position places the rule, from 1
// (checked first); leave it nil to put the rule below the other rules.
//
// InboundRuleActionAllow skips the spam threshold, but only for senders that
// pass DMARC, or aligned DKIM or SPF. InboundRuleActionQuarantine holds the
// message in quarantine. InboundRuleActionReject refuses the message during
// the SMTP transaction with a 550 reply; it is not stored or billed. The API
// answers 422 (a *ValidationError) when a sender is already in another rule
// with the same action.
func (s *InboundRulesService) Create(ctx context.Context, routeID string, body CreateInboundRuleRequest, options ...RequestOption) (*InboundRuleMutationResponse, error) {
	return callJSON[InboundRuleMutationResponse](ctx, s.t, opCreateRouteInboundRule, callArgs{label: "Routes.InboundRules.Create", path: []string{routeID}, body: body, options: requestOptions(options)})
}

// Update changes an inbound rule (HTTP PATCH). Fields left nil stay
// unchanged. Senders replaces the rule's senders. A new Position moves the
// other rules to make room.
func (s *InboundRulesService) Update(ctx context.Context, routeID, ruleID string, body UpdateInboundRuleRequest, options ...RequestOption) (*InboundRuleMutationResponse, error) {
	return callJSON[InboundRuleMutationResponse](ctx, s.t, opUpdateRouteInboundRule, callArgs{label: "Routes.InboundRules.Update", path: []string{routeID, ruleID}, body: body, options: requestOptions(options)})
}

// Delete removes an inbound rule from a route.
func (s *InboundRulesService) Delete(ctx context.Context, routeID, ruleID string, options ...RequestOption) (*MessageResponse, error) {
	return callJSON[MessageResponse](ctx, s.t, opDeleteRouteInboundRule, callArgs{label: "Routes.InboundRules.Delete", path: []string{routeID, ruleID}, options: requestOptions(options)})
}
