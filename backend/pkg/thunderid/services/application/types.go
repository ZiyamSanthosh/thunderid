// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

//nolint:lll
package application

import (
	tidsharing "github.com/thunder-id/thunderid/pkg/thunderid/services/sharing"
	"github.com/thunder-id/thunderid/pkg/thunderidengine/providers"
)

// ApplicationDTO represents the data transfer object for application service operations.
type ApplicationDTO struct {
	ID          string          `json:"id,omitempty" jsonschema:"Application ID. Auto-generated unique identifier."`
	OUID        string          `json:"ouId,omitempty" jsonschema:"Organization unit ID. The OU this application belongs to. Defaults to the system OU."`
	OUHandle    string          `json:"ouHandle,omitempty" jsonschema:"Organization unit handle. Resolved to an ID by the service layer."`
	ProjectID   string          `json:"projectId,omitempty" jsonschema:"Project ID, required where projects are served. Places the application in the project. Its organization unit must belong to the project."`
	Name        string          `json:"name" jsonschema:"Application name."`
	Description string          `json:"description,omitempty" jsonschema:"Optional description of the application's purpose or functionality."`
	Type        ApplicationType `json:"type,omitempty" jsonschema:"Application type. Canonical platform/client class: browser, fullstack, mobile, m2m, mcp, or custom. Required at creation and immutable."`
	Template    string          `json:"template,omitempty" jsonschema:"Application template. Optional. Display metadata identifying the frontend template used to create the application."`
	FlowSecret  string          `json:"flowSecret,omitempty" jsonschema:"Flow Secret used to authenticate when initiating a flow directly via the Flow Execution API. Issued once on creation only to full-stack, custom, and mcp applications that either have no OAuth 2.0 configuration (embedded) or are configured as a confidential, non-redirect OAuth 2.0 client. Browser, mobile, and m2m applications are never issued one."`

	URL       string   `json:"url,omitempty" jsonschema:"Application home URL. Optional. The main URL where your application is hosted."`
	LogoURL   string   `json:"logoUrl,omitempty" jsonschema:"Logo image URL. Optional. Displayed in login pages and application listings."`
	TosURI    string   `json:"tosUri,omitempty" jsonschema:"Terms of Service URI. Optional. Link to your application's terms of service."`
	PolicyURI string   `json:"policyUri,omitempty" jsonschema:"Privacy Policy URI. Optional. Link to your application's privacy policy."`
	Contacts  []string `json:"contacts,omitempty" jsonschema:"Contact email addresses. Optional. Administrative contact emails for this application."`

	providers.InboundAuthProfile
	InboundAuthConfig []providers.InboundAuthConfigWithSecret `json:"inboundAuthConfig,omitempty" jsonschema:"OAuth/OIDC authentication configuration. Required for OAuth-enabled applications. Configure OAuth grant types, redirect URIs, and client authentication methods."`
	Metadata          map[string]interface{}                  `json:"metadata,omitempty" jsonschema:"Generic metadata. Optional arbitrary key-value pairs for consumer use."`

	SharingPolicies []tidsharing.PolicyRequest `json:"-"`
	// Status is the effective access status, set on update results. Never read from a request.
	Status *providers.ApplicationStatusReport `json:"-"`
}

// BasicApplicationResponse represents a simplified response structure for an application.
// Only carries the subset of inbound-profile fields that make sense in the list view, so it
// does not embed InboundAuthProfile (which carries Assertion/LoginConsent/etc.).
type BasicApplicationResponse struct {
	ID                        string          `json:"id,omitempty" jsonschema:"Application ID."`
	Name                      string          `json:"name" jsonschema:"Application name."`
	Description               string          `json:"description,omitempty" jsonschema:"Application description."`
	ProjectID                 string          `json:"projectId,omitempty" jsonschema:"Project ID, if the application is in a project."`
	ClientID                  string          `json:"clientId,omitempty" jsonschema:"OAuth Client ID."`
	LogoURL                   string          `json:"logoUrl,omitempty" jsonschema:"Logo URL."`
	AuthFlowID                string          `json:"authFlowId,omitempty" jsonschema:"Authentication Flow ID."`
	DeviceGrantFlowID         string          `json:"deviceGrantFlowId,omitempty" jsonschema:"Device Grant Flow ID."`
	RegistrationFlowID        string          `json:"registrationFlowId,omitempty" jsonschema:"Registration Flow ID."`
	IsRegistrationFlowEnabled bool            `json:"isRegistrationFlowEnabled" jsonschema:"Registration enabled status."`
	RecoveryFlowID            string          `json:"recoveryFlowId,omitempty" jsonschema:"Recovery Flow ID."`
	IsRecoveryFlowEnabled     bool            `json:"isRecoveryFlowEnabled" jsonschema:"Recovery enabled status."`
	SignOutFlowID             string          `json:"signOutFlowId,omitempty" jsonschema:"Sign-out flow ID."`
	IsSignOutFlowEnabled      bool            `json:"isSignOutFlowEnabled" jsonschema:"Sign-out enabled status."`
	ThemeID                   string          `json:"themeId,omitempty" jsonschema:"Theme ID."`
	LayoutID                  string          `json:"layoutId,omitempty" jsonschema:"Layout ID."`
	Type                      ApplicationType `json:"type,omitempty" jsonschema:"Application type (browser, fullstack, mobile, m2m, mcp, custom)."`
	Template                  string          `json:"template,omitempty" jsonschema:"Application Template."`
	IsReadOnly                bool            `json:"isReadOnly" jsonschema:"Indicates if the application is read-only (declarative/immutable)."`
	// Status is the effective access status, derived at read time.
	Status *providers.ApplicationStatusReport `json:"status,omitempty" jsonschema:"Effective access status. Read-only."`
	// IsOwnedByOU says whether the listed organization unit owns the application rather than being shared it.
	IsOwnedByOU *bool `json:"isOwnedByOU,omitempty" jsonschema:"Whether the listed OU owns the application. Read-only."`
}

// ApplicationListResponse represents the response structure for listing applications.
type ApplicationListResponse struct {
	TotalResults int                        `json:"totalResults"`
	Count        int                        `json:"count"`
	Applications []BasicApplicationResponse `json:"applications"`
}

// ApplicationType identifies the platform/client class of an application. It is the canonical
// discriminator the backend uses to apply type-specific behavior (Flow Secret issuance, direct
// flow initiation, and so on). The free-form Template string remains display metadata only.
type ApplicationType string

// Supported application types.
const (
	ApplicationTypeBrowser   ApplicationType = "browser"
	ApplicationTypeFullStack ApplicationType = "fullstack"
	ApplicationTypeMobile    ApplicationType = "mobile"
	ApplicationTypeM2M       ApplicationType = "m2m"
	ApplicationTypeMCP       ApplicationType = "mcp"
	ApplicationTypeCustom    ApplicationType = "custom"
)

// ClientSecretResponse carries a newly generated client secret. It is returned once, when the secret is
// generated, and no read returns it again.
type ClientSecretResponse struct {
	ClientSecret string `json:"clientSecret"`
	// RevocationIncomplete is set when the secret is stored but revoking the tokens issued while it was
	// being written failed. Regenerating again revokes them.
	RevocationIncomplete bool `json:"revocationIncomplete,omitempty"`
	// Revoked reports that the tokens the old secret issued were revoked. It is false where the server runs no
	// revocation, as on a control plane, and when the revocation was incomplete.
	Revoked bool `json:"-"`
}
