package lettermint

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"sort"
	"strings"
	"testing"
)

var testIDs = map[string]string{
	"domainId":      "domain/1",
	"recordId":      "record 1",
	"messageId":     "message?1",
	"projectId":     "project#1",
	"routeId":       "route_1",
	"suppressionId": "suppression_1",
	"userId":        "user/id",
	"webhookId":     "webhook_1",
	"deliveryId":    "delivery_1",
	"inviteId":      "invite/1",
	"roleId":        "role/1",
	"tokenId":       "token/1",
	"ruleId":        "rule/1",
}

func id(name string) string { return testIDs[name] }

// operationCalls calls every operation of the API through its public method.
func operationCalls() map[operationKey]func(context.Context, *Client) error {
	return map[operationKey]func(context.Context, *Client) error{
		opDeleteDomain: func(ctx context.Context, c *Client) error {
			_, err := c.Domains.Delete(ctx, id("domainId"))
			return err
		},
		opDeleteProject: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.Delete(ctx, id("projectId"))
			return err
		},
		opDeleteReportForwarding: func(ctx context.Context, c *Client) error {
			return c.Projects.ReportForwarding.Delete(ctx, id("projectId"))
		},
		opDeleteRoute: func(ctx context.Context, c *Client) error { _, err := c.Routes.Delete(ctx, id("routeId")); return err },
		opDeleteSuppression: func(ctx context.Context, c *Client) error {
			_, err := c.Suppressions.Delete(ctx, id("suppressionId"))
			return err
		},
		opDeleteWebhook: func(ctx context.Context, c *Client) error {
			_, err := c.Webhooks.Delete(ctx, id("webhookId"))
			return err
		},
		opListBlockedFileTypes: func(ctx context.Context, c *Client) error { _, err := c.BlockedFileTypes(ctx); return err },
		opListDomains:          func(ctx context.Context, c *Client) error { _, err := c.Domains.List(ctx, nil); return err },
		opGetDomain: func(ctx context.Context, c *Client) error {
			_, err := c.Domains.Retrieve(ctx, id("domainId"), nil)
			return err
		},
		opListMessages: func(ctx context.Context, c *Client) error { _, err := c.Messages.List(ctx, nil); return err },
		opGetMessage: func(ctx context.Context, c *Client) error {
			_, err := c.Messages.Retrieve(ctx, id("messageId"))
			return err
		},
		opListMessageEvents: func(ctx context.Context, c *Client) error {
			_, err := c.Messages.Events(ctx, id("messageId"), nil)
			return err
		},
		opGetMessageHtml: func(ctx context.Context, c *Client) error {
			_, err := c.Messages.HTML(ctx, id("messageId"))
			return err
		},
		opGetMessageSource: func(ctx context.Context, c *Client) error {
			_, err := c.Messages.Source(ctx, id("messageId"))
			return err
		},
		opGetMessageText: func(ctx context.Context, c *Client) error {
			_, err := c.Messages.Text(ctx, id("messageId"))
			return err
		},
		opPing:         func(ctx context.Context, c *Client) error { _, err := c.Ping(ctx); return err },
		opListProjects: func(ctx context.Context, c *Client) error { _, err := c.Projects.List(ctx, nil); return err },
		opGetProject: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.Retrieve(ctx, id("projectId"), nil)
			return err
		},
		opGetReportForwarding: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.ReportForwarding.Retrieve(ctx, id("projectId"))
			return err
		},
		opGetProjectTrackingDomain: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.TrackingDomain.Retrieve(ctx, id("projectId"))
			return err
		},
		opUpdateProjectTrackingDomain: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.TrackingDomain.Update(ctx, id("projectId"), UpdateProjectTrackingDomainData{Domain: "track.example.test"})
			return err
		},
		opDeleteProjectTrackingDomain: func(ctx context.Context, c *Client) error {
			return c.Projects.TrackingDomain.Delete(ctx, id("projectId"))
		},
		opVerifyProjectTrackingDomain: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.TrackingDomain.Verify(ctx, id("projectId"))
			return err
		},
		opListRoutes: func(ctx context.Context, c *Client) error {
			_, err := c.Routes.List(ctx, id("projectId"), nil)
			return err
		},
		opGetRoute: func(ctx context.Context, c *Client) error {
			_, err := c.Routes.Retrieve(ctx, id("routeId"), nil)
			return err
		},
		opGetStats: func(ctx context.Context, c *Client) error {
			_, err := c.Stats.Retrieve(ctx, GetStatsQuery{From: "2026-01-01", To: "2026-01-31"})
			return err
		},
		opListSuppressions: func(ctx context.Context, c *Client) error { _, err := c.Suppressions.List(ctx, nil); return err },
		opGetTeam:          func(ctx context.Context, c *Client) error { _, err := c.Team.Retrieve(ctx, nil); return err },
		opListTeamMembers:  func(ctx context.Context, c *Client) error { _, err := c.Team.Members.List(ctx, nil); return err },
		opGetTeamMember: func(ctx context.Context, c *Client) error {
			_, err := c.Team.Members.Retrieve(ctx, id("userId"))
			return err
		},
		opListTeamRoles: func(ctx context.Context, c *Client) error { _, err := c.Team.Roles(ctx); return err },
		opGetTeamUsage:  func(ctx context.Context, c *Client) error { _, err := c.Team.Usage(ctx); return err },
		opListWebhooks:  func(ctx context.Context, c *Client) error { _, err := c.Webhooks.List(ctx, nil); return err },
		opGetWebhook: func(ctx context.Context, c *Client) error {
			_, err := c.Webhooks.Retrieve(ctx, id("webhookId"))
			return err
		},
		opListWebhookDeliveries: func(ctx context.Context, c *Client) error {
			_, err := c.Webhooks.Deliveries.List(ctx, id("webhookId"), nil)
			return err
		},
		opGetWebhookDelivery: func(ctx context.Context, c *Client) error {
			_, err := c.Webhooks.Deliveries.Retrieve(ctx, id("webhookId"), id("deliveryId"))
			return err
		},
		opRetryWebhookDelivery: func(ctx context.Context, c *Client) error {
			_, err := c.Webhooks.Deliveries.Retry(ctx, id("webhookId"), id("deliveryId"))
			return err
		},
		opRescheduleMessage: func(ctx context.Context, c *Client) error {
			_, err := c.Messages.Reschedule(ctx, id("messageId"), RescheduleMessageRequest{ScheduledAt: "2026-10-01T09:00:00Z"})
			return err
		},
		opQueryAnalytics: func(ctx context.Context, c *Client) error {
			_, err := c.Analytics(ctx, AnalyticsQuery{Metrics: []AnalyticsMetric{AnalyticsMetricAccepted}})
			return err
		},
		opCreateDomain: func(ctx context.Context, c *Client) error {
			_, err := c.Domains.Create(ctx, StoreDomainData{Domain: "example.test"})
			return err
		},
		opVerifyDomainDnsRecords: func(ctx context.Context, c *Client) error {
			_, err := c.Domains.VerifyDNSRecords(ctx, id("domainId"))
			return err
		},
		opVerifyDomainDnsRecord: func(ctx context.Context, c *Client) error {
			_, err := c.Domains.VerifyDNSRecord(ctx, id("domainId"), id("recordId"))
			return err
		},
		opCancelScheduledMessage: func(ctx context.Context, c *Client) error {
			_, err := c.Messages.Cancel(ctx, id("messageId"))
			return err
		},
		opProcessInboundMessage: func(ctx context.Context, c *Client) error {
			_, err := c.Messages.Process(ctx, id("messageId"))
			return err
		},
		opResendMessage: func(ctx context.Context, c *Client) error {
			_, err := c.Messages.Resend(ctx, id("messageId"), ResendMessageRequest{})
			return err
		},
		opCreateProject: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.Create(ctx, StoreProjectData{Name: "Production"})
			return err
		},
		opResendReportForwardingCode: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.ReportForwarding.ResendCode(ctx, id("projectId"))
			return err
		},
		opVerifyReportForwarding: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.ReportForwarding.Verify(ctx, id("projectId"), VerifyReportForwardingRequest{Code: "123456"})
			return err
		},
		opListProjectApiTokens: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.APITokens.List(ctx, id("projectId"), nil)
			return err
		},
		opCreateProjectApiToken: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.APITokens.Create(ctx, id("projectId"), StoreProjectApiTokenData{Name: "Production server"})
			return err
		},
		opDeleteProjectApiToken: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.APITokens.Delete(ctx, id("projectId"), id("tokenId"))
			return err
		},
		opRotateProjectToken: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.RotateToken(ctx, id("projectId")) //nolint:staticcheck // the deprecated endpoint is still callable
			return err
		},
		opCreateRoute: func(ctx context.Context, c *Client) error {
			_, err := c.Routes.Create(ctx, id("projectId"), StoreRouteData{Name: "Inbound", RouteType: RouteTypeInbound})
			return err
		},
		opListRouteInboundRules: func(ctx context.Context, c *Client) error {
			_, err := c.Routes.InboundRules.List(ctx, id("routeId"))
			return err
		},
		opCreateRouteInboundRule: func(ctx context.Context, c *Client) error {
			_, err := c.Routes.InboundRules.Create(ctx, id("routeId"), CreateInboundRuleRequest{Action: InboundRuleActionReject, Senders: []string{"example.test"}})
			return err
		},
		opUpdateRouteInboundRule: func(ctx context.Context, c *Client) error {
			_, err := c.Routes.InboundRules.Update(ctx, id("routeId"), id("ruleId"), UpdateInboundRuleRequest{Position: Ptr(1)})
			return err
		},
		opDeleteRouteInboundRule: func(ctx context.Context, c *Client) error {
			_, err := c.Routes.InboundRules.Delete(ctx, id("routeId"), id("ruleId"))
			return err
		},
		opVerifyRouteInboundDomain: func(ctx context.Context, c *Client) error {
			_, err := c.Routes.VerifyInboundDomain(ctx, id("routeId"))
			return err
		},
		opSendMail: func(ctx context.Context, c *Client) error { _, err := c.Emails.Send(ctx, minimal()); return err },
		opSendBatchMail: func(ctx context.Context, c *Client) error {
			_, err := c.Emails.SendBatch(ctx, []SendMailRequest{minimal()})
			return err
		},
		opCreateSuppressions: func(ctx context.Context, c *Client) error {
			_, err := c.Suppressions.Create(ctx, StoreSuppressionData{Reason: SuppressionCreateReasonManual, Scope: SuppressionCreateScopeTeam, Emails: Value([]string{"blocked@example.test"})})
			return err
		},
		opCreateWebhook: func(ctx context.Context, c *Client) error {
			_, err := c.Webhooks.Create(ctx, StoreWebhookData{Name: "Hook", URL: "https://example.test/hook", Events: []WebhookEvent{WebhookEventMessageSent}})
			return err
		},
		opRegenerateWebhookSecret: func(ctx context.Context, c *Client) error {
			_, err := c.Webhooks.RegenerateSecret(ctx, id("webhookId"))
			return err
		},
		opTestWebhook: func(ctx context.Context, c *Client) error {
			_, err := c.Webhooks.TestEvent(ctx, id("webhookId"), TestWebhookData{})
			return err
		},
		opReactivateDomain: func(ctx context.Context, c *Client) error {
			_, err := c.Domains.Reactivate(ctx, id("domainId"))
			return err
		},
		opStartDomainDkimUpgrade: func(ctx context.Context, c *Client) error {
			_, err := c.Domains.StartDkimUpgrade(ctx, id("domainId"))
			return err
		},
		opCancelDomainDkimUpgrade: func(ctx context.Context, c *Client) error {
			_, err := c.Domains.CancelDkimUpgrade(ctx, id("domainId"))
			return err
		},
		opActivateDomainDkimUpgrade: func(ctx context.Context, c *Client) error {
			_, err := c.Domains.ActivateDkimUpgrade(ctx, id("domainId"))
			return err
		},
		opRotateDomainDkimKey: func(ctx context.Context, c *Client) error {
			_, err := c.Domains.RotateDkimKey(ctx, id("domainId"))
			return err
		},
		opUpdateDomainProjects: func(ctx context.Context, c *Client) error {
			_, err := c.Domains.UpdateProjects(ctx, id("domainId"), UpdateDomainProjectsData{ProjectIDs: []string{"p"}})
			return err
		},
		opUpdateProject: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.Update(ctx, id("projectId"), UpdateProjectData{Name: Value("Renamed")})
			return err
		},
		opUpdateReportForwarding: func(ctx context.Context, c *Client) error {
			_, err := c.Projects.ReportForwarding.Update(ctx, id("projectId"), ReportForwardingRequest{Destination: "reports@example.test"})
			return err
		},
		opUpdateRoute: func(ctx context.Context, c *Client) error {
			_, err := c.Routes.Update(ctx, id("routeId"), UpdateRouteData{Name: Value("Renamed")})
			return err
		},
		opUpdateTeam: func(ctx context.Context, c *Client) error {
			_, err := c.Team.Update(ctx, UpdateTeamData{Name: Ptr("Acme")})
			return err
		},
		opUpdateTeamMemberAssignment: func(ctx context.Context, c *Client) error {
			_, err := c.Team.Members.UpdateAssignment(ctx, id("userId"), UpdateTeamMemberAssignmentData{RoleID: "role_1", ProjectAccess: UpdateTeamMemberAssignmentDataProjectAccess{Scope: ProjectAccessScopeAll}})
			return err
		},
		opListTeamInvites: func(ctx context.Context, c *Client) error { _, err := c.Team.Invites.List(ctx, nil); return err },
		opGetTeamInvite: func(ctx context.Context, c *Client) error {
			_, err := c.Team.Invites.Retrieve(ctx, id("inviteId"))
			return err
		},
		opCreateTeamInvite: func(ctx context.Context, c *Client) error {
			_, err := c.Team.Invites.Create(ctx, CreateTeamInviteData{Email: "jane@example.test", RoleID: "role_1", ProjectAccess: CreateTeamInviteDataProjectAccess{Scope: ProjectAccessScopeAll}})
			return err
		},
		opUpdateTeamInvite: func(ctx context.Context, c *Client) error {
			_, err := c.Team.Invites.Update(ctx, id("inviteId"), UpdateTeamInviteData{Email: "jane@example.test", RoleID: "role_1", ProjectAccess: UpdateTeamInviteDataProjectAccess{Scope: ProjectAccessScopeAll}})
			return err
		},
		opDeleteTeamInvite: func(ctx context.Context, c *Client) error {
			_, err := c.Team.Invites.Revoke(ctx, id("inviteId"))
			return err
		},
		opGetTeamRole: func(ctx context.Context, c *Client) error {
			_, err := c.Team.RetrieveRole(ctx, id("roleId"))
			return err
		},
		opCreateTeamRole: func(ctx context.Context, c *Client) error {
			_, err := c.Team.CreateRole(ctx, CreateTeamRoleData{Name: "Support", Permissions: []RbacPermission{RbacPermissionMembersRead}})
			return err
		},
		opUpdateTeamRole: func(ctx context.Context, c *Client) error {
			_, err := c.Team.UpdateRole(ctx, id("roleId"), UpdateTeamRoleData{Name: "Support", Permissions: []RbacPermission{RbacPermissionMembersRead}})
			return err
		},
		opDeleteTeamRole: func(ctx context.Context, c *Client) error {
			_, err := c.Team.DeleteRole(ctx, id("roleId"), nil)
			return err
		},
		opDuplicateTeamRole: func(ctx context.Context, c *Client) error {
			_, err := c.Team.DuplicateRole(ctx, id("roleId"), DuplicateTeamRoleData{Name: "Support copy"})
			return err
		},
		opListTeamApiTokens: func(ctx context.Context, c *Client) error { _, err := c.Team.APITokens.List(ctx, nil); return err },
		opCreateTeamApiToken: func(ctx context.Context, c *Client) error {
			_, err := c.Team.APITokens.Create(ctx, StoreTeamApiTokenData{Name: "Deploy", Abilities: []string{"read:domains"}})
			return err
		},
		opUpdateTeamApiToken: func(ctx context.Context, c *Client) error {
			_, err := c.Team.APITokens.Update(ctx, id("tokenId"), UpdateTeamApiTokenData{Name: Ptr("Deploy")})
			return err
		},
		opDeleteTeamApiToken: func(ctx context.Context, c *Client) error {
			_, err := c.Team.APITokens.Delete(ctx, id("tokenId"))
			return err
		},
		opDeleteTeamMember: func(ctx context.Context, c *Client) error {
			_, err := c.Team.Members.Remove(ctx, id("userId"))
			return err
		},
		opUpdateWebhook: func(ctx context.Context, c *Client) error {
			_, err := c.Webhooks.Update(ctx, id("webhookId"), UpdateWebhookData{BasicAuth: Null[WebhookBasicAuthData]()})
			return err
		},
	}
}

func responseFor(key operationKey) *http.Response {
	op := operations[key]
	switch op.Response.Type {
	case "empty":
		return rawResponse(204, "")
	case "text":
		return rawResponse(200, "pong", "Content-Type", "text/plain")
	case "SendBatchMailResponse":
		return jsonResponse(op.Response.Status[0], []any{})
	}
	if op.Pagination != nil {
		return jsonResponse(op.Response.Status[0], map[string]any{"data": []any{}, "next_cursor": nil})
	}
	return jsonResponse(op.Response.Status[0], map[string]any{})
}

func TestEveryOperationHasAMethod(t *testing.T) {
	calls := operationCalls()
	if len(operations) != 91 || len(calls) != len(operations) {
		t.Fatalf("%d operations, %d calls", len(operations), len(calls))
	}
	keys := make([]string, 0, len(operations))
	for key := range operations {
		keys = append(keys, string(key))
	}
	sort.Strings(keys)
	for _, k := range keys {
		key := operationKey(k)
		call, ok := calls[key]
		if !ok {
			t.Errorf("%s has no SDK method", key)
			continue
		}
		t.Run(k, func(t *testing.T) {
			op := operations[key]
			client, fake := newTestClient(t, func(recorded, int) *http.Response { return responseFor(key) })
			if err := call(context.Background(), client); err != nil {
				t.Fatal(err)
			}
			requests := fake.all()
			if len(requests) != 1 {
				t.Fatalf("%d requests", len(requests))
			}
			r := requests[0]
			path := op.Path
			for _, name := range op.PathParams {
				path = strings.Replace(path, "{"+name+"}", encodeURIComponent(testIDs[name]), 1)
			}
			if r.Method != op.Method || r.Path() != path {
				t.Fatalf("%s %s, want %s %s", r.Method, r.Path(), op.Method, path)
			}
			if op.Auth == authSending {
				if r.Header.Get("x-lettermint-token") != sendingFixture || r.Header.Get("Authorization") != "" {
					t.Fatal(r.Header)
				}
			} else if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" {
				t.Fatal(r.Header)
			}
			if (op.Request != nil) != (len(r.RawBody) > 0) {
				t.Fatalf("request body %q for %v", r.RawBody, op.Request)
			}
		})
	}
}

func TestRequestBodies(t *testing.T) {
	client, fake := newTestClient(t, func(recorded, int) *http.Response { return jsonResponse(200, map[string]any{}) })
	ctx := context.Background()
	if _, err := client.Webhooks.Update(ctx, "w", UpdateWebhookData{BasicAuth: Null[WebhookBasicAuthData](), ProjectIDs: []string{}, Enabled: Ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Webhooks.Update(ctx, "w", UpdateWebhookData{BasicAuth: Value(WebhookBasicAuthData{Username: "u", Password: "p"})}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Webhooks.Update(ctx, "w", UpdateWebhookData{Name: Ptr("Renamed")}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Messages.Process(ctx, "m", WithIdempotencyKey("process-1")); err != nil {
		t.Fatal(err)
	}
	requests := fake.all()
	for i, want := range []string{
		`{"enabled":false,"project_ids":[],"basic_auth":null}`,
		`{"basic_auth":{"username":"u","password":"p"}}`,
		`{"name":"Renamed"}`,
	} {
		if string(requests[i].RawBody) != want {
			t.Errorf("%d: %s, want %s", i, requests[i].RawBody, want)
		}
	}
	if requests[3].Header.Get("Idempotency-Key") != "process-1" || len(requests[3].RawBody) != 0 {
		t.Fatal(requests[3].Header)
	}
}

func TestMessagesResend(t *testing.T) {
	client, fake := newTestClient(t, func(recorded, int) *http.Response {
		return jsonResponse(202, map[string]any{"message_id": "msg_new", "status": "pending"})
	})
	ctx := context.Background()
	resp, err := client.Messages.Resend(ctx, "msg/1", ResendMessageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.MessageID != "msg_new" || resp.Status != "pending" {
		t.Fatalf("%+v", resp)
	}
	if _, err := client.Messages.Resend(ctx, "msg/1", ResendMessageRequest{Recipients: []string{"jane@example.test", "john@example.test"}}, WithIdempotencyKey("resend-1")); err != nil {
		t.Fatal(err)
	}
	requests := fake.all()
	for _, r := range requests {
		if r.Method != "POST" || r.URL.String() != "https://api.lettermint.co/v1/messages/msg%2F1/resend" {
			t.Fatal(r.Method, r.URL)
		}
		if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" || r.Header.Get("Content-Type") != "application/json" {
			t.Fatal(r.Header)
		}
	}
	if string(requests[0].RawBody) != `{}` || requests[0].Header.Get("Idempotency-Key") != "" {
		t.Fatal(string(requests[0].RawBody), requests[0].Header)
	}
	if string(requests[1].RawBody) != `{"recipients":["jane@example.test","john@example.test"]}` || requests[1].Header.Get("Idempotency-Key") != "resend-1" {
		t.Fatal(string(requests[1].RawBody), requests[1].Header)
	}

	// Without a team token it uses the sending token.
	sendingFake := &fakeTransport{handle: func(recorded, int) *http.Response {
		return jsonResponse(202, map[string]any{"message_id": "msg_new", "status": "pending"})
	}}
	sendingOnly, _ := New(WithSendingToken(sendingFixture), WithHTTPClient(&http.Client{Transport: sendingFake}))
	if _, err := sendingOnly.Messages.Resend(ctx, "m", ResendMessageRequest{}); err != nil {
		t.Fatal(err)
	}
	if r := sendingFake.all()[0]; r.Header.Get("x-lettermint-token") != sendingFixture || r.Header.Get("Authorization") != "" {
		t.Fatal(r.Header)
	}

	// An empty ID is rejected before a request.
	_, err = client.Messages.Resend(ctx, "", ResendMessageRequest{})
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Messages.Resend: messageId must be a non-empty string") {
		t.Fatal(err)
	}
	if len(fake.all()) != 2 {
		t.Fatal(len(fake.all()))
	}
}

func TestMessagesResendGoneIsAnAPIError(t *testing.T) {
	client, _ := newTestClient(t, func(recorded, int) *http.Response {
		return jsonResponse(410, map[string]any{"error": map[string]any{"code": "MESSAGE_CONTENT_UNAVAILABLE", "message": "The content of this message is no longer retained."}})
	})
	_, err := client.Messages.Resend(context.Background(), "m", ResendMessageRequest{})
	apiErr := mustAs[*APIError](t, err)
	if apiErr.Status != 410 || apiErr.Code != "MESSAGE_CONTENT_UNAVAILABLE" || apiErr.Message != "The content of this message is no longer retained." {
		t.Fatalf("%+v", apiErr)
	}
	if _, ok := err.(*APIError); !ok {
		t.Fatalf("%T, want *APIError", err)
	}
}

func TestWebhookDeliveriesRetry(t *testing.T) {
	client, fake := newTestClient(t, func(recorded, int) *http.Response {
		return jsonResponse(202, map[string]any{"message": "The delivery is being retried.", "delivery_id": "delivery/1"})
	})
	ctx := context.Background()
	resp, err := client.Webhooks.Deliveries.Retry(ctx, "hook/1", "delivery/1")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Message != "The delivery is being retried." || resp.DeliveryID != "delivery/1" {
		t.Fatalf("%+v", resp)
	}
	r := fake.all()[0]
	if r.Method != "POST" || r.URL.String() != "https://api.lettermint.co/v1/webhooks/hook%2F1/deliveries/delivery%2F1/retry" {
		t.Fatal(r.Method, r.URL)
	}
	if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" {
		t.Fatal(r.Header)
	}
	if len(r.RawBody) != 0 || r.Header.Get("Content-Type") != "" || r.Header.Get("Idempotency-Key") != "" {
		t.Fatal(string(r.RawBody), r.Header)
	}

	// Empty IDs are rejected before a request.
	_, err = client.Webhooks.Deliveries.Retry(ctx, "", "d")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Webhooks.Deliveries.Retry: webhookId must be a non-empty string") {
		t.Fatal(err)
	}
	_, err = client.Webhooks.Deliveries.Retry(ctx, "w", "")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Webhooks.Deliveries.Retry: deliveryId must be a non-empty string") {
		t.Fatal(err)
	}
	if len(fake.all()) != 1 {
		t.Fatal(len(fake.all()))
	}
}

func TestWebhookDeliveriesRetryConflict(t *testing.T) {
	client, _ := newTestClient(t, func(recorded, int) *http.Response {
		return jsonResponse(409, map[string]any{"error": map[string]any{"code": "WEBHOOK_DELIVERY_NOT_RETRYABLE", "message": "This delivery cannot be retried."}})
	})
	_, err := client.Webhooks.Deliveries.Retry(context.Background(), "w", "d")
	mustAs[*ConflictError](t, err)
	apiErr := mustAs[*APIError](t, err)
	if apiErr.Status != 409 || apiErr.Code != "WEBHOOK_DELIVERY_NOT_RETRYABLE" || apiErr.Message != "This delivery cannot be retried." {
		t.Fatalf("%+v", apiErr)
	}
}

func TestWebhookDeliveryNextRetryAt(t *testing.T) {
	bodies := []map[string]any{
		{"id": "d1", "next_retry_at": "2026-10-18T09:00:00Z"},
		{"id": "d2", "next_retry_at": nil},
		{"id": "d3"},
	}
	client, _ := newTestClient(t, func(_ recorded, i int) *http.Response { return jsonResponse(200, bodies[i]) })
	ctx := context.Background()
	scheduled, err := client.Webhooks.Deliveries.Retrieve(ctx, "w", "d1")
	if err != nil {
		t.Fatal(err)
	}
	if at, ok := scheduled.NextRetryAt.Get(); !ok || at != "2026-10-18T09:00:00Z" {
		t.Fatalf("%+v", scheduled.NextRetryAt)
	}
	none, err := client.Webhooks.Deliveries.Retrieve(ctx, "w", "d2")
	if err != nil {
		t.Fatal(err)
	}
	if !none.NextRetryAt.IsNull() {
		t.Fatalf("%+v", none.NextRetryAt)
	}
	absent, err := client.Webhooks.Deliveries.Retrieve(ctx, "w", "d3")
	if err != nil {
		t.Fatal(err)
	}
	if absent.NextRetryAt.IsSet() {
		t.Fatalf("%+v", absent.NextRetryAt)
	}
}

func TestTeamInvites(t *testing.T) {
	invite := map[string]any{
		"id":    "invite/1",
		"email": "jane@example.test",
		"role":  map[string]any{"id": "role_1", "name": "Developer"},
		"project_access": map[string]any{
			"scope":    "selected",
			"projects": []any{map[string]any{"id": "project_1", "name": "Production"}},
		},
		"created_at": "2026-10-20T09:00:00Z",
	}
	client, fake := newTestClient(t, func(r recorded, _ int) *http.Response {
		switch {
		case r.Method == "GET" && r.Path() == "/team/invites":
			return jsonResponse(200, map[string]any{"data": []any{invite}, "next_cursor": nil})
		case r.Method == "POST":
			return jsonResponse(201, invite)
		case r.Method == "DELETE":
			return jsonResponse(200, map[string]any{"message": "The invite has been revoked."})
		}
		return jsonResponse(200, invite)
	})
	ctx := context.Background()

	created, err := client.Team.Invites.Create(ctx, CreateTeamInviteData{
		Email:         "jane@example.test",
		RoleID:        "role_1",
		ProjectAccess: CreateTeamInviteDataProjectAccess{Scope: ProjectAccessScopeSelected, ProjectIDs: []string{"project_1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != "invite/1" || created.Email != "jane@example.test" || created.Role.ID != "role_1" || created.Role.Name != "Developer" || created.CreatedAt != "2026-10-20T09:00:00Z" {
		t.Fatalf("%+v", created)
	}
	if created.ProjectAccess.Scope != ProjectAccessScopeSelected || len(created.ProjectAccess.Projects) != 1 || created.ProjectAccess.Projects[0].Name != "Production" {
		t.Fatalf("%+v", created.ProjectAccess)
	}
	page, err := client.Team.Invites.List(ctx, &ListTeamInvitesQuery{PageSize: 10, PageCursor: "abc"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 || page.Data[0].Email != "jane@example.test" || page.NextCursor != nil {
		t.Fatalf("%+v", page)
	}
	retrieved, err := client.Team.Invites.Retrieve(ctx, "invite/1")
	if err != nil {
		t.Fatal(err)
	}
	if retrieved.ID != "invite/1" {
		t.Fatalf("%+v", retrieved)
	}
	updated, err := client.Team.Invites.Update(ctx, "invite/1", UpdateTeamInviteData{
		Email:         "john@example.test",
		RoleID:        "role_2",
		ProjectAccess: UpdateTeamInviteDataProjectAccess{Scope: ProjectAccessScopeAll},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Role.Name != "Developer" {
		t.Fatalf("%+v", updated)
	}
	revoked, err := client.Team.Invites.Revoke(ctx, "invite/1")
	if err != nil {
		t.Fatal(err)
	}
	if revoked.Message != "The invite has been revoked." {
		t.Fatalf("%+v", revoked)
	}

	requests := fake.all()
	want := []struct{ method, url, body string }{
		{"POST", "https://api.lettermint.co/v1/team/invites", `{"email":"jane@example.test","role_id":"role_1","project_access":{"scope":"selected","project_ids":["project_1"]}}`},
		{"GET", "https://api.lettermint.co/v1/team/invites?page%5Bsize%5D=10&page%5Bcursor%5D=abc", ""},
		{"GET", "https://api.lettermint.co/v1/team/invites/invite%2F1", ""},
		{"PUT", "https://api.lettermint.co/v1/team/invites/invite%2F1", `{"email":"john@example.test","role_id":"role_2","project_access":{"scope":"all"}}`},
		{"DELETE", "https://api.lettermint.co/v1/team/invites/invite%2F1", ""},
	}
	if len(requests) != len(want) {
		t.Fatal(len(requests))
	}
	for i, w := range want {
		r := requests[i]
		if r.Method != w.method || r.URL.String() != w.url || string(r.RawBody) != w.body {
			t.Errorf("%d: %s %s %s, want %s %s %s", i, r.Method, r.URL, r.RawBody, w.method, w.url, w.body)
		}
		if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" || r.Header.Get("Idempotency-Key") != "" {
			t.Errorf("%d: %v", i, r.Header)
		}
	}

	// Empty IDs are rejected before a request.
	_, err = client.Team.Invites.Retrieve(ctx, "")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Team.Invites.Retrieve: inviteId must be a non-empty string") {
		t.Fatal(err)
	}
	_, err = client.Team.Invites.Update(ctx, "", UpdateTeamInviteData{})
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Team.Invites.Update: inviteId must be a non-empty string") {
		t.Fatal(err)
	}
	_, err = client.Team.Invites.Revoke(ctx, "")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Team.Invites.Revoke: inviteId must be a non-empty string") {
		t.Fatal(err)
	}
	if len(fake.all()) != len(want) {
		t.Fatal(len(fake.all()))
	}

	// Without a team token, no request is sent.
	sendingOnly, _ := New(WithSendingToken(sendingFixture), WithHTTPClient(&http.Client{Transport: &fakeTransport{handle: func(recorded, int) *http.Response { return nil }}}))
	_, err = sendingOnly.Team.Invites.List(ctx, nil)
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Team.Invites.List needs a team token") {
		t.Fatal(err)
	}
}

func TestTeamInvitesErrors(t *testing.T) {
	responses := []*http.Response{
		jsonResponse(409, map[string]any{"error": map[string]any{"code": "stale_resource", "message": "The team has no free seat."}}),
		jsonResponse(422, map[string]any{"message": "The email field must be a valid email address.", "errors": map[string]any{"email": []any{"The email field must be a valid email address."}}}),
	}
	client, _ := newTestClient(t, func(_ recorded, i int) *http.Response { return responses[i] })
	ctx := context.Background()
	body := CreateTeamInviteData{Email: "jane@example.test", RoleID: "role_1", ProjectAccess: CreateTeamInviteDataProjectAccess{Scope: ProjectAccessScopeAll}}
	_, err := client.Team.Invites.Create(ctx, body)
	conflict := mustAs[*ConflictError](t, err)
	if conflict.Status != 409 || conflict.Code != "stale_resource" || conflict.Message != "The team has no free seat." {
		t.Fatalf("%+v", conflict)
	}
	_, err = client.Team.Invites.Update(ctx, "invite_1", UpdateTeamInviteData{Email: "not-an-email", RoleID: "role_1", ProjectAccess: UpdateTeamInviteDataProjectAccess{Scope: ProjectAccessScopeAll}})
	validation := mustAs[*ValidationError](t, err)
	if validation.Status != 422 || len(validation.Errors["email"]) != 1 {
		t.Fatalf("%+v", validation)
	}
}

func TestTeamRoles(t *testing.T) {
	role := func(description any) map[string]any {
		body := map[string]any{"id": "role/1", "name": "Support", "system_key": nil, "permissions": []any{"members:read", "messages:read"}, "assignable": true}
		if description != "absent" {
			body["description"] = description
		}
		return body
	}
	client, fake := newTestClient(t, func(r recorded, i int) *http.Response {
		switch {
		case r.Method == "DELETE":
			return jsonResponse(200, map[string]any{"message": "The role has been deleted."})
		case r.Method == "POST":
			return jsonResponse(201, role("Handles support tickets"))
		case i == 0:
			return jsonResponse(200, role("Handles support tickets"))
		case i == 1:
			return jsonResponse(200, role(nil))
		}
		return jsonResponse(200, role("absent"))
	})
	ctx := context.Background()

	described, err := client.Team.RetrieveRole(ctx, "role/1")
	if err != nil {
		t.Fatal(err)
	}
	if description, ok := described.Description.Get(); !ok || description != "Handles support tickets" {
		t.Fatalf("%+v", described.Description)
	}
	if described.ID != "role/1" || described.Name != "Support" || described.SystemKey != nil || !described.Assignable ||
		!reflect.DeepEqual(described.Permissions, []RbacPermission{RbacPermissionMembersRead, RbacPermissionMessagesRead}) {
		t.Fatalf("%+v", described)
	}
	undescribed, err := client.Team.RetrieveRole(ctx, "role/1")
	if err != nil {
		t.Fatal(err)
	}
	if !undescribed.Description.IsNull() {
		t.Fatalf("%+v", undescribed.Description)
	}
	absent, err := client.Team.UpdateRole(ctx, "role/1", UpdateTeamRoleData{Name: "Support", Description: Null[string](), Permissions: []RbacPermission{RbacPermissionMembersRead}})
	if err != nil {
		t.Fatal(err)
	}
	if absent.Description.IsSet() {
		t.Fatalf("%+v", absent.Description)
	}
	created, err := client.Team.CreateRole(ctx, CreateTeamRoleData{Name: "Support", Description: Value("Handles support tickets"), Permissions: []RbacPermission{RbacPermissionMembersRead, RbacPermissionMessagesRead}})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != "role/1" {
		t.Fatalf("%+v", created)
	}
	if _, err := client.Team.CreateRole(ctx, CreateTeamRoleData{Name: "Viewer", Permissions: []RbacPermission{}}); err != nil {
		t.Fatal(err)
	}
	duplicate, err := client.Team.DuplicateRole(ctx, "role/1", DuplicateTeamRoleData{Name: "Support copy"})
	if err != nil {
		t.Fatal(err)
	}
	if duplicate.Name != "Support" {
		t.Fatalf("%+v", duplicate)
	}
	if _, err := client.Team.DuplicateRole(ctx, "role/1", DuplicateTeamRoleData{Name: "Support copy", Description: Value("Copy")}); err != nil {
		t.Fatal(err)
	}
	deleted, err := client.Team.DeleteRole(ctx, "role/1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if deleted.Message != "The role has been deleted." {
		t.Fatalf("%+v", deleted)
	}
	if _, err := client.Team.DeleteRole(ctx, "role/1", &DeleteTeamRoleQuery{ReplacementRoleID: "role/2"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Team.DeleteRole(ctx, "role/1", &DeleteTeamRoleQuery{}); err != nil {
		t.Fatal(err)
	}

	requests := fake.all()
	want := []struct{ method, url, body string }{
		{"GET", "https://api.lettermint.co/v1/team/roles/role%2F1", ""},
		{"GET", "https://api.lettermint.co/v1/team/roles/role%2F1", ""},
		{"PUT", "https://api.lettermint.co/v1/team/roles/role%2F1", `{"name":"Support","description":null,"permissions":["members:read"]}`},
		{"POST", "https://api.lettermint.co/v1/team/roles", `{"name":"Support","description":"Handles support tickets","permissions":["members:read","messages:read"]}`},
		{"POST", "https://api.lettermint.co/v1/team/roles", `{"name":"Viewer","permissions":[]}`},
		{"POST", "https://api.lettermint.co/v1/team/roles/role%2F1/duplicate", `{"name":"Support copy"}`},
		{"POST", "https://api.lettermint.co/v1/team/roles/role%2F1/duplicate", `{"name":"Support copy","description":"Copy"}`},
		{"DELETE", "https://api.lettermint.co/v1/team/roles/role%2F1", ""},
		{"DELETE", "https://api.lettermint.co/v1/team/roles/role%2F1?replacement_role_id=role%2F2", ""},
		{"DELETE", "https://api.lettermint.co/v1/team/roles/role%2F1", ""},
	}
	if len(requests) != len(want) {
		t.Fatal(len(requests))
	}
	for i, w := range want {
		r := requests[i]
		if r.Method != w.method || r.URL.String() != w.url || string(r.RawBody) != w.body {
			t.Errorf("%d: %s %s %s, want %s %s %s", i, r.Method, r.URL, r.RawBody, w.method, w.url, w.body)
		}
		if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" || r.Header.Get("Idempotency-Key") != "" {
			t.Errorf("%d: %v", i, r.Header)
		}
	}

	// Empty IDs are rejected before a request.
	for label, call := range map[string]func() error{
		"Team.RetrieveRole":  func() error { _, err := client.Team.RetrieveRole(ctx, ""); return err },
		"Team.UpdateRole":    func() error { _, err := client.Team.UpdateRole(ctx, "", UpdateTeamRoleData{}); return err },
		"Team.DeleteRole":    func() error { _, err := client.Team.DeleteRole(ctx, "", nil); return err },
		"Team.DuplicateRole": func() error { _, err := client.Team.DuplicateRole(ctx, "", DuplicateTeamRoleData{}); return err },
	} {
		if err := call(); !strings.Contains(mustAs[*ConfigError](t, err).Message, label+": roleId must be a non-empty string") {
			t.Fatal(err)
		}
	}
	if len(fake.all()) != len(want) {
		t.Fatal(len(fake.all()))
	}
}

func TestTeamRolesConflict(t *testing.T) {
	client, _ := newTestClient(t, func(recorded, int) *http.Response {
		return jsonResponse(409, map[string]any{"error": map[string]any{"code": "built_in_role_immutable", "message": "Built-in roles cannot be changed."}})
	})
	_, err := client.Team.DeleteRole(context.Background(), "role_1", nil)
	conflict := mustAs[*ConflictError](t, err)
	if conflict.Status != 409 || conflict.Code != string(RbacConflictCodeBuiltInRoleImmutable) || conflict.Message != "Built-in roles cannot be changed." {
		t.Fatalf("%+v", conflict)
	}
}

func TestTeamMembersRemove(t *testing.T) {
	client, fake := newTestClient(t, func(recorded, int) *http.Response {
		return jsonResponse(200, map[string]any{"message": "The member has been removed from the team."})
	})
	ctx := context.Background()
	resp, err := client.Team.Members.Remove(ctx, "user/1")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Message != "The member has been removed from the team." {
		t.Fatalf("%+v", resp)
	}
	r := fake.all()[0]
	if r.Method != "DELETE" || r.URL.String() != "https://api.lettermint.co/v1/team/members/user%2F1" {
		t.Fatal(r.Method, r.URL)
	}
	if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" {
		t.Fatal(r.Header)
	}
	if len(r.RawBody) != 0 || r.Header.Get("Content-Type") != "" || r.Header.Get("Idempotency-Key") != "" {
		t.Fatal(string(r.RawBody), r.Header)
	}

	// An empty ID is rejected before a request.
	_, err = client.Team.Members.Remove(ctx, "")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Team.Members.Remove: userId must be a non-empty string") {
		t.Fatal(err)
	}
	if len(fake.all()) != 1 {
		t.Fatal(len(fake.all()))
	}
}

func TestTeamMembersRemoveConflict(t *testing.T) {
	client, _ := newTestClient(t, func(recorded, int) *http.Response {
		return jsonResponse(409, map[string]any{"error": map[string]any{"code": "owner_protected", "message": "The Owner cannot be removed."}})
	})
	_, err := client.Team.Members.Remove(context.Background(), "user_1")
	conflict := mustAs[*ConflictError](t, err)
	if conflict.Status != 409 || conflict.Code != string(RbacConflictCodeOwnerProtected) || conflict.Message != "The Owner cannot be removed." {
		t.Fatalf("%+v", conflict)
	}
}

func TestTeamMembersProjectFilter(t *testing.T) {
	client, fake := newTestClient(t, func(r recorded, i int) *http.Response {
		if i < 2 {
			return jsonResponse(200, map[string]any{"data": []any{map[string]any{"id": "user_1"}}, "next_cursor": "two"})
		}
		return jsonResponse(200, map[string]any{"data": []any{}, "next_cursor": nil})
	})
	ctx := context.Background()
	if _, err := client.Team.Members.List(ctx, &ListTeamMembersQuery{FilterProjectID: "8f8d5d2e-3b1c-4c8e-9f3a-1a2b3c4d5e6f", PageSize: 10}); err != nil {
		t.Fatal(err)
	}
	for _, err := range client.Team.Members.Iterate(ctx, &ListTeamMembersQuery{FilterProjectID: "8f8d5d2e-3b1c-4c8e-9f3a-1a2b3c4d5e6f"}) {
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := client.Team.Members.List(ctx, nil); err != nil {
		t.Fatal(err)
	}
	requests := fake.all()
	if got := requests[0].URL.String(); got != "https://api.lettermint.co/v1/team/members?page%5Bsize%5D=10&filter%5Bproject_id%5D=8f8d5d2e-3b1c-4c8e-9f3a-1a2b3c4d5e6f" {
		t.Fatal(got)
	}
	// Iterate keeps the filter on every page.
	for _, r := range requests[1:3] {
		if r.URL.Query().Get("filter[project_id]") != "8f8d5d2e-3b1c-4c8e-9f3a-1a2b3c4d5e6f" {
			t.Fatal(r.URL)
		}
	}
	if requests[2].URL.Query().Get("page[cursor]") != "two" {
		t.Fatal(requests[2].URL)
	}
	if len(requests) != 4 || requests[3].URL.RawQuery != "" {
		t.Fatal(requests[3].URL)
	}
}

func TestProjectAPITokens(t *testing.T) {
	token := map[string]any{
		"id":           "token/1",
		"project_id":   "project/1",
		"name":         "Production server",
		"short_token":  false,
		"created_via":  "api",
		"allowed_ips":  []any{},
		"last_used_at": nil,
		"created_at":   "2026-10-28T09:00:00Z",
	}
	created := map[string]any{}
	for key, value := range token {
		created[key] = value
	}
	created["token"] = "lm_secret_value"
	client, fake := newTestClient(t, func(r recorded, i int) *http.Response {
		switch {
		case r.Method == "GET":
			return jsonResponse(200, map[string]any{"data": []any{token}, "next_cursor": nil})
		case r.Method == "DELETE":
			return jsonResponse(200, map[string]any{"message": "The API token has been deleted."})
		case i == 0:
			return jsonResponse(201, map[string]any{
				"data":    created,
				"smtp":    map[string]any{"host": "smtp.lettermint.co", "ports": []any{465, 587}, "username": "lettermint"},
				"message": "The API token has been created.",
			})
		}
		return jsonResponse(201, map[string]any{"data": created, "smtp": nil, "message": "The API token has been created."})
	})
	ctx := context.Background()

	withSMTP, err := client.Projects.APITokens.Create(ctx, "project/1", StoreProjectApiTokenData{Name: "Production server"})
	if err != nil {
		t.Fatal(err)
	}
	if withSMTP.Data.ID != "token/1" || withSMTP.Data.ProjectID != "project/1" || withSMTP.Data.Token != "lm_secret_value" || withSMTP.Data.ShortToken ||
		withSMTP.Data.CreatedVia == nil || *withSMTP.Data.CreatedVia != ApiTokenSourceAPI || withSMTP.Message != "The API token has been created." {
		t.Fatalf("%+v", withSMTP)
	}
	if withSMTP.SMTP == nil || withSMTP.SMTP.Host != "smtp.lettermint.co" || !reflect.DeepEqual(withSMTP.SMTP.Ports, []int{465, 587}) || withSMTP.SMTP.Username != "lettermint" {
		t.Fatalf("%+v", withSMTP.SMTP)
	}
	withoutSMTP, err := client.Projects.APITokens.Create(ctx, "project/1", StoreProjectApiTokenData{Name: "Printer", ShortToken: Ptr(true)})
	if err != nil {
		t.Fatal(err)
	}
	if withoutSMTP.SMTP != nil || withoutSMTP.Data.Token != "lm_secret_value" {
		t.Fatalf("%+v", withoutSMTP)
	}
	page, err := client.Projects.APITokens.List(ctx, "project/1", &ListProjectApiTokensQuery{PageSize: 10, PageCursor: "abc", Sort: []ListProjectApiTokensQuerySortItem{ListProjectApiTokensQuerySortItemCreatedAtDesc}})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 || page.Data[0].Name != "Production server" || page.Data[0].LastUsedAt != nil || len(page.Data[0].AllowedIPs) != 0 || page.NextCursor != nil {
		t.Fatalf("%+v", page)
	}
	if _, err := client.Projects.APITokens.List(ctx, "project/1", nil); err != nil {
		t.Fatal(err)
	}
	deleted, err := client.Projects.APITokens.Delete(ctx, "project/1", "token/1")
	if err != nil {
		t.Fatal(err)
	}
	if deleted.Message != "The API token has been deleted." {
		t.Fatalf("%+v", deleted)
	}

	requests := fake.all()
	want := []struct{ method, url, body string }{
		{"POST", "https://api.lettermint.co/v1/projects/project%2F1/api-tokens", `{"name":"Production server"}`},
		{"POST", "https://api.lettermint.co/v1/projects/project%2F1/api-tokens", `{"name":"Printer","short_token":true}`},
		{"GET", "https://api.lettermint.co/v1/projects/project%2F1/api-tokens?page%5Bsize%5D=10&page%5Bcursor%5D=abc&sort=-created_at", ""},
		{"GET", "https://api.lettermint.co/v1/projects/project%2F1/api-tokens", ""},
		{"DELETE", "https://api.lettermint.co/v1/projects/project%2F1/api-tokens/token%2F1", ""},
	}
	if len(requests) != len(want) {
		t.Fatal(len(requests))
	}
	for i, w := range want {
		r := requests[i]
		if r.Method != w.method || r.URL.String() != w.url || string(r.RawBody) != w.body {
			t.Errorf("%d: %s %s %s, want %s %s %s", i, r.Method, r.URL, r.RawBody, w.method, w.url, w.body)
		}
		if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" || r.Header.Get("Idempotency-Key") != "" {
			t.Errorf("%d: %v", i, r.Header)
		}
	}

	// Empty IDs are rejected before a request.
	for label, call := range map[string]func() error{
		"Projects.APITokens.List: projectId": func() error { _, err := client.Projects.APITokens.List(ctx, "", nil); return err },
		"Projects.APITokens.Create: projectId": func() error {
			_, err := client.Projects.APITokens.Create(ctx, "", StoreProjectApiTokenData{Name: "x"})
			return err
		},
		"Projects.APITokens.Delete: projectId": func() error { _, err := client.Projects.APITokens.Delete(ctx, "", "t"); return err },
		"Projects.APITokens.Delete: tokenId":   func() error { _, err := client.Projects.APITokens.Delete(ctx, "p", ""); return err },
	} {
		if err := call(); !strings.Contains(mustAs[*ConfigError](t, err).Message, label+" must be a non-empty string") {
			t.Fatal(err)
		}
	}
	if len(fake.all()) != len(want) {
		t.Fatal(len(fake.all()))
	}

	// Without a team token, no request is sent.
	sendingOnly, _ := New(WithSendingToken(sendingFixture), WithHTTPClient(&http.Client{Transport: &fakeTransport{handle: func(recorded, int) *http.Response { return nil }}}))
	_, err = sendingOnly.Projects.APITokens.Create(ctx, "p", StoreProjectApiTokenData{Name: "x"})
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Projects.APITokens.Create needs a team token") {
		t.Fatal(err)
	}
}

func TestProjectAPITokensErrors(t *testing.T) {
	responses := []*http.Response{
		jsonResponse(422, map[string]any{"message": "The name field is required.", "errors": map[string]any{"name": []any{"The name field is required."}}}),
		jsonResponse(404, map[string]any{"message": "Not Found"}),
	}
	client, _ := newTestClient(t, func(_ recorded, i int) *http.Response { return responses[i] })
	ctx := context.Background()
	_, err := client.Projects.APITokens.Create(ctx, "p", StoreProjectApiTokenData{})
	validation := mustAs[*ValidationError](t, err)
	if validation.Status != 422 || len(validation.Errors["name"]) != 1 {
		t.Fatalf("%+v", validation)
	}
	_, err = client.Projects.APITokens.Delete(ctx, "p", "missing")
	notFound := mustAs[*NotFoundError](t, err)
	if notFound.Status != 404 {
		t.Fatalf("%+v", notFound)
	}
}

func TestTeamAPITokens(t *testing.T) {
	token := map[string]any{
		"id":           "token/1",
		"name":         "Deploy",
		"abilities":    []any{"read:domains", "read:messages"},
		"allowed_ips":  []any{"203.0.113.0/24"},
		"created_via":  "api",
		"expires_at":   "2026-12-31T23:59:59Z",
		"last_used_at": nil,
		"created_at":   "2026-10-28T09:00:00Z",
	}
	created := map[string]any{}
	for key, value := range token {
		created[key] = value
	}
	created["token"] = "lm_team_secret_value"
	client, fake := newTestClient(t, func(r recorded, _ int) *http.Response {
		switch r.Method {
		case "GET":
			return jsonResponse(200, map[string]any{"data": []any{token}, "next_cursor": nil})
		case "DELETE":
			return jsonResponse(200, map[string]any{"message": "The API token has been deleted."})
		}
		return jsonResponse(201, map[string]any{"data": created, "message": "The API token has been created."})
	})
	ctx := context.Background()

	resp, err := client.Team.APITokens.Create(ctx, StoreTeamApiTokenData{Name: "Deploy", Abilities: []string{"read:domains", "read:messages"}})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Data.ID != "token/1" || resp.Data.Token != "lm_team_secret_value" || resp.Message != "The API token has been created." ||
		!reflect.DeepEqual(resp.Data.Abilities, []string{"read:domains", "read:messages"}) || !reflect.DeepEqual(resp.Data.AllowedIPs, []string{"203.0.113.0/24"}) ||
		resp.Data.ExpiresAt == nil || *resp.Data.ExpiresAt != "2026-12-31T23:59:59Z" || resp.Data.CreatedVia == nil || *resp.Data.CreatedVia != ApiTokenSourceAPI {
		t.Fatalf("%+v", resp)
	}
	if _, err := client.Team.APITokens.Create(ctx, StoreTeamApiTokenData{Name: "CI", Abilities: []string{"read:domains"}, ExpiresAt: Value("2026-11-30T00:00:00Z")}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Team.APITokens.Create(ctx, StoreTeamApiTokenData{Name: "CI", Abilities: []string{}, ExpiresAt: Null[string]()}); err != nil {
		t.Fatal(err)
	}
	page, err := client.Team.APITokens.List(ctx, &ListTeamApiTokensQuery{PageSize: 10, PageCursor: "abc", Sort: []ListTeamApiTokensQuerySortItem{ListTeamApiTokensQuerySortItemName}})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 || page.Data[0].Name != "Deploy" || page.Data[0].LastUsedAt != nil || page.NextCursor != nil {
		t.Fatalf("%+v", page)
	}
	if _, err := client.Team.APITokens.List(ctx, nil); err != nil {
		t.Fatal(err)
	}
	deleted, err := client.Team.APITokens.Delete(ctx, "token/1")
	if err != nil {
		t.Fatal(err)
	}
	if deleted.Message != "The API token has been deleted." {
		t.Fatalf("%+v", deleted)
	}

	requests := fake.all()
	want := []struct{ method, url, body string }{
		{"POST", "https://api.lettermint.co/v1/team/api-tokens", `{"name":"Deploy","abilities":["read:domains","read:messages"]}`},
		{"POST", "https://api.lettermint.co/v1/team/api-tokens", `{"name":"CI","abilities":["read:domains"],"expires_at":"2026-11-30T00:00:00Z"}`},
		{"POST", "https://api.lettermint.co/v1/team/api-tokens", `{"name":"CI","abilities":[],"expires_at":null}`},
		{"GET", "https://api.lettermint.co/v1/team/api-tokens?page%5Bsize%5D=10&page%5Bcursor%5D=abc&sort=name", ""},
		{"GET", "https://api.lettermint.co/v1/team/api-tokens", ""},
		{"DELETE", "https://api.lettermint.co/v1/team/api-tokens/token%2F1", ""},
	}
	if len(requests) != len(want) {
		t.Fatal(len(requests))
	}
	for i, w := range want {
		r := requests[i]
		if r.Method != w.method || r.URL.String() != w.url || string(r.RawBody) != w.body {
			t.Errorf("%d: %s %s %s, want %s %s %s", i, r.Method, r.URL, r.RawBody, w.method, w.url, w.body)
		}
		if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" || r.Header.Get("Idempotency-Key") != "" {
			t.Errorf("%d: %v", i, r.Header)
		}
	}

	// An empty ID is rejected before a request.
	_, err = client.Team.APITokens.Delete(ctx, "")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Team.APITokens.Delete: tokenId must be a non-empty string") {
		t.Fatal(err)
	}
	if len(fake.all()) != len(want) {
		t.Fatal(len(fake.all()))
	}

	// Without a team token, no request is sent.
	sendingOnly, _ := New(WithSendingToken(sendingFixture), WithHTTPClient(&http.Client{Transport: &fakeTransport{handle: func(recorded, int) *http.Response { return nil }}}))
	_, err = sendingOnly.Team.APITokens.Create(ctx, StoreTeamApiTokenData{Name: "x", Abilities: []string{}})
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Team.APITokens.Create needs a team token") {
		t.Fatal(err)
	}
}

func TestTeamAPITokensErrors(t *testing.T) {
	responses := []*http.Response{
		jsonResponse(422, map[string]any{"message": "The abilities field is required.", "errors": map[string]any{"abilities": []any{"The abilities field is required."}}}),
		jsonResponse(403, map[string]any{"error": map[string]any{"code": "forbidden", "message": "This action is unauthorized."}}),
	}
	client, _ := newTestClient(t, func(_ recorded, i int) *http.Response { return responses[i] })
	ctx := context.Background()
	_, err := client.Team.APITokens.Create(ctx, StoreTeamApiTokenData{Name: "Deploy"})
	validation := mustAs[*ValidationError](t, err)
	if validation.Status != 422 || len(validation.Errors["abilities"]) != 1 {
		t.Fatalf("%+v", validation)
	}
	_, err = client.Team.APITokens.Delete(ctx, "token_1")
	permission := mustAs[*PermissionError](t, err)
	if permission.Status != 403 || permission.Message != "This action is unauthorized." {
		t.Fatalf("%+v", permission)
	}
}

func query(r recorded) map[string]string {
	result := map[string]string{}
	for key, values := range r.URL.Query() {
		result[key] = strings.Join(values, "|")
	}
	return result
}

func TestTeamAPITokensUpdate(t *testing.T) {
	token := map[string]any{
		"id":           "token/1",
		"name":         "Deploy (production)",
		"abilities":    []any{"read:domains"},
		"allowed_ips":  []any{},
		"created_via":  "api",
		"expires_at":   nil,
		"last_used_at": "2026-11-20T09:00:00Z",
		"created_at":   "2026-10-28T09:00:00Z",
	}
	client, fake := newTestClient(t, func(recorded, int) *http.Response { return jsonResponse(200, token) })
	ctx := context.Background()

	resp, err := client.Team.APITokens.Update(ctx, "token/1", UpdateTeamApiTokenData{Name: Ptr("Deploy (production)"), Abilities: []string{"read:domains"}})
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != "token/1" || resp.Name != "Deploy (production)" || !reflect.DeepEqual(resp.Abilities, []string{"read:domains"}) ||
		resp.ExpiresAt != nil || resp.LastUsedAt == nil || *resp.LastUsedAt != "2026-11-20T09:00:00Z" {
		t.Fatalf("%+v", resp)
	}
	if _, err := client.Team.APITokens.Update(ctx, "token/1", UpdateTeamApiTokenData{Name: Ptr("Deploy")}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Team.APITokens.Update(ctx, "token/1", UpdateTeamApiTokenData{Abilities: []string{"read:domains", "write:projects"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Team.APITokens.Update(ctx, "token/1", UpdateTeamApiTokenData{}); err != nil {
		t.Fatal(err)
	}

	requests := fake.all()
	want := []string{
		`{"name":"Deploy (production)","abilities":["read:domains"]}`,
		`{"name":"Deploy"}`,
		`{"abilities":["read:domains","write:projects"]}`,
		`{}`,
	}
	if len(requests) != len(want) {
		t.Fatal(len(requests))
	}
	for i, body := range want {
		r := requests[i]
		if r.Method != "PUT" || r.URL.String() != "https://api.lettermint.co/v1/team/api-tokens/token%2F1" || string(r.RawBody) != body {
			t.Errorf("%d: %s %s %s, want PUT %s", i, r.Method, r.URL, r.RawBody, body)
		}
		if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Idempotency-Key") != "" {
			t.Errorf("%d: %v", i, r.Header)
		}
	}

	// An empty ID is rejected before a request.
	_, err = client.Team.APITokens.Update(ctx, "", UpdateTeamApiTokenData{Name: Ptr("Deploy")})
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Team.APITokens.Update: tokenId must be a non-empty string") {
		t.Fatal(err)
	}
	if len(fake.all()) != len(want) {
		t.Fatal(len(fake.all()))
	}

	// Without a team token, no request is sent.
	sendingOnly, _ := New(WithSendingToken(sendingFixture), WithHTTPClient(&http.Client{Transport: &fakeTransport{handle: func(recorded, int) *http.Response { return nil }}}))
	_, err = sendingOnly.Team.APITokens.Update(ctx, "token_1", UpdateTeamApiTokenData{Name: Ptr("Deploy")})
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Team.APITokens.Update needs a team token") {
		t.Fatal(err)
	}
}

func TestTeamAPITokensUpdateErrors(t *testing.T) {
	responses := []*http.Response{
		jsonResponse(422, map[string]any{"message": "The selected abilities.0 is invalid.", "errors": map[string]any{"abilities.0": []any{"The selected abilities.0 is invalid."}}}),
		jsonResponse(403, map[string]any{"error": map[string]any{"code": "ABILITY_NOT_HELD", "message": "The token cannot grant abilities it does not have."}}),
		jsonResponse(404, map[string]any{"error": map[string]any{"code": "RESOURCE_NOT_FOUND", "message": "Not found."}}),
	}
	client, _ := newTestClient(t, func(_ recorded, i int) *http.Response { return responses[i] })
	ctx := context.Background()
	_, err := client.Team.APITokens.Update(ctx, "token_1", UpdateTeamApiTokenData{Abilities: []string{"unknown"}})
	validation := mustAs[*ValidationError](t, err)
	if validation.Status != 422 || len(validation.Errors["abilities.0"]) != 1 {
		t.Fatalf("%+v", validation)
	}
	_, err = client.Team.APITokens.Update(ctx, "token_1", UpdateTeamApiTokenData{Abilities: []string{"write:team"}})
	permission := mustAs[*PermissionError](t, err)
	if permission.Status != 403 || permission.Code != "ABILITY_NOT_HELD" {
		t.Fatalf("%+v", permission)
	}
	_, err = client.Team.APITokens.Update(ctx, "token_1", UpdateTeamApiTokenData{Name: Ptr("Deploy")})
	if notFound := mustAs[*NotFoundError](t, err); notFound.Status != 404 || notFound.Code != "RESOURCE_NOT_FOUND" {
		t.Fatalf("%+v", notFound)
	}
}

func TestDomainsDkimTransitions(t *testing.T) {
	transition := map[string]any{"type": "legacy_upgrade", "state": "awaiting_dns", "completes_after": nil}
	domain := map[string]any{
		"id":                "domain/1",
		"domain":            "acme.test",
		"dkim_mode":         "legacy_txt",
		"rotation_ready":    false,
		"dkim_transition":   transition,
		"status_changed_at": nil,
		"dns_records":       []any{map[string]any{"id": "record_1", "type": "CNAME", "verification_scope": "migration"}},
		"created_at":        "2026-11-01T09:00:00Z",
	}
	client, fake := newTestClient(t, func(_ recorded, i int) *http.Response {
		switch i {
		case 0:
			return jsonResponse(202, map[string]any{"data": domain, "message": "The DKIM upgrade has started."})
		case 1:
			grace := map[string]any{}
			for key, value := range domain {
				grace[key] = value
			}
			grace["dkim_transition"] = map[string]any{"type": "legacy_upgrade", "state": "grace_period", "completes_after": "2026-11-08T09:00:00Z"}
			return jsonResponse(200, map[string]any{"data": grace, "message": "The DKIM upgrade has been activated."})
		case 2:
			cancelled := map[string]any{}
			for key, value := range domain {
				cancelled[key] = value
			}
			cancelled["dkim_transition"] = nil
			return jsonResponse(200, map[string]any{"data": cancelled, "message": "The DKIM upgrade has been cancelled."})
		}
		managed := map[string]any{"id": "domain/1", "domain": "acme.test", "dkim_mode": "managed_cname", "rotation_ready": true, "status_changed_at": nil, "created_at": "2026-11-01T09:00:00Z"}
		if i == 3 {
			managed["dkim_transition"] = map[string]any{"type": "rotation", "state": "preparing", "completes_after": nil}
		}
		return jsonResponse(202, map[string]any{"data": managed, "message": "The DKIM key rotation has started."})
	})
	ctx := context.Background()

	started, err := client.Domains.StartDkimUpgrade(ctx, "domain/1")
	if err != nil {
		t.Fatal(err)
	}
	if tr, ok := started.Data.DkimTransition.Get(); !ok || tr.Type != DkimTransitionTypeLegacyUpgrade || tr.State != DkimTransitionPhaseAwaitingDNS || tr.CompletesAfter != nil ||
		started.Data.DkimMode != DkimModeLegacyTxt || len(started.Data.DNSRecords) != 1 || started.Message != "The DKIM upgrade has started." {
		t.Fatalf("%+v", started)
	}
	activated, err := client.Domains.ActivateDkimUpgrade(ctx, "domain/1")
	if err != nil {
		t.Fatal(err)
	}
	if tr, ok := activated.Data.DkimTransition.Get(); !ok || tr.State != DkimTransitionPhaseGracePeriod || tr.CompletesAfter == nil || *tr.CompletesAfter != "2026-11-08T09:00:00Z" {
		t.Fatalf("%+v", activated)
	}
	cancelled, err := client.Domains.CancelDkimUpgrade(ctx, "domain/1")
	if err != nil {
		t.Fatal(err)
	}
	if !cancelled.Data.DkimTransition.IsNull() || cancelled.Message != "The DKIM upgrade has been cancelled." {
		t.Fatalf("%+v", cancelled)
	}
	rotated, err := client.Domains.RotateDkimKey(ctx, "domain/1")
	if err != nil {
		t.Fatal(err)
	}
	if tr, ok := rotated.Data.DkimTransition.Get(); !ok || tr.Type != DkimTransitionTypeRotation || tr.State != DkimTransitionPhasePreparing || rotated.Data.DkimMode != DkimModeManagedCname {
		t.Fatalf("%+v", rotated)
	}
	// A response without dkim_transition leaves it unset.
	rotatedAgain, err := client.Domains.RotateDkimKey(ctx, "domain/1")
	if err != nil {
		t.Fatal(err)
	}
	if rotatedAgain.Data.DkimTransition.IsSet() {
		t.Fatalf("%+v", rotatedAgain.Data.DkimTransition)
	}

	requests := fake.all()
	want := []struct{ method, url string }{
		{"POST", "https://api.lettermint.co/v1/domains/domain%2F1/dkim/upgrade"},
		{"POST", "https://api.lettermint.co/v1/domains/domain%2F1/dkim/upgrade/activate"},
		{"DELETE", "https://api.lettermint.co/v1/domains/domain%2F1/dkim/upgrade"},
		{"POST", "https://api.lettermint.co/v1/domains/domain%2F1/dkim/rotate"},
		{"POST", "https://api.lettermint.co/v1/domains/domain%2F1/dkim/rotate"},
	}
	if len(requests) != len(want) {
		t.Fatal(len(requests))
	}
	for i, w := range want {
		r := requests[i]
		if r.Method != w.method || r.URL.String() != w.url {
			t.Errorf("%d: %s %s, want %s %s", i, r.Method, r.URL, w.method, w.url)
		}
		if len(r.RawBody) != 0 || r.Header.Get("Content-Type") != "" || r.Header.Get("Idempotency-Key") != "" {
			t.Errorf("%d: %q %v", i, r.RawBody, r.Header)
		}
		if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" {
			t.Errorf("%d: %v", i, r.Header)
		}
	}

	// An empty ID is rejected before a request.
	for name, call := range map[string]func(context.Context, string, ...RequestOption) (*DomainMutationResponse, error){
		"StartDkimUpgrade":    client.Domains.StartDkimUpgrade,
		"CancelDkimUpgrade":   client.Domains.CancelDkimUpgrade,
		"ActivateDkimUpgrade": client.Domains.ActivateDkimUpgrade,
		"RotateDkimKey":       client.Domains.RotateDkimKey,
	} {
		_, err := call(ctx, "")
		if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Domains."+name+": domainId must be a non-empty string") {
			t.Fatal(err)
		}
	}
	if len(fake.all()) != len(want) {
		t.Fatal(len(fake.all()))
	}

	// Without a team token, no request is sent.
	sendingOnly, _ := New(WithSendingToken(sendingFixture), WithHTTPClient(&http.Client{Transport: &fakeTransport{handle: func(recorded, int) *http.Response { return nil }}}))
	_, err = sendingOnly.Domains.RotateDkimKey(ctx, "domain_1")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Domains.RotateDkimKey needs a team token") {
		t.Fatal(err)
	}
}

func TestDomainsDkimTransitionErrors(t *testing.T) {
	responses := []*http.Response{
		jsonResponse(422, map[string]any{"error": map[string]any{"code": "DKIM_UPGRADE_NOT_READY", "message": "The DKIM CNAME records are not verified yet."}}),
		jsonResponse(422, map[string]any{"error": map[string]any{"code": "DKIM_UPGRADE_IN_GRACE_PERIOD", "message": "The upgrade can no longer be cancelled."}}),
		jsonResponse(404, map[string]any{"error": map[string]any{"code": "RESOURCE_NOT_FOUND", "message": "Not found."}}),
	}
	client, _ := newTestClient(t, func(_ recorded, i int) *http.Response { return responses[i] })
	ctx := context.Background()
	_, err := client.Domains.ActivateDkimUpgrade(ctx, "domain_1")
	if validation := mustAs[*ValidationError](t, err); validation.Status != 422 || validation.Code != "DKIM_UPGRADE_NOT_READY" {
		t.Fatalf("%+v", validation)
	}
	_, err = client.Domains.CancelDkimUpgrade(ctx, "domain_1")
	if validation := mustAs[*ValidationError](t, err); validation.Code != "DKIM_UPGRADE_IN_GRACE_PERIOD" {
		t.Fatalf("%+v", validation)
	}
	_, err = client.Domains.StartDkimUpgrade(ctx, "domain_1")
	if notFound := mustAs[*NotFoundError](t, err); notFound.Code != "RESOURCE_NOT_FOUND" {
		t.Fatalf("%+v", notFound)
	}
}

func TestDomainsReactivate(t *testing.T) {
	reactivated := map[string]any{
		"id":                   "domain/1",
		"domain":               "acme.test",
		"dkim_mode":            "managed_cname",
		"dkim_selector_prefix": "acme",
		"rotation_ready":       false,
		"status_changed_at":    "2026-12-19T09:00:00Z",
		"deactivated_at":       nil,
		"created_at":           "2026-10-01T09:00:00Z",
	}
	responses := []*http.Response{
		jsonResponse(200, map[string]any{"data": reactivated, "message": "The domain has been reactivated."}),
		jsonResponse(422, map[string]any{"error": map[string]any{"code": "DOMAIN_REACTIVATION_UNAVAILABLE", "message": "The domain cannot be reactivated."}}),
		jsonResponse(404, map[string]any{"error": map[string]any{"code": "RESOURCE_NOT_FOUND", "message": "Not found."}}),
	}
	client, fake := newTestClient(t, func(_ recorded, i int) *http.Response { return responses[i] })
	ctx := context.Background()

	resp, err := client.Domains.Reactivate(ctx, "domain/1")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Message != "The domain has been reactivated." || resp.Data.ID != "domain/1" || resp.Data.DkimMode != DkimModeManagedCname ||
		!resp.Data.DeactivatedAt.IsNull() || resp.Data.DkimSelectorPrefix == nil || *resp.Data.DkimSelectorPrefix != "acme" {
		t.Fatalf("%+v", resp)
	}
	r := fake.all()[0]
	if r.Method != "POST" || r.URL.String() != "https://api.lettermint.co/v1/domains/domain%2F1/reactivate" {
		t.Fatalf("%s %s", r.Method, r.URL)
	}
	if len(r.RawBody) != 0 || r.Header.Get("Content-Type") != "" || r.Header.Get("Idempotency-Key") != "" {
		t.Fatalf("%q %v", r.RawBody, r.Header)
	}
	if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" {
		t.Fatal(r.Header)
	}

	_, err = client.Domains.Reactivate(ctx, "domain_1")
	if validation := mustAs[*ValidationError](t, err); validation.Status != 422 || validation.Code != "DOMAIN_REACTIVATION_UNAVAILABLE" {
		t.Fatalf("%+v", validation)
	}
	_, err = client.Domains.Reactivate(ctx, "domain_1")
	if notFound := mustAs[*NotFoundError](t, err); notFound.Status != 404 || notFound.Code != "RESOURCE_NOT_FOUND" {
		t.Fatalf("%+v", notFound)
	}

	// An empty ID is rejected before a request.
	_, err = client.Domains.Reactivate(ctx, "")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Domains.Reactivate: domainId must be a non-empty string") {
		t.Fatal(err)
	}
	if len(fake.all()) != 3 {
		t.Fatal(len(fake.all()))
	}

	// Without a team token, no request is sent.
	sendingOnly, _ := New(WithSendingToken(sendingFixture), WithHTTPClient(&http.Client{Transport: &fakeTransport{handle: func(recorded, int) *http.Response { return nil }}}))
	_, err = sendingOnly.Domains.Reactivate(ctx, "domain_1")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Domains.Reactivate needs a team token") {
		t.Fatal(err)
	}
}

func TestDomainsDeactivationAndSelectorPrefix(t *testing.T) {
	client, fake := newTestClient(t, func(r recorded, _ int) *http.Response {
		if r.Method == "POST" {
			return jsonResponse(201, map[string]any{"id": "domain_1", "domain": "acme.test", "dkim_mode": "managed_cname", "dkim_selector_prefix": "acme", "rotation_ready": false, "status_changed_at": nil, "created_at": "2026-12-19T09:00:00Z"})
		}
		if strings.HasSuffix(r.Path(), "/domains") {
			return jsonResponse(200, map[string]any{"data": []any{
				map[string]any{"id": "domain_1", "domain": "acme.test", "status": "failed_verification", "dkim_mode": "managed_cname", "status_changed_at": nil, "deactivated_at": "2026-12-01T09:00:00Z", "created_at": "2026-10-01T09:00:00Z"},
				map[string]any{"id": "domain_2", "domain": "beta.test", "status": "verified", "dkim_mode": "managed_cname", "status_changed_at": nil, "created_at": "2026-10-01T09:00:00Z"},
			}, "next_cursor": nil})
		}
		return jsonResponse(200, map[string]any{"id": "domain_1", "domain": "acme.test", "dkim_mode": "legacy_txt", "rotation_ready": false, "status_changed_at": nil, "deactivated_at": "2026-12-01T09:00:00Z", "created_at": "2026-10-01T09:00:00Z"})
	})
	ctx := context.Background()

	created, err := client.Domains.Create(ctx, StoreDomainData{Domain: "acme.test", DkimSelectorPrefix: Value("acme")})
	if err != nil {
		t.Fatal(err)
	}
	if created.DkimSelectorPrefix == nil || *created.DkimSelectorPrefix != "acme" || created.DeactivatedAt.IsSet() {
		t.Fatalf("%+v", created)
	}
	if _, err := client.Domains.Create(ctx, StoreDomainData{Domain: "beta.test"}); err != nil {
		t.Fatal(err)
	}
	domain, err := client.Domains.Retrieve(ctx, "domain_1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if at, ok := domain.DeactivatedAt.Get(); !ok || at != "2026-12-01T09:00:00Z" || domain.DkimSelectorPrefix != nil {
		t.Fatalf("%+v", domain)
	}
	page, err := client.Domains.List(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if at, ok := page.Data[0].DeactivatedAt.Get(); !ok || at != "2026-12-01T09:00:00Z" || page.Data[1].DeactivatedAt.IsSet() {
		t.Fatalf("%+v", page.Data)
	}

	requests := fake.all()
	if string(requests[0].RawBody) != `{"domain":"acme.test","dkim_selector_prefix":"acme"}` || string(requests[1].RawBody) != `{"domain":"beta.test"}` {
		t.Fatalf("%s / %s", requests[0].RawBody, requests[1].RawBody)
	}
}

func TestWebhookExceptScopes(t *testing.T) {
	client, fake := newTestClient(t, func(recorded, int) *http.Response { return jsonResponse(200, map[string]any{}) })
	ctx := context.Background()
	if _, err := client.Webhooks.Create(ctx, StoreWebhookData{Name: "Hook", URL: "https://example.test/hook", Events: []WebhookEvent{WebhookEventMessageSent}, Scope: Value(WebhookScopeExceptProjects), ProjectIDs: []string{"project_1"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Webhooks.Update(ctx, "webhook_1", UpdateWebhookData{Scope: Ptr(WebhookScopeExceptRoutes), RouteIDs: []string{"route_1"}}); err != nil {
		t.Fatal(err)
	}
	requests := fake.all()
	if !strings.Contains(string(requests[0].RawBody), `"scope":"except_projects","project_ids":["project_1"]`) {
		t.Fatalf("%s", requests[0].RawBody)
	}
	if string(requests[1].RawBody) != `{"scope":"except_routes","route_ids":["route_1"]}` {
		t.Fatalf("%s", requests[1].RawBody)
	}
}

func TestWebhooksTestSamples(t *testing.T) {
	client, fake := newTestClient(t, func(_ recorded, i int) *http.Response {
		if i == 5 {
			return jsonResponse(404, map[string]any{"error": map[string]any{"code": "RESOURCE_NOT_FOUND", "message": "Not found."}})
		}
		return jsonResponse(200, map[string]any{"message": "Test webhook queued for delivery", "delivery_id": "delivery_1"})
	})
	ctx := context.Background()

	resp, err := client.Webhooks.Test(ctx, "webhook/1")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Message != "Test webhook queued for delivery" || resp.DeliveryID != "delivery_1" {
		t.Fatalf("%+v", resp)
	}
	for _, body := range []TestWebhookData{
		{Event: Ptr(WebhookEventMessageDelivered)},
		{Event: Ptr(WebhookEventMessageInbound), Email: Value("sender@example.test")},
		{Email: Null[string]()},
		{},
	} {
		if _, err := client.Webhooks.TestEvent(ctx, "webhook/1", body); err != nil {
			t.Fatal(err)
		}
	}
	_, err = client.Webhooks.TestEvent(ctx, "webhook/1", TestWebhookData{Event: Ptr(WebhookEventMessageSent)})
	if notFound := mustAs[*NotFoundError](t, err); notFound.Status != 404 || notFound.Code != "RESOURCE_NOT_FOUND" {
		t.Fatalf("%+v", notFound)
	}

	requests := fake.all()
	want := []string{
		``,
		`{"event":"message.delivered"}`,
		`{"event":"message.inbound","email":"sender@example.test"}`,
		`{"email":null}`,
		`{}`,
		`{"event":"message.sent"}`,
	}
	if len(requests) != len(want) {
		t.Fatal(len(requests))
	}
	for i, body := range want {
		r := requests[i]
		if r.Method != "POST" || r.URL.String() != "https://api.lettermint.co/v1/webhooks/webhook%2F1/test" {
			t.Errorf("%d: %s %s", i, r.Method, r.URL)
		}
		if string(r.RawBody) != body {
			t.Errorf("%d: body %s, want %s", i, r.RawBody, body)
		}
		if (body == "") != (r.Header.Get("Content-Type") == "") {
			t.Errorf("%d: Content-Type %q", i, r.Header.Get("Content-Type"))
		}
		if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" || r.Header.Get("Idempotency-Key") != "" {
			t.Errorf("%d: %v", i, r.Header)
		}
	}

	// An empty ID is rejected before a request.
	_, err = client.Webhooks.TestEvent(ctx, "", TestWebhookData{})
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Webhooks.TestEvent: webhookId must be a non-empty string") {
		t.Fatal(err)
	}
	if len(fake.all()) != len(want) {
		t.Fatal(len(fake.all()))
	}

	// Without a team token, no request is sent.
	sendingOnly, _ := New(WithSendingToken(sendingFixture), WithHTTPClient(&http.Client{Transport: &fakeTransport{handle: func(recorded, int) *http.Response { return nil }}}))
	_, err = sendingOnly.Webhooks.TestEvent(ctx, "webhook_1", TestWebhookData{Event: Ptr(WebhookEventMessageSent)})
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Webhooks.TestEvent needs a team token") {
		t.Fatal(err)
	}
}

func TestProjectTrackingDomain(t *testing.T) {
	unverified := map[string]any{
		"domain":               "track.acme.test",
		"verified":             false,
		"active":               false,
		"verified_at":          nil,
		"last_verification_at": nil,
		"cname_target":         "track.lettermint.co",
	}
	client, fake := newTestClient(t, func(r recorded, _ int) *http.Response {
		switch {
		case r.Method == "GET":
			return jsonResponse(200, unverified)
		case r.Method == "PUT":
			return jsonResponse(200, map[string]any{"data": unverified, "message": "The tracking domain has been saved."})
		case r.Method == "DELETE":
			return rawResponse(204, "")
		}
		return jsonResponse(200, map[string]any{
			"data": map[string]any{
				"domain":          "track.acme.test",
				"verified":        true,
				"verified_at":     "2026-11-26T09:00:00Z",
				"expected_cname":  "track.lettermint.co",
				"found_cname":     "track.lettermint.co",
				"temporary_error": false,
			},
			"message": "The tracking domain is verified.",
		})
	})
	ctx := context.Background()

	current, err := client.Projects.TrackingDomain.Retrieve(ctx, "project/1")
	if err != nil {
		t.Fatal(err)
	}
	if current.Domain == nil || *current.Domain != "track.acme.test" || current.Verified || current.Active || current.VerifiedAt != nil || current.CnameTarget != "track.lettermint.co" {
		t.Fatalf("%+v", current)
	}
	updated, err := client.Projects.TrackingDomain.Update(ctx, "project/1", UpdateProjectTrackingDomainData{Domain: "track.acme.test"})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Message != "The tracking domain has been saved." || updated.Data.CnameTarget != "track.lettermint.co" {
		t.Fatalf("%+v", updated)
	}
	verified, err := client.Projects.TrackingDomain.Verify(ctx, "project/1")
	if err != nil {
		t.Fatal(err)
	}
	if !verified.Data.Verified || verified.Data.FoundCname == nil || *verified.Data.FoundCname != "track.lettermint.co" || verified.Data.TemporaryError || verified.Message != "The tracking domain is verified." {
		t.Fatalf("%+v", verified)
	}
	if err := client.Projects.TrackingDomain.Delete(ctx, "project/1"); err != nil {
		t.Fatal(err)
	}

	requests := fake.all()
	want := []struct{ method, url, body string }{
		{"GET", "https://api.lettermint.co/v1/projects/project%2F1/tracking-domain", ""},
		{"PUT", "https://api.lettermint.co/v1/projects/project%2F1/tracking-domain", `{"domain":"track.acme.test"}`},
		{"POST", "https://api.lettermint.co/v1/projects/project%2F1/tracking-domain/verify", ""},
		{"DELETE", "https://api.lettermint.co/v1/projects/project%2F1/tracking-domain", ""},
	}
	if len(requests) != len(want) {
		t.Fatal(len(requests))
	}
	for i, w := range want {
		r := requests[i]
		if r.Method != w.method || r.URL.String() != w.url || string(r.RawBody) != w.body {
			t.Errorf("%d: %s %s %s, want %s %s %s", i, r.Method, r.URL, r.RawBody, w.method, w.url, w.body)
		}
		if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" || r.Header.Get("Idempotency-Key") != "" {
			t.Errorf("%d: %v", i, r.Header)
		}
		if (w.body != "") != (r.Header.Get("Content-Type") == "application/json") {
			t.Errorf("%d: Content-Type %q", i, r.Header.Get("Content-Type"))
		}
	}

	// An empty ID is rejected before a request.
	_, err = client.Projects.TrackingDomain.Verify(ctx, "")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Projects.TrackingDomain.Verify: projectId must be a non-empty string") {
		t.Fatal(err)
	}
	err = client.Projects.TrackingDomain.Delete(ctx, "")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Projects.TrackingDomain.Delete: projectId must be a non-empty string") {
		t.Fatal(err)
	}
	if len(fake.all()) != len(want) {
		t.Fatal(len(fake.all()))
	}

	// Without a team token, no request is sent.
	sendingOnly, _ := New(WithSendingToken(sendingFixture), WithHTTPClient(&http.Client{Transport: &fakeTransport{handle: func(recorded, int) *http.Response { return nil }}}))
	_, err = sendingOnly.Projects.TrackingDomain.Retrieve(ctx, "project_1")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Projects.TrackingDomain.Retrieve needs a team token") {
		t.Fatal(err)
	}
}

func TestProjectTrackingDomainVerifyFailure(t *testing.T) {
	responses := []*http.Response{
		jsonResponse(422, map[string]any{
			"data": map[string]any{
				"domain":          "track.acme.test",
				"verified":        false,
				"verified_at":     nil,
				"expected_cname":  "track.lettermint.co",
				"found_cname":     "elsewhere.example.test",
				"temporary_error": false,
			},
			"message": "The CNAME record of track.acme.test points to elsewhere.example.test.",
		}),
		jsonResponse(422, map[string]any{"message": "The domain field is required.", "errors": map[string]any{"domain": []any{"The domain field is required."}}}),
		jsonResponse(403, map[string]any{"error": map[string]any{"code": "forbidden", "message": "Your plan does not include custom tracking domains."}}),
	}
	client, _ := newTestClient(t, func(_ recorded, i int) *http.Response { return responses[i] })
	ctx := context.Background()

	_, err := client.Projects.TrackingDomain.Verify(ctx, "project_1")
	validation := mustAs[*ValidationError](t, err)
	if validation.Status != 422 || validation.Message != "The CNAME record of track.acme.test points to elsewhere.example.test." {
		t.Fatalf("%+v", validation)
	}
	var failure ProjectTrackingDomainVerificationResponse
	if err := json.Unmarshal(validation.Body, &failure); err != nil {
		t.Fatal(err)
	}
	if failure.Data.Verified || failure.Data.FoundCname == nil || *failure.Data.FoundCname != "elsewhere.example.test" || failure.Data.ExpectedCname != "track.lettermint.co" {
		t.Fatalf("%+v", failure)
	}

	_, err = client.Projects.TrackingDomain.Update(ctx, "project_1", UpdateProjectTrackingDomainData{})
	if validation := mustAs[*ValidationError](t, err); len(validation.Errors["domain"]) != 1 {
		t.Fatalf("%+v", validation)
	}
	_, err = client.Projects.TrackingDomain.Update(ctx, "project_1", UpdateProjectTrackingDomainData{Domain: "track.acme.test"})
	if permission := mustAs[*PermissionError](t, err); permission.Status != 403 {
		t.Fatalf("%+v", permission)
	}
}

func TestProjectTrackingDomainOnProject(t *testing.T) {
	bodies := []map[string]any{
		{"id": "p1", "tracking_domain": map[string]any{"domain": nil, "verified": false, "active": false, "verified_at": nil, "last_verification_at": nil, "cname_target": "track.lettermint.co"}},
		{"id": "p2"},
	}
	client, _ := newTestClient(t, func(_ recorded, i int) *http.Response { return jsonResponse(200, bodies[i]) })
	ctx := context.Background()
	withDomain, err := client.Projects.Retrieve(ctx, "p1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if withDomain.TrackingDomain == nil || withDomain.TrackingDomain.Domain != nil || withDomain.TrackingDomain.CnameTarget != "track.lettermint.co" {
		t.Fatalf("%+v", withDomain.TrackingDomain)
	}
	without, err := client.Projects.Retrieve(ctx, "p2", nil)
	if err != nil {
		t.Fatal(err)
	}
	if without.TrackingDomain != nil {
		t.Fatalf("%+v", without.TrackingDomain)
	}
}

func TestRouteInboundFilterSettings(t *testing.T) {
	route := map[string]any{
		"id":                         "route_1",
		"name":                       "Support",
		"route_type":                 "inbound",
		"inbound_spam_threshold":     5.0,
		"inbound_unmatched_action":   "quarantine",
		"inbound_quarantine_malware": false,
	}
	client, fake := newTestClient(t, func(r recorded, _ int) *http.Response {
		if r.Method == "GET" {
			return jsonResponse(200, route)
		}
		return jsonResponse(200, map[string]any{"data": route, "message": "The route has been saved."})
	})
	ctx := context.Background()

	created, err := client.Routes.Create(ctx, "project_1", StoreRouteData{
		Name:                     "Support",
		RouteType:                RouteTypeInbound,
		InboundQuarantineMalware: Value(false),
		InboundUnmatchedAction:   Value(InboundUnmatchedActionQuarantine),
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Data.InboundUnmatchedAction == nil || *created.Data.InboundUnmatchedAction != InboundUnmatchedActionQuarantine ||
		created.Data.InboundQuarantineMalware == nil || *created.Data.InboundQuarantineMalware {
		t.Fatalf("%+v", created.Data)
	}
	if _, err := client.Routes.Update(ctx, "route_1", UpdateRouteData{InboundUnmatchedAction: Value(InboundUnmatchedActionReject), InboundQuarantineMalware: Value(true)}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Routes.Update(ctx, "route_1", UpdateRouteData{InboundSettings: Value(UpdateRouteInboundSettingsData{
		InboundUnmatchedAction:   Value(InboundUnmatchedActionSpamFilter),
		InboundQuarantineMalware: Value(false),
	})}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Routes.Update(ctx, "route_1", UpdateRouteData{Name: Value("Support")}); err != nil {
		t.Fatal(err)
	}
	retrieved, err := client.Routes.Retrieve(ctx, "route_1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if *retrieved.InboundUnmatchedAction != InboundUnmatchedActionQuarantine || *retrieved.InboundQuarantineMalware {
		t.Fatalf("%+v", retrieved)
	}

	requests := fake.all()
	want := []struct{ method, path, body string }{
		{"POST", "/projects/project_1/routes", `{"name":"Support","route_type":"inbound","inbound_unmatched_action":"quarantine","inbound_quarantine_malware":false}`},
		{"PUT", "/routes/route_1", `{"inbound_unmatched_action":"reject","inbound_quarantine_malware":true}`},
		{"PUT", "/routes/route_1", `{"inbound_settings":{"inbound_unmatched_action":"spam_filter","inbound_quarantine_malware":false}}`},
		{"PUT", "/routes/route_1", `{"name":"Support"}`},
		{"GET", "/routes/route_1", ""},
	}
	if len(requests) != len(want) {
		t.Fatal(len(requests))
	}
	for i, w := range want {
		r := requests[i]
		if r.Method != w.method || r.Path() != w.path || string(r.RawBody) != w.body {
			t.Errorf("%d: %s %s %s, want %s %s %s", i, r.Method, r.Path(), r.RawBody, w.method, w.path, w.body)
		}
		if r.Header.Get("Authorization") != "Bearer "+teamFixture {
			t.Errorf("%d: %v", i, r.Header)
		}
	}
}

func TestRouteInboundRules(t *testing.T) {
	rule := map[string]any{
		"id":       "rule/1",
		"position": 1,
		"action":   "reject",
		"senders": []any{
			map[string]any{"type": "domain", "value": "spam.example.test"},
			map[string]any{"type": "email", "value": "bulk@example.test"},
		},
		"last_matched_at": nil,
		"created_at":      "2026-12-01T09:00:00Z",
	}
	matched := map[string]any{"id": "rule/2", "position": 2, "action": "allow", "senders": []any{map[string]any{"type": "domain", "value": "partner.test"}}, "last_matched_at": "2026-12-02T08:00:00Z", "created_at": "2026-11-30T09:00:00Z"}
	client, fake := newTestClient(t, func(r recorded, _ int) *http.Response {
		switch r.Method {
		case "GET":
			return jsonResponse(200, map[string]any{"data": []any{rule, matched}})
		case "POST":
			return jsonResponse(201, map[string]any{"data": rule, "message": "The inbound rule has been created."})
		case "PATCH":
			return jsonResponse(200, map[string]any{"data": rule, "message": "The inbound rule has been updated."})
		}
		return jsonResponse(200, map[string]any{"message": "The inbound rule has been deleted."})
	})
	ctx := context.Background()

	list, err := client.Routes.InboundRules.List(ctx, "route/1")
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 2 {
		t.Fatalf("%+v", list)
	}
	first, second := list.Data[0], list.Data[1]
	if first.ID != "rule/1" || first.Position != 1 || first.Action != InboundRuleActionReject || first.LastMatchedAt != nil || first.CreatedAt != "2026-12-01T09:00:00Z" ||
		!reflect.DeepEqual(first.Senders, []InboundRuleSender{{Type: InboundSenderTypeDomain, Value: "spam.example.test"}, {Type: InboundSenderTypeEmail, Value: "bulk@example.test"}}) {
		t.Fatalf("%+v", first)
	}
	if second.Action != InboundRuleActionAllow || second.LastMatchedAt == nil || *second.LastMatchedAt != "2026-12-02T08:00:00Z" {
		t.Fatalf("%+v", second)
	}

	created, err := client.Routes.InboundRules.Create(ctx, "route/1", CreateInboundRuleRequest{Action: InboundRuleActionReject, Senders: []string{"spam.example.test", "bulk@example.test"}, Position: Ptr(1)})
	if err != nil {
		t.Fatal(err)
	}
	if created.Message != "The inbound rule has been created." || created.Data.ID != "rule/1" || len(created.Data.Senders) != 2 {
		t.Fatalf("%+v", created)
	}
	if _, err := client.Routes.InboundRules.Create(ctx, "route/1", CreateInboundRuleRequest{Action: InboundRuleActionQuarantine, Senders: []string{"example.test"}}); err != nil {
		t.Fatal(err)
	}
	updated, err := client.Routes.InboundRules.Update(ctx, "route/1", "rule/1", UpdateInboundRuleRequest{Action: Ptr(InboundRuleActionReject), Senders: []string{"spam.example.test"}, Position: Ptr(2)})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Message != "The inbound rule has been updated." || updated.Data.Action != InboundRuleActionReject {
		t.Fatalf("%+v", updated)
	}
	if _, err := client.Routes.InboundRules.Update(ctx, "route/1", "rule/1", UpdateInboundRuleRequest{Position: Ptr(1)}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Routes.InboundRules.Update(ctx, "route/1", "rule/1", UpdateInboundRuleRequest{}); err != nil {
		t.Fatal(err)
	}
	deleted, err := client.Routes.InboundRules.Delete(ctx, "route/1", "rule/1")
	if err != nil {
		t.Fatal(err)
	}
	if deleted.Message != "The inbound rule has been deleted." {
		t.Fatalf("%+v", deleted)
	}

	requests := fake.all()
	const rules = "https://api.lettermint.co/v1/routes/route%2F1/inbound-rules"
	want := []struct{ method, url, body string }{
		{"GET", rules, ""},
		{"POST", rules, `{"action":"reject","senders":["spam.example.test","bulk@example.test"],"position":1}`},
		{"POST", rules, `{"action":"quarantine","senders":["example.test"]}`},
		{"PATCH", rules + "/rule%2F1", `{"action":"reject","senders":["spam.example.test"],"position":2}`},
		{"PATCH", rules + "/rule%2F1", `{"position":1}`},
		{"PATCH", rules + "/rule%2F1", `{}`},
		{"DELETE", rules + "/rule%2F1", ""},
	}
	if len(requests) != len(want) {
		t.Fatal(len(requests))
	}
	for i, w := range want {
		r := requests[i]
		if r.Method != w.method || r.URL.String() != w.url || string(r.RawBody) != w.body {
			t.Errorf("%d: %s %s %s, want %s %s %s", i, r.Method, r.URL, r.RawBody, w.method, w.url, w.body)
		}
		if r.Header.Get("Authorization") != "Bearer "+teamFixture || r.Header.Get("x-lettermint-token") != "" || r.Header.Get("Idempotency-Key") != "" {
			t.Errorf("%d: %v", i, r.Header)
		}
		if (w.body != "") != (r.Header.Get("Content-Type") == "application/json") {
			t.Errorf("%d: Content-Type %q", i, r.Header.Get("Content-Type"))
		}
	}

	// An empty ID is rejected before a request.
	_, err = client.Routes.InboundRules.List(ctx, "")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Routes.InboundRules.List: routeId must be a non-empty string") {
		t.Fatal(err)
	}
	_, err = client.Routes.InboundRules.Update(ctx, "route/1", "", UpdateInboundRuleRequest{})
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Routes.InboundRules.Update: ruleId must be a non-empty string") {
		t.Fatal(err)
	}
	_, err = client.Routes.InboundRules.Delete(ctx, "", "rule/1")
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Routes.InboundRules.Delete: routeId must be a non-empty string") {
		t.Fatal(err)
	}
	if len(fake.all()) != len(want) {
		t.Fatal(len(fake.all()))
	}

	// Without a team token, no request is sent.
	sendingOnly, _ := New(WithSendingToken(sendingFixture), WithHTTPClient(&http.Client{Transport: &fakeTransport{handle: func(recorded, int) *http.Response { return nil }}}))
	_, err = sendingOnly.Routes.InboundRules.Create(ctx, "route_1", CreateInboundRuleRequest{Action: InboundRuleActionAllow, Senders: []string{"partner.test"}})
	if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Routes.InboundRules.Create needs a team token") {
		t.Fatal(err)
	}
}

func TestRouteInboundRulesErrors(t *testing.T) {
	responses := []*http.Response{
		jsonResponse(422, map[string]any{"message": "spam.example.test is already in another reject rule.", "errors": map[string]any{"senders.0": []any{"spam.example.test is already in another reject rule."}}}),
		jsonResponse(404, map[string]any{"message": "Not found."}),
		jsonResponse(403, map[string]any{"error": map[string]any{"code": "forbidden", "message": "This action is unauthorized."}}),
	}
	client, _ := newTestClient(t, func(_ recorded, i int) *http.Response { return responses[i] })
	ctx := context.Background()

	_, err := client.Routes.InboundRules.Create(ctx, "route_1", CreateInboundRuleRequest{Action: InboundRuleActionReject, Senders: []string{"spam.example.test"}})
	if validation := mustAs[*ValidationError](t, err); validation.Status != 422 || len(validation.Errors["senders.0"]) != 1 {
		t.Fatalf("%+v", validation)
	}
	_, err = client.Routes.InboundRules.Update(ctx, "route_1", "rule_9", UpdateInboundRuleRequest{Position: Ptr(1)})
	if notFound := mustAs[*NotFoundError](t, err); notFound.Status != 404 {
		t.Fatalf("%+v", notFound)
	}
	_, err = client.Routes.InboundRules.Delete(ctx, "route_1", "rule_1")
	if permission := mustAs[*PermissionError](t, err); permission.Status != 403 {
		t.Fatalf("%+v", permission)
	}
}

func TestMessageMalware(t *testing.T) {
	bodies := []map[string]any{
		{
			"id":   "m1",
			"type": "inbound",
			"malware": map[string]any{
				"signatures": []any{"Win.Trojan.Agent-1234", "Eicar-Signature"},
				"detections": []any{
					map[string]any{"signature": "Win.Trojan.Agent-1234", "kind": "trojan", "platform": "win", "family": "agent"},
					map[string]any{"signature": "Eicar-Signature", "kind": "test", "platform": nil, "family": nil},
				},
			},
		},
		{"id": "m2", "type": "inbound"},
		{"data": []any{map[string]any{"message_id": "m1", "event": "inbound_malware_detected", "metadata": map[string]any{}, "timestamp": "2026-12-01T09:00:00Z"}}, "next_cursor": nil},
	}
	client, _ := newTestClient(t, func(_ recorded, i int) *http.Response { return jsonResponse(200, bodies[i]) })
	ctx := context.Background()

	infected, err := client.Messages.Retrieve(ctx, "m1")
	if err != nil {
		t.Fatal(err)
	}
	malware := infected.Malware
	if malware == nil || !reflect.DeepEqual(malware.Signatures, []string{"Win.Trojan.Agent-1234", "Eicar-Signature"}) || len(malware.Detections) != 2 {
		t.Fatalf("%+v", malware)
	}
	trojan, eicar := malware.Detections[0], malware.Detections[1]
	if trojan.Signature != "Win.Trojan.Agent-1234" || trojan.Kind != InboundMalwareKindTrojan || trojan.Platform == nil || *trojan.Platform != "win" || trojan.Family == nil || *trojan.Family != "agent" {
		t.Fatalf("%+v", trojan)
	}
	if eicar.Kind != InboundMalwareKindTest || eicar.Platform != nil || eicar.Family != nil {
		t.Fatalf("%+v", eicar)
	}

	clean, err := client.Messages.Retrieve(ctx, "m2")
	if err != nil {
		t.Fatal(err)
	}
	if clean.Malware != nil {
		t.Fatalf("%+v", clean.Malware)
	}

	events, err := client.Messages.Events(ctx, "m1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(events.Data) != 1 || events.Data[0].Event != MessageEventTypeInboundMalwareDetected {
		t.Fatalf("%+v", events.Data)
	}
}

func TestStatsComplaintRate(t *testing.T) {
	totals := func(extra map[string]any) map[string]any {
		values := map[string]any{"sent": 1000, "delivered": 990, "hard_bounced": 4, "spam_complaints": 2, "opened": nil, "clicked": nil}
		for k, v := range extra {
			values[k] = v
		}
		return map[string]any{"from": "2026-11-01", "to": "2026-11-30", "totals": values, "daily": []any{}}
	}
	bodies := []map[string]any{
		totals(map[string]any{"complaint_rate": 0.002}),
		totals(map[string]any{"complaint_rate": nil}),
		totals(nil),
	}
	client, _ := newTestClient(t, func(_ recorded, i int) *http.Response { return jsonResponse(200, bodies[i]) })
	ctx := context.Background()
	query := GetStatsQuery{From: "2026-11-01", To: "2026-11-30"}

	present, err := client.Stats.Retrieve(ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	if rate, ok := present.Totals.ComplaintRate.Get(); !ok || rate != 0.002 || present.Totals.SpamComplaints != 2 {
		t.Fatalf("%+v", present.Totals)
	}
	null, err := client.Stats.Retrieve(ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	if !null.Totals.ComplaintRate.IsNull() {
		t.Fatalf("%+v", null.Totals.ComplaintRate)
	}
	absent, err := client.Stats.Retrieve(ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	if absent.Totals.ComplaintRate.IsSet() || absent.Totals.Delivered != 990 {
		t.Fatalf("%+v", absent.Totals)
	}
}

func TestQueryParameters(t *testing.T) {
	client, fake := newTestClient(t, func(recorded, int) *http.Response {
		return jsonResponse(200, map[string]any{"data": []any{}, "next_cursor": nil})
	})
	ctx := context.Background()
	if _, err := client.Domains.List(ctx, &ListDomainsQuery{PageSize: 10, PageCursor: "abc", FilterStatus: DomainStatusVerified, FilterDomain: "acme", Sort: []ListDomainsQuerySortItem{ListDomainsQuerySortItemCreatedAtDesc, ListDomainsQuerySortItemDomain}}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Messages.List(ctx, &ListMessagesQuery{Filter: &ListMessagesQueryFilter{Tags: []ListMessagesQueryFilterTagsItem{{Name: "campaign", Value: "welcome"}, {Name: "tier", Value: "gold"}}}, FilterSearch: "hello world"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Webhooks.List(ctx, &ListWebhooksQuery{FilterEnabled: Ptr(false), Cursor: "c1", PageSize: 5}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Messages.Events(ctx, "m", &ListMessageEventsQuery{IncludeMachineEvents: Ptr(true), PageSize: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Domains.Retrieve(ctx, "d", &GetDomainQuery{Include: []GetDomainQueryIncludeItem{GetDomainQueryIncludeItemDNSRecords, GetDomainQueryIncludeItemProjects}}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Stats.Retrieve(ctx, GetStatsQuery{From: "2026-01-01", To: "2026-01-31"}); err != nil {
		t.Fatal(err)
	}
	requests := fake.all()
	want := []map[string]string{
		{"page[size]": "10", "page[cursor]": "abc", "sort": "-created_at,domain", "filter[status]": "verified", "filter[domain]": "acme"},
		{"filter[tags][0][name]": "campaign", "filter[tags][0][value]": "welcome", "filter[tags][1][name]": "tier", "filter[tags][1][value]": "gold", "filter[search]": "hello world"},
		{"filter[enabled]": "0", "cursor": "c1", "page[size]": "5"},
		{"include_machine_events": "1", "page[size]": "2"},
		{"include": "dnsRecords,projects"},
		{"from": "2026-01-01", "to": "2026-01-31"},
	}
	for i, w := range want {
		if got := query(requests[i]); !reflect.DeepEqual(got, w) {
			t.Errorf("%d: %v, want %v", i, got, w)
		}
	}
	if !strings.Contains(requests[1].URL.RawQuery, "filter%5Bsearch%5D=hello+world") {
		t.Fatal(requests[1].URL.RawQuery)
	}
	if requests[0].URL.RawQuery != "page%5Bsize%5D=10&page%5Bcursor%5D=abc&sort=-created_at%2Cdomain&filter%5Bstatus%5D=verified&filter%5Bdomain%5D=acme" {
		t.Fatal(requests[0].URL.RawQuery)
	}
}

func TestPaginationFollowsNextCursor(t *testing.T) {
	pages := map[string]any{
		"":   map[string]any{"data": []any{map[string]any{"id": "d1"}, map[string]any{"id": "d2"}}, "next_cursor": "c2"},
		"c2": map[string]any{"data": []any{map[string]any{"id": "d3"}}, "next_cursor": "c3"},
		"c3": map[string]any{"data": []any{}, "next_cursor": nil},
	}
	client, fake := newTestClient(t, func(r recorded, _ int) *http.Response {
		return jsonResponse(200, pages[r.URL.Query().Get("page[cursor]")])
	})
	var ids []string
	for domain, err := range client.Domains.Iterate(context.Background(), &ListDomainsQuery{PageSize: 2, FilterStatus: DomainStatusVerified}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, domain.ID)
	}
	if strings.Join(ids, ",") != "d1,d2,d3" {
		t.Fatal(ids)
	}
	var queries []map[string]string
	for _, r := range fake.all() {
		queries = append(queries, query(r))
	}
	want := []map[string]string{
		{"page[size]": "2", "filter[status]": "verified"},
		{"page[size]": "2", "filter[status]": "verified", "page[cursor]": "c2"},
		{"page[size]": "2", "filter[status]": "verified", "page[cursor]": "c3"},
	}
	if !reflect.DeepEqual(queries, want) {
		t.Fatal(queries)
	}
}

func TestPaginationUsesTheTablesCursorParameter(t *testing.T) {
	client, fake := newTestClient(t, func(r recorded, _ int) *http.Response {
		if r.URL.Query().Get("cursor") != "" {
			return jsonResponse(200, map[string]any{"data": []any{map[string]any{"id": "w2"}}, "next_cursor": nil})
		}
		return jsonResponse(200, map[string]any{"data": []any{map[string]any{"id": "w1"}}, "next_cursor": "next"})
	})
	var ids []string
	for delivery, err := range client.Webhooks.Deliveries.Iterate(context.Background(), "hook/1", nil) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, delivery.ID)
	}
	if strings.Join(ids, ",") != "w1,w2" || fake.all()[1].URL.String() != "https://api.lettermint.co/v1/webhooks/hook%2F1/deliveries?cursor=next" {
		t.Fatal(ids, fake.all()[1].URL)
	}
}

func TestEveryListIterates(t *testing.T) {
	ctx := context.Background()
	iterators := map[string]func(*Client) func(func(any, error) bool){
		"domains":        func(c *Client) func(func(any, error) bool) { return anySeq(c.Domains.Iterate(ctx, nil)) },
		"messages":       func(c *Client) func(func(any, error) bool) { return anySeq(c.Messages.Iterate(ctx, nil)) },
		"message events": func(c *Client) func(func(any, error) bool) { return anySeq(c.Messages.IterateEvents(ctx, "m", nil)) },
		"projects":       func(c *Client) func(func(any, error) bool) { return anySeq(c.Projects.Iterate(ctx, nil)) },
		"project API tokens": func(c *Client) func(func(any, error) bool) {
			return anySeq(c.Projects.APITokens.Iterate(ctx, "p", nil))
		},
		"routes":          func(c *Client) func(func(any, error) bool) { return anySeq(c.Routes.Iterate(ctx, "p", nil)) },
		"suppressions":    func(c *Client) func(func(any, error) bool) { return anySeq(c.Suppressions.Iterate(ctx, nil)) },
		"team members":    func(c *Client) func(func(any, error) bool) { return anySeq(c.Team.Members.Iterate(ctx, nil)) },
		"team invites":    func(c *Client) func(func(any, error) bool) { return anySeq(c.Team.Invites.Iterate(ctx, nil)) },
		"team API tokens": func(c *Client) func(func(any, error) bool) { return anySeq(c.Team.APITokens.Iterate(ctx, nil)) },
		"webhooks":        func(c *Client) func(func(any, error) bool) { return anySeq(c.Webhooks.Iterate(ctx, nil)) },
		"webhook deliveries": func(c *Client) func(func(any, error) bool) {
			return anySeq(c.Webhooks.Deliveries.Iterate(ctx, "w", nil))
		},
	}
	for label, iterator := range iterators {
		client, fake := newTestClient(t, func(r recorded, i int) *http.Response {
			if i == 0 {
				return jsonResponse(200, map[string]any{"data": []any{map[string]any{"id": "1"}}, "next_cursor": "two"})
			}
			return jsonResponse(200, map[string]any{"data": []any{map[string]any{"id": "2"}}, "next_cursor": nil})
		})
		count := 0
		for _, err := range iterator(client) {
			if err != nil {
				t.Fatal(label, err)
			}
			count++
		}
		requests := fake.all()
		cursor := requests[1].URL.Query().Get("page[cursor]") + requests[1].URL.Query().Get("cursor")
		if count != 2 || len(requests) != 2 || cursor != "two" {
			t.Errorf("%s: %d items, %d requests, cursor %q", label, count, len(requests), cursor)
		}
	}
}

func anySeq[T any](seq func(func(T, error) bool)) func(func(any, error) bool) {
	return func(yield func(any, error) bool) {
		seq(func(v T, err error) bool { return yield(v, err) })
	}
}

func TestPaginationStops(t *testing.T) {
	// On a repeated cursor.
	client, fake := newTestClient(t, func(recorded, int) *http.Response {
		return jsonResponse(200, map[string]any{"data": []any{map[string]any{"id": "x"}}, "next_cursor": "same"})
	})
	count := 0
	for _, err := range client.Domains.Iterate(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		count++
	}
	if count != 2 || len(fake.all()) != 2 {
		t.Fatal(count, len(fake.all()))
	}
	// When the caller breaks, without requesting the next page.
	client, fake = newTestClient(t, func(recorded, int) *http.Response {
		return jsonResponse(200, map[string]any{"data": []any{map[string]any{"id": "1"}, map[string]any{"id": "2"}}, "next_cursor": "more"})
	})
	for range client.Domains.Iterate(context.Background(), nil) {
		break
	}
	if len(fake.all()) != 1 {
		t.Fatal(len(fake.all()))
	}
	// At the first error, which is yielded once.
	client, _ = newTestClient(t, func(recorded, int) *http.Response { return jsonResponse(500, map[string]any{}) })
	errorsSeen := 0
	for _, err := range client.Domains.Iterate(context.Background(), nil) {
		mustAs[*ServerError](t, err)
		errorsSeen++
	}
	// On a page without a data array.
	client, _ = newTestClient(t, func(recorded, int) *http.Response { return jsonResponse(200, map[string]any{"next_cursor": nil}) })
	for _, err := range client.Domains.Iterate(context.Background(), nil) {
		mustAs[*UnexpectedResponseError](t, err)
		errorsSeen++
	}
	if errorsSeen != 2 {
		t.Fatal(errorsSeen)
	}
}

func TestPathParameters(t *testing.T) {
	client, fake := newTestClient(t, nil)
	if _, err := client.Domains.Retrieve(context.Background(), "a/b?c#d e%", nil); err != nil {
		t.Fatal(err)
	}
	if got := fake.all()[0].URL.EscapedPath(); got != "/v1/domains/a%2Fb%3Fc%23d%20e%25" {
		t.Fatal(got)
	}
	unescaped, _ := url.PathUnescape(strings.TrimPrefix(fake.all()[0].URL.EscapedPath(), "/v1/domains/"))
	if unescaped != "a/b?c#d e%" {
		t.Fatal(unescaped)
	}
	for _, value := range []string{"", ".", ".."} {
		_, err := client.Domains.Retrieve(context.Background(), value, nil)
		if !strings.Contains(mustAs[*ConfigError](t, err).Message, "Domains.Retrieve: domainId must be a non-empty string") {
			t.Fatal(err)
		}
		_, err = client.Webhooks.Deliveries.Retrieve(context.Background(), "w", value)
		mustAs[*ConfigError](t, err)
	}
	if len(fake.all()) != 1 {
		t.Fatal("rejected IDs send nothing")
	}
	if encodeURIComponent("AZaz09-_.!~*'()é/ ") != "AZaz09-_.!~*'()%C3%A9%2F%20" {
		t.Fatal(encodeURIComponent("AZaz09-_.!~*'()é/ "))
	}
}
