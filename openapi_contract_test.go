package i10

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

type capturedRequest struct {
	Method     string
	Path       string
	BodyFields []string
}

type operationProbe struct {
	Name           string
	OpenAPIMethod  string
	OpenAPIPath    string
	ExpectedMethod string
	ExpectedPath   string
	ExpectedFields []string
	Invoke         func(c *Client) error
}

func contractBoolPtr(v bool) *bool    { return &v }
func contractStrPtr(v string) *string { return &v }
func contractIntPtr(v int) *int       { return &v }

func buildOperationProbes() []operationProbe {
	ctx := context.Background()
	return []operationProbe{
		// Emails (14 OpenAPI ops, including batch, attachments, receiving, metrics)
		{
			Name:           "Emails.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/emails",
			ExpectedMethod: "GET",
			ExpectedPath:   "/emails",
			Invoke: func(c *Client) error {
				_, err := c.Emails.ListWithOptions(ctx, &ListOptions{Limit: contractIntPtr(10)})
				return err
			},
		},
		{
			Name:           "Emails.Send",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/emails",
			ExpectedMethod: "POST",
			ExpectedPath:   "/emails",
			ExpectedFields: []string{"attachments", "bcc", "cc", "from", "headers", "html", "reply_to", "scheduled_at", "subject", "tags", "text", "to", "topic_id"},
			Invoke: func(c *Client) error {
				_, err := c.Emails.SendWithOptions(ctx, &SendEmailRequest{
					From:        "sender@example.com",
					To:          []string{"to@example.com"},
					Subject:     "Hello",
					Bcc:         []string{"bcc@example.com"},
					Cc:          []string{"cc@example.com"},
					ReplyTo:     "reply@example.com",
					Html:        "<p>hi</p>",
					Text:        "hi",
					Tags:        []Tag{{Name: "k", Value: "v"}},
					Attachments: []*Attachment{{Filename: "a.txt", Content: []byte("hi")}},
					Headers:     map[string]string{"X-Test": "1"},
					ScheduledAt: "in 1 hour",
					TopicId:     "topic_1",
				}, &SendEmailOptions{IdempotencyKey: "idem-1"})
				return err
			},
		},
		{
			Name:           "Emails.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/emails/{email_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/emails/id",
			Invoke: func(c *Client) error {
				_, err := c.Emails.Get("id")
				return err
			},
		},
		{
			Name:           "Emails.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/emails/{email_id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/emails/id",
			ExpectedFields: []string{"id", "scheduled_at"},
			Invoke: func(c *Client) error {
				_, err := c.Emails.Update(&UpdateEmailRequest{Id: "id", ScheduledAt: "in 1 hour"})
				return err
			},
		},
		{
			Name:           "Emails.Cancel",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/emails/{email_id}/cancel",
			ExpectedMethod: "POST",
			ExpectedPath:   "/emails/id/cancel",
			Invoke: func(c *Client) error {
				_, err := c.Emails.Cancel("id")
				return err
			},
		},
		{
			Name:           "Emails.Share",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/emails/{email_id}/share",
			ExpectedMethod: "POST",
			ExpectedPath:   "/emails/id/share",
			ExpectedFields: []string{"expires_in"},
			Invoke: func(c *Client) error {
				_, err := c.Emails.Share("id", &ShareEmailRequest{ExpiresIn: "1d"})
				return err
			},
		},
		{
			Name:           "Batch.Send",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/emails/batch",
			ExpectedMethod: "POST",
			ExpectedPath:   "/emails/batch",
			ExpectedFields: []string{"from", "html", "subject", "to"},
			Invoke: func(c *Client) error {
				_, err := c.Batch.SendWithOptions(ctx, []*SendEmailRequest{
					{From: "sender@example.com", To: []string{"to@example.com"}, Subject: "Hi", Html: "<p>hi</p>"},
				}, &BatchSendEmailOptions{IdempotencyKey: "batch-1", BatchValidation: BatchValidationPermissive})
				return err
			},
		},
		{
			Name:           "Emails.ListAttachments",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/emails/{email_id}/attachments",
			ExpectedMethod: "GET",
			ExpectedPath:   "/emails/id/attachments",
			Invoke: func(c *Client) error {
				_, err := c.Emails.ListAttachments("id")
				return err
			},
		},
		{
			Name:           "Emails.GetAttachment",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/emails/{email_id}/attachments/{attachment_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/emails/id/attachments/att_1",
			Invoke: func(c *Client) error {
				_, err := c.Emails.GetAttachment("id", "att_1")
				return err
			},
		},
		{
			Name:           "Emails.Receiving.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/emails/receiving",
			ExpectedMethod: "GET",
			ExpectedPath:   "/emails/receiving",
			Invoke: func(c *Client) error {
				_, err := c.Emails.Receiving.List()
				return err
			},
		},
		{
			Name:           "Emails.Receiving.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/emails/receiving/{email_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/emails/receiving/id",
			Invoke: func(c *Client) error {
				_, err := c.Emails.Receiving.Get("id")
				return err
			},
		},
		{
			Name:           "Emails.Receiving.ListAttachments",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/emails/receiving/{email_id}/attachments",
			ExpectedMethod: "GET",
			ExpectedPath:   "/emails/receiving/id/attachments",
			Invoke: func(c *Client) error {
				_, err := c.Emails.Receiving.ListAttachments("id")
				return err
			},
		},
		{
			Name:           "Emails.Receiving.GetAttachment",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/emails/receiving/{email_id}/attachments/{attachment_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/emails/receiving/id/attachments/att_1",
			Invoke: func(c *Client) error {
				_, err := c.Emails.Receiving.GetAttachment("id", "att_1")
				return err
			},
		},
		{
			Name:           "Emails.Metrics",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/emails/metrics",
			ExpectedMethod: "GET",
			ExpectedPath:   "/emails/metrics",
			Invoke: func(c *Client) error {
				_, err := c.Emails.Metrics()
				return err
			},
		},

		// Domains, Forge, Connect Link, Claims (11 OpenAPI ops)
		{
			Name:           "Domains.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/domains",
			ExpectedMethod: "GET",
			ExpectedPath:   "/domains",
			Invoke: func(c *Client) error {
				_, err := c.Domains.List()
				return err
			},
		},
		{
			Name:           "Domains.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/domains",
			ExpectedMethod: "POST",
			ExpectedPath:   "/domains",
			ExpectedFields: []string{"capabilities", "click_tracking", "custom_return_path", "name", "open_tracking", "receive_through_parent", "region", "subdomains_enabled", "tls", "tracking_subdomain"},
			Invoke: func(c *Client) error {
				_, err := c.Domains.Create(&CreateDomainRequest{
					Name:                 "example.com",
					Region:               "eu-central-1",
					CustomReturnPath:     "send",
					Tls:                  Enforced,
					TrackingSubdomain:    "links",
					OpenTracking:         contractBoolPtr(true),
					ClickTracking:        contractBoolPtr(true),
					Capabilities:         &DomainCapabilities{Sending: DomainCapabilityStatusEnabled, Receiving: DomainCapabilityStatusDisabled},
					SubdomainsEnabled:    contractBoolPtr(false),
					ReceiveThroughParent: contractBoolPtr(false),
				})
				return err
			},
		},
		{
			Name:           "Domains.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/domains/{domain_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/domains/id",
			Invoke: func(c *Client) error {
				_, err := c.Domains.Get("id")
				return err
			},
		},
		{
			Name:           "Domains.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/domains/{domain_id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/domains/id",
			ExpectedFields: []string{"capabilities", "click_tracking", "open_tracking", "subdomains_enabled", "tls", "tracking_subdomain"},
			Invoke: func(c *Client) error {
				req := &UpdateDomainRequest{
					Tls:               Enforced,
					TrackingSubdomain: "links",
					Capabilities:      &DomainCapabilities{Sending: DomainCapabilityStatusEnabled, Receiving: DomainCapabilityStatusEnabled},
				}
				req.SetOpenTracking(true)
				req.SetClickTracking(false)
				req.SetSubdomainsEnabled(true)
				_, err := c.Domains.Update("id", req)
				return err
			},
		},
		{
			Name:           "Domains.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/domains/{domain_id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/domains/id",
			Invoke: func(c *Client) error {
				_, err := c.Domains.Remove("id")
				return err
			},
		},
		{
			Name:           "Domains.Verify",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/domains/{domain_id}/verify",
			ExpectedMethod: "POST",
			ExpectedPath:   "/domains/id/verify",
			ExpectedFields: []string{"scope"},
			Invoke: func(c *Client) error {
				_, err := c.Domains.VerifyWithOptions(ctx, "id", &VerifyDomainOptions{Scope: []VerifyDomainScope{VerifyDomainScopeForge}})
				return err
			},
		},
		{
			Name:           "DomainForge.Enable",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/domains/{domain_id}/forge",
			ExpectedMethod: "POST",
			ExpectedPath:   "/domains/id/forge",
			ExpectedFields: []string{"custom_return_path"},
			Invoke: func(c *Client) error {
				_, err := c.DomainForge.Enable("id", &EnableDomainForgeRequest{CustomReturnPath: "send"})
				return err
			},
		},
		{
			Name:           "Domains.GetConnectLink",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/domains/{domain_id}/connect-link",
			ExpectedMethod: "GET",
			ExpectedPath:   "/domains/id/connect-link",
			Invoke: func(c *Client) error {
				_, err := c.Domains.GetConnectLink("id")
				return err
			},
		},
		{
			Name:           "DomainClaims.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/domains/claim",
			ExpectedMethod: "POST",
			ExpectedPath:   "/domains/claim",
			ExpectedFields: []string{"click_tracking", "custom_return_path", "name", "open_tracking", "region", "tracking_subdomain"},
			Invoke: func(c *Client) error {
				_, err := c.DomainClaims.Create(&CreateDomainClaimRequest{
					Name:              "example.com",
					Region:            "us-east-1",
					CustomReturnPath:  "send",
					TrackingSubdomain: "links",
					OpenTracking:      contractBoolPtr(true),
					ClickTracking:     contractBoolPtr(true),
				})
				return err
			},
		},
		{
			Name:           "DomainClaims.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/domains/{domain_id}/claim",
			ExpectedMethod: "GET",
			ExpectedPath:   "/domains/id/claim",
			Invoke: func(c *Client) error {
				_, err := c.DomainClaims.Get("id")
				return err
			},
		},
		{
			Name:           "DomainClaims.Verify",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/domains/{domain_id}/claim/verify",
			ExpectedMethod: "POST",
			ExpectedPath:   "/domains/id/claim/verify",
			Invoke: func(c *Client) error {
				_, err := c.DomainClaims.Verify("id")
				return err
			},
		},

		// API Keys (4 OpenAPI ops)
		{
			Name:           "ApiKeys.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/api-keys",
			ExpectedMethod: "GET",
			ExpectedPath:   "/api-keys",
			Invoke: func(c *Client) error {
				_, err := c.ApiKeys.List()
				return err
			},
		},
		{
			Name:           "ApiKeys.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/api-keys",
			ExpectedMethod: "POST",
			ExpectedPath:   "/api-keys",
			ExpectedFields: []string{"domain_id", "name", "permission"},
			Invoke: func(c *Client) error {
				_, err := c.ApiKeys.Create(&CreateApiKeyRequest{Name: "key", Permission: "sending_access", DomainId: "dom_1"})
				return err
			},
		},
		{
			Name:           "ApiKeys.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/api-keys/{api_key_id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/api-keys/id",
			ExpectedFields: []string{"name"},
			Invoke: func(c *Client) error {
				_, err := c.ApiKeys.Update("id", &UpdateApiKeyRequest{Name: "renamed"})
				return err
			},
		},
		{
			Name:           "ApiKeys.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/api-keys/{api_key_id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/api-keys/id",
			Invoke: func(c *Client) error {
				_, err := c.ApiKeys.Remove("id")
				return err
			},
		},

		// OAuth Grants (2 OpenAPI ops)
		{
			Name:           "OAuthGrants.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/oauth/grants",
			ExpectedMethod: "GET",
			ExpectedPath:   "/oauth/grants",
			Invoke: func(c *Client) error {
				_, err := c.OAuthGrants.List()
				return err
			},
		},
		{
			Name:           "OAuthGrants.Revoke",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/oauth/grants/{oauth_grant_id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/oauth/grants/id",
			Invoke: func(c *Client) error {
				_, err := c.OAuthGrants.Revoke("id")
				return err
			},
		},

		// Templates (7 OpenAPI ops)
		{
			Name:           "Templates.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/templates",
			ExpectedMethod: "GET",
			ExpectedPath:   "/templates",
			Invoke: func(c *Client) error {
				_, err := c.Templates.List(nil)
				return err
			},
		},
		{
			Name:           "Templates.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/templates",
			ExpectedMethod: "POST",
			ExpectedPath:   "/templates",
			ExpectedFields: []string{"alias", "from", "html", "name", "reply_to", "subject", "text", "variables"},
			Invoke: func(c *Client) error {
				_, err := c.Templates.Create(&CreateTemplateRequest{
					Name:      "Welcome",
					Alias:     "welcome",
					From:      "hello@example.com",
					Subject:   "Hi",
					ReplyTo:   "reply@example.com",
					Html:      "<p>Hi</p>",
					Text:      "Hi",
					Variables: []*TemplateVariable{{Key: "name", Type: VariableTypeString}},
				})
				return err
			},
		},
		{
			Name:           "Templates.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/templates/{id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/templates/id",
			Invoke: func(c *Client) error {
				_, err := c.Templates.Get("id")
				return err
			},
		},
		{
			Name:           "Templates.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/templates/{id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/templates/id",
			ExpectedFields: []string{"alias", "from", "html", "name", "reply_to", "subject", "text", "variables"},
			Invoke: func(c *Client) error {
				_, err := c.Templates.Update("id", &UpdateTemplateRequest{
					Name:      "Welcome 2",
					Alias:     "welcome-2",
					From:      "hello@example.com",
					Subject:   "Hi",
					ReplyTo:   "reply@example.com",
					Html:      "<p>Hi</p>",
					Text:      "Hi",
					Variables: []*TemplateVariable{{Key: "name", Type: VariableTypeString}},
				})
				return err
			},
		},
		{
			Name:           "Templates.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/templates/{id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/templates/id",
			Invoke: func(c *Client) error {
				_, err := c.Templates.Remove("id")
				return err
			},
		},
		{
			Name:           "Templates.Publish",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/templates/{id}/publish",
			ExpectedMethod: "POST",
			ExpectedPath:   "/templates/id/publish",
			Invoke: func(c *Client) error {
				_, err := c.Templates.Publish("id")
				return err
			},
		},
		{
			Name:           "Templates.Duplicate",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/templates/{id}/duplicate",
			ExpectedMethod: "POST",
			ExpectedPath:   "/templates/id/duplicate",
			Invoke: func(c *Client) error {
				_, err := c.Templates.Duplicate("id")
				return err
			},
		},

		// Audiences (4 deprecated OpenAPI ops - SDK delegates to /segments)
		{
			Name:           "Audiences.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/audiences",
			ExpectedMethod: "GET",
			ExpectedPath:   "/segments",
			Invoke: func(c *Client) error {
				_, err := c.Audiences.List()
				return err
			},
		},
		{
			Name:           "Audiences.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/audiences",
			ExpectedMethod: "POST",
			ExpectedPath:   "/segments",
			ExpectedFields: []string{"name"},
			Invoke: func(c *Client) error {
				_, err := c.Audiences.Create(&CreateAudienceRequest{Name: "aud"})
				return err
			},
		},
		{
			Name:           "Audiences.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/audiences/{id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/segments/id",
			Invoke: func(c *Client) error {
				_, err := c.Audiences.Get("id")
				return err
			},
		},
		{
			Name:           "Audiences.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/audiences/{id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/segments/id",
			Invoke: func(c *Client) error {
				_, err := c.Audiences.Remove("id")
				return err
			},
		},

		// Contacts & Contact Imports (8 OpenAPI ops)
		{
			Name:           "Contacts.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/contacts",
			ExpectedMethod: "GET",
			ExpectedPath:   "/contacts",
			Invoke: func(c *Client) error {
				_, err := c.Contacts.List(nil)
				return err
			},
		},
		{
			Name:           "Contacts.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/contacts",
			ExpectedMethod: "POST",
			ExpectedPath:   "/contacts",
			ExpectedFields: []string{"email", "first_name", "last_name", "properties", "segments", "topics", "unsubscribed"},
			Invoke: func(c *Client) error {
				_, err := c.Contacts.Create(&CreateContactRequest{
					Email:        "user@example.com",
					FirstName:    "Ada",
					LastName:     "Lovelace",
					Unsubscribed: true,
					Properties:   map[string]any{"plan": "pro"},
					Segments:     []ContactSegmentRef{{Id: "seg_1"}},
					Topics:       []TopicSubscriptionUpdate{{Id: "top_1", Subscription: "opt_in"}},
				})
				return err
			},
		},
		{
			Name:           "Contacts.Imports.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/contacts/imports",
			ExpectedMethod: "GET",
			ExpectedPath:   "/contacts/imports",
			Invoke: func(c *Client) error {
				_, err := c.Contacts.Imports.List(nil)
				return err
			},
		},
		{
			Name:           "Contacts.Imports.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/contacts/imports",
			ExpectedMethod: "POST",
			ExpectedPath:   "/contacts/imports",
			ExpectedFields: []string{"column_map", "file", "on_conflict", "segments", "topics"},
			Invoke: func(c *Client) error {
				_, err := c.Contacts.Imports.Create(&CreateContactImportRequest{
					File:       []byte("email\nuser@example.com\n"),
					ColumnMap:  map[string]any{"email": "email"},
					OnConflict: "upsert",
					Segments:   []ContactImportSegment{{Id: "seg_1"}},
					Topics:     []TopicSubscriptionUpdate{{Id: "top_1", Subscription: "opt_in"}},
				})
				return err
			},
		},
		{
			Name:           "Contacts.Imports.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/contacts/imports/{id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/contacts/imports/id",
			Invoke: func(c *Client) error {
				_, err := c.Contacts.Imports.Get("id")
				return err
			},
		},
		{
			Name:           "Contacts.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/contacts/{id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/contacts/id",
			Invoke: func(c *Client) error {
				_, err := c.Contacts.Get(&GetContactOptions{Id: "id"})
				return err
			},
		},
		{
			Name:           "Contacts.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/contacts/{id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/contacts/id",
			ExpectedFields: []string{"first_name", "id", "last_name", "properties", "unsubscribed"},
			Invoke: func(c *Client) error {
				req := &UpdateContactRequest{
					Id:         "id",
					FirstName:  "Ada",
					LastName:   "Lovelace",
					Properties: map[string]any{"plan": "pro"},
				}
				req.SetUnsubscribed(false)
				_, err := c.Contacts.Update(req)
				return err
			},
		},
		{
			Name:           "Contacts.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/contacts/{id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/contacts/id",
			Invoke: func(c *Client) error {
				_, err := c.Contacts.Remove(&RemoveContactOptions{Id: "id"})
				return err
			},
		},

		// Broadcasts (10 OpenAPI ops)
		{
			Name:           "Broadcasts.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/broadcasts",
			ExpectedMethod: "GET",
			ExpectedPath:   "/broadcasts",
			Invoke: func(c *Client) error {
				_, err := c.Broadcasts.List()
				return err
			},
		},
		{
			Name:           "Broadcasts.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/broadcasts",
			ExpectedMethod: "POST",
			ExpectedPath:   "/broadcasts",
			ExpectedFields: []string{"from", "html", "name", "preview_text", "reply_to", "scheduled_at", "segment_id", "send", "subject", "text", "topic_id"},
			Invoke: func(c *Client) error {
				_, err := c.Broadcasts.Create(&CreateBroadcastRequest{
					SegmentId:   "seg_1",
					From:        "news@example.com",
					Subject:     "News",
					ReplyTo:     []string{"reply@example.com"},
					Html:        "<p>news</p>",
					Text:        "news",
					Name:        "Weekly",
					PreviewText: "Preview",
					TopicId:     "top_1",
					Send:        true,
					ScheduledAt: "in 1 hour",
				})
				return err
			},
		},
		{
			Name:           "Broadcasts.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/broadcasts/{id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/broadcasts/id",
			Invoke: func(c *Client) error {
				_, err := c.Broadcasts.Get("id")
				return err
			},
		},
		{
			Name:           "Broadcasts.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/broadcasts/{id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/broadcasts/id",
			ExpectedFields: []string{"broadcast_id", "from", "html", "name", "preview_text", "reply_to", "segment_id", "subject", "text", "topic_id"},
			Invoke: func(c *Client) error {
				_, err := c.Broadcasts.Update(&UpdateBroadcastRequest{
					BroadcastId: "id",
					SegmentId:   "seg_1",
					From:        "news@example.com",
					Subject:     "News",
					ReplyTo:     []string{"reply@example.com"},
					Html:        "<p>news</p>",
					Text:        "news",
					Name:        "Weekly",
					PreviewText: "Preview",
					TopicId:     "top_1",
				})
				return err
			},
		},
		{
			Name:           "Broadcasts.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/broadcasts/{id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/broadcasts/id",
			Invoke: func(c *Client) error {
				_, err := c.Broadcasts.Remove("id")
				return err
			},
		},
		{
			Name:           "Broadcasts.Send",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/broadcasts/{id}/send",
			ExpectedMethod: "POST",
			ExpectedPath:   "/broadcasts/id/send",
			ExpectedFields: []string{"broadcast_id", "scheduled_at"},
			Invoke: func(c *Client) error {
				_, err := c.Broadcasts.Send(&SendBroadcastRequest{BroadcastId: "id", ScheduledAt: "in 1 hour"})
				return err
			},
		},
		{
			Name:           "Broadcasts.Cancel",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/broadcasts/{id}/cancel",
			ExpectedMethod: "POST",
			ExpectedPath:   "/broadcasts/id/cancel",
			Invoke: func(c *Client) error {
				_, err := c.Broadcasts.Cancel("id")
				return err
			},
		},
		{
			Name:           "Broadcasts.Duplicate",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/broadcasts/{id}/duplicate",
			ExpectedMethod: "POST",
			ExpectedPath:   "/broadcasts/id/duplicate",
			Invoke: func(c *Client) error {
				_, err := c.Broadcasts.Duplicate("id")
				return err
			},
		},
		{
			Name:           "Broadcasts.Recipients",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/broadcasts/{id}/recipients",
			ExpectedMethod: "GET",
			ExpectedPath:   "/broadcasts/id/recipients",
			Invoke: func(c *Client) error {
				_, err := c.Broadcasts.Recipients("id", &ListBroadcastRecipientsOptions{Type: BroadcastRecipientEventTypeDelivered})
				return err
			},
		},
		{
			Name:           "Broadcasts.ClickedLinks",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/broadcasts/{id}/clicked-links",
			ExpectedMethod: "GET",
			ExpectedPath:   "/broadcasts/id/clicked-links",
			Invoke: func(c *Client) error {
				_, err := c.Broadcasts.ClickedLinks("id")
				return err
			},
		},

		// Webhooks (10 OpenAPI ops)
		{
			Name:           "Webhooks.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/webhooks",
			ExpectedMethod: "GET",
			ExpectedPath:   "/webhooks",
			Invoke: func(c *Client) error {
				_, err := c.Webhooks.List()
				return err
			},
		},
		{
			Name:           "Webhooks.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/webhooks",
			ExpectedMethod: "POST",
			ExpectedPath:   "/webhooks",
			ExpectedFields: []string{"endpoint", "events"},
			Invoke: func(c *Client) error {
				_, err := c.Webhooks.Create(&CreateWebhookRequest{
					Endpoint: "https://example.com/hook",
					Events:   []string{EventEmailSent},
				})
				return err
			},
		},
		{
			Name:           "Webhooks.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/webhooks/{webhook_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/webhooks/id",
			Invoke: func(c *Client) error {
				_, err := c.Webhooks.Get("id")
				return err
			},
		},
		{
			Name:           "Webhooks.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/webhooks/{webhook_id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/webhooks/id",
			ExpectedFields: []string{"endpoint", "events", "status"},
			Invoke: func(c *Client) error {
				_, err := c.Webhooks.Update("id", &UpdateWebhookRequest{
					Endpoint: contractStrPtr("https://example.com/hook"),
					Events:   []string{EventEmailDelivered},
					Status:   contractStrPtr("enabled"),
				})
				return err
			},
		},
		{
			Name:           "Webhooks.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/webhooks/{webhook_id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/webhooks/id",
			Invoke: func(c *Client) error {
				_, err := c.Webhooks.Remove("id")
				return err
			},
		},
		{
			Name:           "Webhooks.RotateSigningSecret",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/webhooks/{webhook_id}/signing-secret/rotate",
			ExpectedMethod: "POST",
			ExpectedPath:   "/webhooks/id/signing-secret/rotate",
			Invoke: func(c *Client) error {
				_, err := c.Webhooks.RotateSigningSecret("id")
				return err
			},
		},
		{
			Name:           "Webhooks.ListEvents",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/webhooks/{webhook_id}/events",
			ExpectedMethod: "GET",
			ExpectedPath:   "/webhooks/id/events",
			Invoke: func(c *Client) error {
				_, err := c.Webhooks.ListEvents("id")
				return err
			},
		},
		{
			Name:           "Webhooks.GetEvent",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/webhooks/{webhook_id}/events/{event_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/webhooks/id/events/evt_1",
			Invoke: func(c *Client) error {
				_, err := c.Webhooks.GetEvent("id", "evt_1")
				return err
			},
		},
		{
			Name:           "Webhooks.ReplayEvent",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/webhooks/{webhook_id}/events/{event_id}/replay",
			ExpectedMethod: "POST",
			ExpectedPath:   "/webhooks/id/events/evt_1/replay",
			Invoke: func(c *Client) error {
				_, err := c.Webhooks.ReplayEvent("id", "evt_1")
				return err
			},
		},
		{
			Name:           "Webhooks.ListEventAttempts",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/webhooks/{webhook_id}/events/{event_id}/attempts",
			ExpectedMethod: "GET",
			ExpectedPath:   "/webhooks/id/events/evt_1/attempts",
			Invoke: func(c *Client) error {
				_, err := c.Webhooks.ListEventAttempts("id", "evt_1")
				return err
			},
		},

		// Segments (6 OpenAPI ops)
		{
			Name:           "Segments.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/segments",
			ExpectedMethod: "GET",
			ExpectedPath:   "/segments",
			Invoke: func(c *Client) error {
				_, err := c.Segments.List()
				return err
			},
		},
		{
			Name:           "Segments.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/segments",
			ExpectedMethod: "POST",
			ExpectedPath:   "/segments",
			ExpectedFields: []string{"filter", "name"},
			Invoke: func(c *Client) error {
				_, err := c.Segments.Create(&CreateSegmentRequest{
					Name:   "VIP",
					Filter: map[string]any{"plan": "pro"},
				})
				return err
			},
		},
		{
			Name:           "Segments.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/segments/{id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/segments/id",
			Invoke: func(c *Client) error {
				_, err := c.Segments.Get("id")
				return err
			},
		},
		{
			Name:           "Segments.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/segments/{id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/segments/id",
			ExpectedFields: []string{"name"},
			Invoke: func(c *Client) error {
				_, err := c.Segments.Update("id", &UpdateSegmentRequest{Name: "VIP 2"})
				return err
			},
		},
		{
			Name:           "Segments.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/segments/{id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/segments/id",
			Invoke: func(c *Client) error {
				_, err := c.Segments.Remove("id")
				return err
			},
		},
		{
			Name:           "Contacts.List(SegmentId)",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/segments/{id}/contacts",
			ExpectedMethod: "GET",
			ExpectedPath:   "/segments/id/contacts",
			Invoke: func(c *Client) error {
				_, err := c.Contacts.List(&ListContactsOptions{SegmentId: "id"})
				return err
			},
		},

		// Topics (5 OpenAPI ops)
		{
			Name:           "Topics.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/topics",
			ExpectedMethod: "GET",
			ExpectedPath:   "/topics",
			Invoke: func(c *Client) error {
				_, err := c.Topics.List(nil)
				return err
			},
		},
		{
			Name:           "Topics.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/topics",
			ExpectedMethod: "POST",
			ExpectedPath:   "/topics",
			ExpectedFields: []string{"default_subscription", "description", "name", "visibility"},
			Invoke: func(c *Client) error {
				_, err := c.Topics.Create(&CreateTopicRequest{
					Name:                "News",
					DefaultSubscription: DefaultSubscriptionOptIn,
					Description:         "Updates",
					Visibility:          TopicVisibilityPublic,
				})
				return err
			},
		},
		{
			Name:           "Topics.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/topics/{id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/topics/id",
			Invoke: func(c *Client) error {
				_, err := c.Topics.Get("id")
				return err
			},
		},
		{
			Name:           "Topics.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/topics/{id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/topics/id",
			ExpectedFields: []string{"description", "name", "visibility"},
			Invoke: func(c *Client) error {
				_, err := c.Topics.Update("id", &UpdateTopicRequest{
					Name:        "News 2",
					Description: "Updates 2",
					Visibility:  TopicVisibilityPrivate,
				})
				return err
			},
		},
		{
			Name:           "Topics.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/topics/{id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/topics/id",
			Invoke: func(c *Client) error {
				_, err := c.Topics.Remove("id")
				return err
			},
		},

		// Contact Properties (5 OpenAPI ops)
		{
			Name:           "ContactProperties.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/contact-properties",
			ExpectedMethod: "GET",
			ExpectedPath:   "/contact-properties",
			Invoke: func(c *Client) error {
				_, err := c.ContactProperties.List()
				return err
			},
		},
		{
			Name:           "ContactProperties.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/contact-properties",
			ExpectedMethod: "POST",
			ExpectedPath:   "/contact-properties",
			ExpectedFields: []string{"fallback_value", "key", "type"},
			Invoke: func(c *Client) error {
				_, err := c.ContactProperties.Create(&CreateContactPropertyRequest{
					Key:           "plan",
					Type:          "string",
					FallbackValue: "free",
				})
				return err
			},
		},
		{
			Name:           "ContactProperties.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/contact-properties/{id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/contact-properties/id",
			Invoke: func(c *Client) error {
				_, err := c.ContactProperties.Get("id")
				return err
			},
		},
		{
			Name:           "ContactProperties.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/contact-properties/{id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/contact-properties/id",
			ExpectedFields: []string{"fallback_value"},
			Invoke: func(c *Client) error {
				_, err := c.ContactProperties.Update(&UpdateContactPropertyRequest{Id: "id", FallbackValue: "pro"})
				return err
			},
		},
		{
			Name:           "ContactProperties.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/contact-properties/{id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/contact-properties/id",
			Invoke: func(c *Client) error {
				_, err := c.ContactProperties.Remove("id")
				return err
			},
		},

		// Contact Segments & Contact Topics (5 OpenAPI ops)
		{
			Name:           "Contacts.Segments.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/contacts/{contact_id}/segments",
			ExpectedMethod: "GET",
			ExpectedPath:   "/contacts/id/segments",
			Invoke: func(c *Client) error {
				_, err := c.Contacts.Segments.List(&ListContactSegmentsRequest{ContactId: "id"})
				return err
			},
		},
		{
			Name:           "Contacts.Segments.Add",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/contacts/{contact_id}/segments/{segment_id}",
			ExpectedMethod: "POST",
			ExpectedPath:   "/contacts/id/segments/seg_1",
			Invoke: func(c *Client) error {
				_, err := c.Contacts.Segments.Add(&AddContactSegmentRequest{ContactId: "id", SegmentId: "seg_1"})
				return err
			},
		},
		{
			Name:           "Contacts.Segments.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/contacts/{contact_id}/segments/{segment_id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/contacts/id/segments/seg_1",
			Invoke: func(c *Client) error {
				_, err := c.Contacts.Segments.Remove(&RemoveContactSegmentRequest{ContactId: "id", SegmentId: "seg_1"})
				return err
			},
		},
		{
			Name:           "Contacts.Topics.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/contacts/{contact_id}/topics",
			ExpectedMethod: "GET",
			ExpectedPath:   "/contacts/id/topics",
			Invoke: func(c *Client) error {
				_, err := c.Contacts.Topics.List("id")
				return err
			},
		},
		{
			Name:           "Contacts.Topics.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/contacts/{contact_id}/topics",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/contacts/id/topics",
			ExpectedFields: []string{"id", "subscription"},
			Invoke: func(c *Client) error {
				_, err := c.Contacts.Topics.Update(&UpdateContactTopicsRequest{
					Id:     "id",
					Topics: []TopicSubscriptionUpdate{{Id: "top_1", Subscription: "opt_in"}},
				})
				return err
			},
		},

		// Logs (2 OpenAPI ops)
		{
			Name:           "Logs.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/logs",
			ExpectedMethod: "GET",
			ExpectedPath:   "/logs",
			Invoke: func(c *Client) error {
				_, err := c.Logs.List()
				return err
			},
		},
		{
			Name:           "Logs.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/logs/{log_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/logs/id",
			Invoke: func(c *Client) error {
				_, err := c.Logs.Get("id")
				return err
			},
		},

		// Automations & Runs (11 OpenAPI ops)
		{
			Name:           "Automations.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/automations",
			ExpectedMethod: "GET",
			ExpectedPath:   "/automations",
			Invoke: func(c *Client) error {
				_, err := c.Automations.List()
				return err
			},
		},
		{
			Name:           "Automations.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/automations",
			ExpectedMethod: "POST",
			ExpectedPath:   "/automations",
			ExpectedFields: []string{"connections", "name", "status", "steps"},
			Invoke: func(c *Client) error {
				_, err := c.Automations.Create(&CreateAutomationRequest{
					Name:        "Onboarding",
					Status:      AutomationStatusEnabled,
					Steps:       []AutomationStep{{Key: "t", Type: AutomationStepTypeTrigger, Config: map[string]any{"event_name": "signup"}}},
					Connections: []AutomationConnection{},
				})
				return err
			},
		},
		{
			Name:           "Automations.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/automations/{automation_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/automations/id",
			Invoke: func(c *Client) error {
				_, err := c.Automations.Get("id")
				return err
			},
		},
		{
			Name:           "Automations.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/automations/{automation_id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/automations/id",
			ExpectedFields: []string{"connections", "name", "status", "steps"},
			Invoke: func(c *Client) error {
				_, err := c.Automations.Update("id", &UpdateAutomationRequest{
					Name:        "Onboarding 2",
					Status:      AutomationStatusDisabled,
					Steps:       []AutomationStep{{Key: "t", Type: AutomationStepTypeTrigger, Config: map[string]any{"event_name": "signup"}}},
					Connections: []AutomationConnection{{From: "a", To: "b"}},
				})
				return err
			},
		},
		{
			Name:           "Automations.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/automations/{automation_id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/automations/id",
			Invoke: func(c *Client) error {
				_, err := c.Automations.Remove("id")
				return err
			},
		},
		{
			Name:           "Automations.Duplicate",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/automations/{automation_id}/duplicate",
			ExpectedMethod: "POST",
			ExpectedPath:   "/automations/id/duplicate",
			Invoke: func(c *Client) error {
				_, err := c.Automations.Duplicate("id")
				return err
			},
		},
		{
			Name:           "Automations.StopWithOptions",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/automations/{automation_id}/stop",
			ExpectedMethod: "POST",
			ExpectedPath:   "/automations/id/stop",
			ExpectedFields: []string{"drain"},
			Invoke: func(c *Client) error {
				_, err := c.Automations.StopWithOptions(ctx, "id", &StopAutomationOptions{Drain: true})
				return err
			},
		},
		{
			Name:           "Automations.ListRuns",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/automations/{automation_id}/runs",
			ExpectedMethod: "GET",
			ExpectedPath:   "/automations/id/runs",
			Invoke: func(c *Client) error {
				_, err := c.Automations.ListRuns("id")
				return err
			},
		},
		{
			Name:           "Automations.GetRun",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/automations/{automation_id}/runs/{run_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/automations/id/runs/run_1",
			Invoke: func(c *Client) error {
				_, err := c.Automations.GetRun("id", "run_1")
				return err
			},
		},
		{
			Name:           "Automations.CancelRun",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/automations/{automation_id}/runs/{run_id}/cancel",
			ExpectedMethod: "POST",
			ExpectedPath:   "/automations/id/runs/run_1/cancel",
			Invoke: func(c *Client) error {
				_, err := c.Automations.CancelRun("id", "run_1")
				return err
			},
		},
		{
			Name:           "Automations.RetryRun",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/automations/{automation_id}/runs/{run_id}/retry",
			ExpectedMethod: "POST",
			ExpectedPath:   "/automations/id/runs/run_1/retry",
			Invoke: func(c *Client) error {
				_, err := c.Automations.RetryRun("id", "run_1")
				return err
			},
		},

		// Events (6 OpenAPI ops)
		{
			Name:           "Events.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/events",
			ExpectedMethod: "GET",
			ExpectedPath:   "/events",
			Invoke: func(c *Client) error {
				_, err := c.Events.List()
				return err
			},
		},
		{
			Name:           "Events.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/events",
			ExpectedMethod: "POST",
			ExpectedPath:   "/events",
			ExpectedFields: []string{"name", "schema"},
			Invoke: func(c *Client) error {
				_, err := c.Events.Create(&CreateEventRequest{
					Name:   "signup",
					Schema: map[string]string{"plan": EventSchemaTypeString},
				})
				return err
			},
		},
		{
			Name:           "Events.Send",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/events/send",
			ExpectedMethod: "POST",
			ExpectedPath:   "/events/send",
			ExpectedFields: []string{"contact_id", "email", "event", "payload"},
			Invoke: func(c *Client) error {
				_, err := c.Events.Send(&SendEventRequest{
					Event:     "signup",
					ContactId: "con_1",
					Email:     "user@example.com",
					Payload:   map[string]any{"plan": "pro"},
				})
				return err
			},
		},
		{
			Name:           "Events.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/events/{identifier}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/events/signup",
			Invoke: func(c *Client) error {
				_, err := c.Events.Get("signup")
				return err
			},
		},
		{
			Name:           "Events.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/events/{identifier}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/events/signup",
			ExpectedFields: []string{"schema"},
			Invoke: func(c *Client) error {
				_, err := c.Events.Update("signup", &UpdateEventRequest{Schema: map[string]string{"plan": EventSchemaTypeString}})
				return err
			},
		},
		{
			Name:           "Events.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/events/{identifier}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/events/signup",
			Invoke: func(c *Client) error {
				_, err := c.Events.Remove("signup")
				return err
			},
		},

		// Suppressions (6 OpenAPI ops)
		{
			Name:           "Suppressions.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/suppressions",
			ExpectedMethod: "GET",
			ExpectedPath:   "/suppressions",
			Invoke: func(c *Client) error {
				_, err := c.Suppressions.List(nil)
				return err
			},
		},
		{
			Name:           "Suppressions.Add",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/suppressions",
			ExpectedMethod: "POST",
			ExpectedPath:   "/suppressions",
			ExpectedFields: []string{"email"},
			Invoke: func(c *Client) error {
				_, err := c.Suppressions.Add(&AddSuppressionRequest{Email: "user@example.com"})
				return err
			},
		},
		{
			Name:           "Suppressions.Batch.Add",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/suppressions/batch/add",
			ExpectedMethod: "POST",
			ExpectedPath:   "/suppressions/batch/add",
			ExpectedFields: []string{"emails"},
			Invoke: func(c *Client) error {
				_, err := c.Suppressions.Batch.Add(&BatchAddSuppressionsRequest{Emails: []string{"user@example.com"}})
				return err
			},
		},
		{
			Name:           "Suppressions.Batch.Remove",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/suppressions/batch/remove",
			ExpectedMethod: "POST",
			ExpectedPath:   "/suppressions/batch/remove",
			ExpectedFields: []string{"emails"},
			Invoke: func(c *Client) error {
				_, err := c.Suppressions.Batch.Remove(&BatchRemoveSuppressionsRequest{Emails: []string{"user@example.com"}})
				return err
			},
		},
		{
			Name:           "Suppressions.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/suppressions/{suppression}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/suppressions/id",
			Invoke: func(c *Client) error {
				_, err := c.Suppressions.Get("id")
				return err
			},
		},
		{
			Name:           "Suppressions.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/suppressions/{suppression}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/suppressions/id",
			Invoke: func(c *Client) error {
				_, err := c.Suppressions.Remove("id")
				return err
			},
		},

		// Usage (1 OpenAPI op)
		{
			Name:           "Usage.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/usage",
			ExpectedMethod: "GET",
			ExpectedPath:   "/usage",
			Invoke: func(c *Client) error {
				_, err := c.Usage.Get()
				return err
			},
		},

		// Inboxes, Agent, Labels, Threads, Thread Labels, Thread Emails, Drafts (29 OpenAPI ops)
		{
			Name:           "Inboxes.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/inboxes",
			ExpectedMethod: "GET",
			ExpectedPath:   "/inboxes",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.List(nil)
				return err
			},
		},
		{
			Name:           "Inboxes.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/inboxes",
			ExpectedMethod: "POST",
			ExpectedPath:   "/inboxes",
			ExpectedFields: []string{"email_address", "forwarding", "from_name", "name"},
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Create(&CreateInboxRequest{
					EmailAddress: "support@example.com",
					Name:         "Support",
					FromName:     "Support Team",
					Forwarding:   true,
				})
				return err
			},
		},
		{
			Name:           "Inboxes.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/inboxes/{inbox_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/inboxes/id",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Get("id")
				return err
			},
		},
		{
			Name:           "Inboxes.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/inboxes/{inbox_id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/inboxes/id",
			ExpectedFields: []string{"from_name", "name"},
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Update("id", &UpdateInboxRequest{
					Name:     "Support",
					FromName: contractStrPtr("Support Team"),
				})
				return err
			},
		},
		{
			Name:           "Inboxes.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/inboxes/{inbox_id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/inboxes/id",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Remove("id")
				return err
			},
		},
		{
			Name:           "Inboxes.Agent.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/inboxes/{inbox_id}/agent",
			ExpectedMethod: "GET",
			ExpectedPath:   "/inboxes/id/agent",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Agent.Get("id")
				return err
			},
		},
		{
			Name:           "Inboxes.Agent.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/inboxes/{inbox_id}/agent",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/inboxes/id/agent",
			ExpectedFields: []string{"actions", "instructions", "tone"},
			Invoke: func(c *Client) error {
				tone := InboxAgentToneConciseCasual
				_, err := c.Inboxes.Agent.Update("id", &UpdateInboxAgentRequest{
					Instructions: contractStrPtr("Be concise"),
					Tone:         &tone,
					Actions:      []InboxAgentAction{InboxAgentActionDraftReply},
				})
				return err
			},
		},
		{
			Name:           "Inboxes.Labels.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/inboxes/{inbox_id}/labels",
			ExpectedMethod: "GET",
			ExpectedPath:   "/inboxes/id/labels",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Labels.List("id")
				return err
			},
		},
		{
			Name:           "Inboxes.Labels.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/inboxes/{inbox_id}/labels",
			ExpectedMethod: "POST",
			ExpectedPath:   "/inboxes/id/labels",
			ExpectedFields: []string{"color", "name"},
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Labels.Create("id", &CreateInboxLabelRequest{Name: "VIP", Color: "#000000"})
				return err
			},
		},
		{
			Name:           "Inboxes.Labels.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/inboxes/{inbox_id}/labels/{label_id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/inboxes/id/labels/lbl_1",
			ExpectedFields: []string{"color", "name"},
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Labels.Update("id", "lbl_1", &UpdateInboxLabelRequest{Name: "VIP 2", Color: "#ffffff"})
				return err
			},
		},
		{
			Name:           "Inboxes.Labels.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/inboxes/{inbox_id}/labels/{label_id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/inboxes/id/labels/lbl_1",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Labels.Remove("id", "lbl_1")
				return err
			},
		},
		{
			Name:           "Inboxes.Threads.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/inboxes/{inbox_id}/threads",
			ExpectedMethod: "GET",
			ExpectedPath:   "/inboxes/id/threads",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Threads.List("id", nil)
				return err
			},
		},
		{
			Name:           "Inboxes.Threads.Search",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/inboxes/{inbox_id}/threads/search",
			ExpectedMethod: "GET",
			ExpectedPath:   "/inboxes/id/threads/search",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Threads.Search("id", &SearchInboxThreadsOptions{Query: "invoice"})
				return err
			},
		},
		{
			Name:           "Inboxes.Threads.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/inboxes/{inbox_id}/threads/{thread_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/inboxes/id/threads/thr_1",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Threads.Get("id", "thr_1")
				return err
			},
		},
		{
			Name:           "Inboxes.Threads.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/inboxes/{inbox_id}/threads/{thread_id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/inboxes/id/threads/thr_1",
			ExpectedFields: []string{"folder", "read"},
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Threads.Update("id", "thr_1", &UpdateInboxThreadRequest{
					Read:   contractBoolPtr(true),
					Folder: InboxMoveThreadFolderArchive,
				})
				return err
			},
		},
		{
			Name:           "Inboxes.Threads.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/inboxes/{inbox_id}/threads/{thread_id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/inboxes/id/threads/thr_1",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Threads.Remove("id", "thr_1")
				return err
			},
		},
		{
			Name:           "Inboxes.Threads.Labels.Add",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/inboxes/{inbox_id}/threads/{thread_id}/labels",
			ExpectedMethod: "POST",
			ExpectedPath:   "/inboxes/id/threads/thr_1/labels",
			ExpectedFields: []string{"labels"},
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Threads.Labels.Add("id", "thr_1", &AddInboxThreadLabelsRequest{Labels: []string{"lbl_1"}})
				return err
			},
		},
		{
			Name:           "Inboxes.Threads.Labels.Set",
			OpenAPIMethod:  "PUT",
			OpenAPIPath:    "/inboxes/{inbox_id}/threads/{thread_id}/labels",
			ExpectedMethod: "PUT",
			ExpectedPath:   "/inboxes/id/threads/thr_1/labels",
			ExpectedFields: []string{"labels"},
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Threads.Labels.Set("id", "thr_1", &SetInboxThreadLabelsRequest{Labels: []string{"lbl_1"}})
				return err
			},
		},
		{
			Name:           "Inboxes.Threads.Labels.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/inboxes/{inbox_id}/threads/{thread_id}/labels/{label_id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/inboxes/id/threads/thr_1/labels/lbl_1",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Threads.Labels.Remove("id", "thr_1", "lbl_1")
				return err
			},
		},
		{
			Name:           "Inboxes.Threads.Emails.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/inboxes/{inbox_id}/threads/{thread_id}/emails",
			ExpectedMethod: "GET",
			ExpectedPath:   "/inboxes/id/threads/thr_1/emails",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Threads.Emails.List("id", "thr_1", nil)
				return err
			},
		},
		{
			Name:           "Inboxes.Threads.Emails.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/inboxes/{inbox_id}/threads/{thread_id}/emails/{email_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/inboxes/id/threads/thr_1/emails/em_1",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Threads.Emails.Get("id", "thr_1", "em_1")
				return err
			},
		},
		{
			Name:           "Inboxes.Threads.Emails.Reply",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/inboxes/{inbox_id}/threads/{thread_id}/emails/{email_id}/reply",
			ExpectedMethod: "POST",
			ExpectedPath:   "/inboxes/id/threads/thr_1/emails/em_1/reply",
			ExpectedFields: []string{"attachments", "bcc", "cc", "headers", "html", "reply_all", "subject", "text"},
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Threads.Emails.Reply("id", "thr_1", "em_1", &ReplyInboxThreadEmailRequest{
					Cc:          []string{"cc@example.com"},
					Bcc:         []string{"bcc@example.com"},
					Html:        "<p>reply</p>",
					Text:        "reply",
					Subject:     "Re: Hi",
					ReplyAll:    true,
					Attachments: []*Attachment{{Filename: "a.txt", Content: []byte("hi")}},
					Headers:     map[string]string{"X-Test": "1"},
				})
				return err
			},
		},
		{
			Name:           "Inboxes.Threads.Emails.Forward",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/inboxes/{inbox_id}/threads/{thread_id}/emails/{email_id}/forward",
			ExpectedMethod: "POST",
			ExpectedPath:   "/inboxes/id/threads/thr_1/emails/em_1/forward",
			ExpectedFields: []string{"attachments", "bcc", "cc", "headers", "html", "subject", "text", "to"},
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Threads.Emails.Forward("id", "thr_1", "em_1", &ForwardInboxThreadEmailRequest{
					To:          []string{"to@example.com"},
					Cc:          []string{"cc@example.com"},
					Bcc:         []string{"bcc@example.com"},
					Html:        "<p>fwd</p>",
					Text:        "fwd",
					Subject:     "Fwd: Hi",
					Attachments: []*Attachment{{Filename: "a.txt", Content: []byte("hi")}},
					Headers:     map[string]string{"X-Test": "1"},
				})
				return err
			},
		},
		{
			Name:           "Inboxes.Drafts.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/inboxes/{inbox_id}/drafts",
			ExpectedMethod: "GET",
			ExpectedPath:   "/inboxes/id/drafts",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Drafts.List("id", nil)
				return err
			},
		},
		{
			Name:           "Inboxes.Drafts.Create",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/inboxes/{inbox_id}/drafts",
			ExpectedMethod: "POST",
			ExpectedPath:   "/inboxes/id/drafts",
			ExpectedFields: []string{"attachments", "bcc", "cc", "html", "reply_to_email_id", "subject", "text", "thread_id", "to"},
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Drafts.Create("id", &CreateInboxDraftRequest{
					To:             []string{"to@example.com"},
					Cc:             []string{"cc@example.com"},
					Bcc:            []string{"bcc@example.com"},
					Subject:        "Draft",
					Html:           "<p>draft</p>",
					Text:           "draft",
					Attachments:    []*InboxDraftAttachmentInput{{Filename: "a.txt", Content: []byte("hi")}},
					ThreadId:       "thr_1",
					ReplyToEmailId: "em_1",
				})
				return err
			},
		},
		{
			Name:           "Inboxes.Drafts.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/inboxes/{inbox_id}/drafts/{draft_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/inboxes/id/drafts/dr_1",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Drafts.Get("id", "dr_1")
				return err
			},
		},
		{
			Name:           "Inboxes.Drafts.Update",
			OpenAPIMethod:  "PATCH",
			OpenAPIPath:    "/inboxes/{inbox_id}/drafts/{draft_id}",
			ExpectedMethod: "PATCH",
			ExpectedPath:   "/inboxes/id/drafts/dr_1",
			ExpectedFields: []string{"attachments", "bcc", "cc", "html", "subject", "text", "to"},
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Drafts.Update("id", "dr_1", &UpdateInboxDraftRequest{
					To:          []string{"to@example.com"},
					Cc:          []string{"cc@example.com"},
					Bcc:         []string{"bcc@example.com"},
					Subject:     contractStrPtr("Draft 2"),
					Html:        contractStrPtr("<p>draft 2</p>"),
					Text:        contractStrPtr("draft 2"),
					Attachments: []*InboxDraftAttachmentInput{{Filename: "a.txt", Content: []byte("hi")}},
				})
				return err
			},
		},
		{
			Name:           "Inboxes.Drafts.Remove",
			OpenAPIMethod:  "DELETE",
			OpenAPIPath:    "/inboxes/{inbox_id}/drafts/{draft_id}",
			ExpectedMethod: "DELETE",
			ExpectedPath:   "/inboxes/id/drafts/dr_1",
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Drafts.Remove("id", "dr_1")
				return err
			},
		},
		{
			Name:           "Inboxes.Drafts.Send",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/inboxes/{inbox_id}/drafts/{draft_id}/send",
			ExpectedMethod: "POST",
			ExpectedPath:   "/inboxes/id/drafts/dr_1/send",
			ExpectedFields: []string{"headers"},
			Invoke: func(c *Client) error {
				_, err := c.Inboxes.Drafts.Send("id", "dr_1", &SendInboxDraftRequest{
					Headers: map[string]string{"X-Test": "1"},
				})
				return err
			},
		},

		// Security Checks (4 OpenAPI ops)
		{
			Name:           "SecurityChecks.List",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/security-checks",
			ExpectedMethod: "GET",
			ExpectedPath:   "/security-checks",
			Invoke: func(c *Client) error {
				_, err := c.SecurityChecks.List()
				return err
			},
		},
		{
			Name:           "SecurityChecks.Get",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/security-checks/{security_check_id}",
			ExpectedMethod: "GET",
			ExpectedPath:   "/security-checks/sdks.up_to_date",
			Invoke: func(c *Client) error {
				_, err := c.SecurityChecks.Get(SecurityCheckIdSdksUpToDate)
				return err
			},
		},
		{
			Name:           "SecurityChecks.Recheck",
			OpenAPIMethod:  "POST",
			OpenAPIPath:    "/security-checks/recheck",
			ExpectedMethod: "POST",
			ExpectedPath:   "/security-checks/recheck",
			Invoke: func(c *Client) error {
				_, err := c.SecurityChecks.Recheck()
				return err
			},
		},
		{
			Name:           "SecurityChecks.ListFindings",
			OpenAPIMethod:  "GET",
			OpenAPIPath:    "/security-checks/{security_check_id}/findings",
			ExpectedMethod: "GET",
			ExpectedPath:   "/security-checks/sdks.up_to_date/findings",
			Invoke: func(c *Client) error {
				_, err := c.SecurityChecks.ListFindings(SecurityCheckIdSdksUpToDate)
				return err
			},
		},
	}
}

func extractRequestBodyFields(t *testing.T, r *http.Request) []string {
	t.Helper()
	raw, err := io.ReadAll(r.Body)
	require.NoError(t, err)
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil
	}

	mediaType, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if strings.HasPrefix(mediaType, "multipart/") {
		mr := multipart.NewReader(strings.NewReader(string(raw)), params["boundary"])
		fields := map[string]struct{}{}
		for {
			part, err := mr.NextPart()
			if err == io.EOF {
				break
			}
			require.NoError(t, err)
			if name := part.FormName(); name != "" {
				fields[name] = struct{}{}
			}
		}
		return sortedKeys(fields)
	}

	var decoded any
	require.NoError(t, json.Unmarshal(raw, &decoded))
	switch v := decoded.(type) {
	case map[string]any:
		return sortedMapKeys(v)
	case []any:
		if len(v) == 0 {
			return nil
		}
		if elem, ok := v[0].(map[string]any); ok {
			return sortedMapKeys(elem)
		}
	}
	return nil
}

func sortedKeys(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedMapKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func TestOpenAPIContractAllOperations(t *testing.T) {
	probes := buildOperationProbes()
	assert.Len(t, probes, 150, "SDK must cover all 150 OpenAPI operations")

	var last capturedRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		last = capturedRequest{
			Method:     r.Method,
			Path:       r.URL.Path,
			BodyFields: extractRequestBodyFields(t, r),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/contacts/") && !strings.HasSuffix(r.URL.Path, "/topics") {
			_, _ = w.Write([]byte(`{"object":"contact","id":"id"}`))
			return
		}
		_, _ = w.Write([]byte(`{"object":"list","id":"id","data":[]}`))
	}))
	defer srv.Close()

	c := NewCustomClient(srv.Client(), "i10_test_key")
	baseURL, err := url.Parse(srv.URL + "/")
	require.NoError(t, err)
	c.BaseURL = baseURL

	capturedByOp := make(map[string]capturedRequest, len(probes))
	for _, p := range probes {
		p := p
		t.Run(p.Name, func(t *testing.T) {
			last = capturedRequest{}
			err := p.Invoke(c)
			require.NoError(t, err)
			assert.Equal(t, p.ExpectedMethod, last.Method)
			assert.Equal(t, p.ExpectedPath, last.Path)
			if len(p.ExpectedFields) > 0 {
				expected := append([]string(nil), p.ExpectedFields...)
				sort.Strings(expected)
				assert.Equal(t, expected, last.BodyFields)
			} else {
				assert.Empty(t, last.BodyFields)
			}
			if p.OpenAPIMethod != "" {
				capturedByOp[p.OpenAPIMethod+" "+p.OpenAPIPath] = last
			}
		})
	}

	specPath := os.Getenv("OPENAPI_SPEC")
	if specPath == "" {
		return
	}

	verifyAgainstOpenAPISpec(t, specPath, probes, capturedByOp)
}

type openAPIDoc struct {
	Paths      map[string]map[string]openAPIOperation `yaml:"paths"`
	Components struct {
		Schemas map[string]map[string]any `yaml:"schemas"`
	} `yaml:"components"`
}

type openAPIOperation struct {
	RequestBody *struct {
		Content map[string]struct {
			Schema map[string]any `yaml:"schema"`
		} `yaml:"content"`
	} `yaml:"requestBody"`
}

func resolveOpenAPISchema(doc *openAPIDoc, s map[string]any) map[string]any {
	for s != nil {
		ref, ok := s["$ref"].(string)
		if !ok || !strings.HasPrefix(ref, "#/components/schemas/") {
			return s
		}
		name := strings.TrimPrefix(ref, "#/components/schemas/")
		s = doc.Components.Schemas[name]
	}
	return s
}

func collectOpenAPIBodyProps(doc *openAPIDoc, s map[string]any, out map[string]struct{}) {
	s = resolveOpenAPISchema(doc, s)
	if s == nil {
		return
	}
	for _, key := range []string{"allOf", "oneOf", "anyOf"} {
		if list, ok := s[key].([]any); ok {
			for _, item := range list {
				if sub, ok := item.(map[string]any); ok {
					collectOpenAPIBodyProps(doc, sub, out)
				}
			}
		}
	}
	if props, ok := s["properties"].(map[string]any); ok {
		for name := range props {
			out[name] = struct{}{}
		}
	}
	if items, ok := s["items"].(map[string]any); ok {
		collectOpenAPIBodyProps(doc, items, out)
	}
}

func matchOpenAPIPath(templatePath, actualPath string) bool {
	tSegs := strings.Split(strings.Trim(templatePath, "/"), "/")
	aSegs := strings.Split(strings.Trim(actualPath, "/"), "/")
	if len(tSegs) != len(aSegs) {
		return false
	}
	for i := range tSegs {
		if strings.HasPrefix(tSegs[i], "{") && strings.HasSuffix(tSegs[i], "}") {
			if aSegs[i] == "" {
				return false
			}
			continue
		}
		if tSegs[i] != aSegs[i] {
			return false
		}
	}
	return true
}

func verifyAgainstOpenAPISpec(t *testing.T, specPath string, probes []operationProbe, capturedByOp map[string]capturedRequest) {
	t.Helper()
	raw, err := os.ReadFile(specPath)
	require.NoError(t, err)

	var doc openAPIDoc
	require.NoError(t, yaml.Unmarshal(raw, &doc))

	specOps := make(map[string]openAPIOperation)
	for path, methods := range doc.Paths {
		for method, op := range methods {
			m := strings.ToUpper(method)
			switch m {
			case "GET", "POST", "PUT", "PATCH", "DELETE":
				specOps[m+" "+path] = op
			}
		}
	}

	// Verify every OpenAPI operation is covered by a probe.
	for key := range specOps {
		assert.Contains(t, capturedByOp, key, "OpenAPI operation %s has no SDK probe", key)
	}

	// Known fields emitted by upstream Go SDK request structs beyond the OpenAPI schema:
	// legacy path-ID fields kept for backwards compatibility, and newer domain options.
	knownExtraFields := map[string]map[string]bool{
		"PATCH /emails/{email_id}":   {"id": true},
		"PATCH /contacts/{id}":       {"id": true},
		"PATCH /broadcasts/{id}":     {"broadcast_id": true},
		"POST /broadcasts/{id}/send": {"broadcast_id": true},
		"POST /domains":              {"subdomains_enabled": true, "receive_through_parent": true},
		"PATCH /domains/{domain_id}": {"subdomains_enabled": true},
	}

	// Verify every probe matches the OpenAPI HTTP method, path template, and allowed body fields.
	for _, p := range probes {
		if p.OpenAPIMethod == "" {
			continue
		}
		key := p.OpenAPIMethod + " " + p.OpenAPIPath
		op, exists := specOps[key]
		require.True(t, exists, "probe %s targets unknown OpenAPI op %s", p.Name, key)

		got := capturedByOp[key]
		assert.Equal(t, p.OpenAPIMethod, got.Method, "HTTP method mismatch for %s", p.Name)

		// Deprecated /audiences endpoints intentionally delegate to /segments in the SDK.
		expectedTemplate := p.OpenAPIPath
		if strings.HasPrefix(expectedTemplate, "/audiences") {
			expectedTemplate = strings.Replace(expectedTemplate, "/audiences", "/segments", 1)
		}
		assert.True(t, matchOpenAPIPath(expectedTemplate, got.Path), "path %q does not match OpenAPI template %q for %s", got.Path, expectedTemplate, p.Name)

		allowedProps := map[string]struct{}{}
		if op.RequestBody != nil {
			for _, media := range op.RequestBody.Content {
				collectOpenAPIBodyProps(&doc, media.Schema, allowedProps)
			}
		}
		for _, field := range got.BodyFields {
			if knownExtraFields[key][field] {
				continue
			}
			_, ok := allowedProps[field]
			assert.True(t, ok, "probe %s (%s) sent body field %q not in OpenAPI schema (allowed: %v)", p.Name, key, field, sortedKeys(allowedProps))
		}
	}
}
