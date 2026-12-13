// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package thunderid

import (
	"github.com/thunder-id/thunderid/pkg/thunderid/services/agent"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/application"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/authzdetail"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/authzenpdp"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/consent"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/credential"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/entity"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/entitytype"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/export"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/flow"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/flowexec"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/governance"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/group"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/httpconnection"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/i18n"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/idp"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/importer"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/layout"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/notificationsender"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/notificationtemplate"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/ou"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/presentation"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/resource"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/role"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/roleassignment"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/serverconfig"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/session"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/theme"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/token"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/user"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/variable"
)

// publicServices holds the running services under their public interfaces. Building it checks at compile
// time that every internal service satisfies its public interface.
type publicServices struct {
	applications             application.Service
	users                    user.Service
	agents                   agent.Service
	groups                   group.Service
	roles                    role.Service
	roleAssignments          roleassignment.Service
	organizationUnits        ou.Service
	entities                 entity.Service
	entityTypes              entitytype.Service
	resources                resource.Service
	identityProviders        idp.Service
	httpConnections          httpconnection.Service
	authZENPDPs              authzenpdp.Service
	notificationSenders      notificationsender.Service
	notificationTemplates    notificationtemplate.Service
	flows                    flow.Service
	flowExecution            flowexec.Service
	sessions                 session.Service
	themes                   theme.Service
	layouts                  layout.Service
	translations             i18n.Service
	serverConfig             serverconfig.Service
	authorizationDetailTypes authzdetail.Service
	presentationDefinitions  presentation.Service
	credentialConfigurations credential.Service
	accountAccess            governance.Service
	consents                 consent.Service
	variables                variable.Service
	export                   export.Service
	importer                 importer.Service
	tokens                   token.Service
}

// Applications returns the application service.
func (i *Instance) Applications() application.Service { return i.services.public.applications }

// Users returns the user service.
func (i *Instance) Users() user.Service { return i.services.public.users }

// Agents returns the agent service.
func (i *Instance) Agents() agent.Service { return i.services.public.agents }

// Groups returns the group service.
func (i *Instance) Groups() group.Service { return i.services.public.groups }

// Roles returns the role service.
func (i *Instance) Roles() role.Service { return i.services.public.roles }

// RoleAssignments returns the role assignment service.
func (i *Instance) RoleAssignments() roleassignment.Service { return i.services.public.roleAssignments }

// OrganizationUnits returns the organization unit service.
func (i *Instance) OrganizationUnits() ou.Service { return i.services.public.organizationUnits }

// Entities returns the entity service, the common base of users, agents and applications.
func (i *Instance) Entities() entity.Service { return i.services.public.entities }

// EntityTypes returns the user and agent type service.
func (i *Instance) EntityTypes() entitytype.Service { return i.services.public.entityTypes }

// Resources returns the resource server service.
func (i *Instance) Resources() resource.Service { return i.services.public.resources }

// IdentityProviders returns the identity provider service.
func (i *Instance) IdentityProviders() idp.Service { return i.services.public.identityProviders }

// HTTPConnections returns the HTTP connection service.
func (i *Instance) HTTPConnections() httpconnection.Service { return i.services.public.httpConnections }

// AuthZENPDPs returns the AuthZEN policy decision point connection service.
func (i *Instance) AuthZENPDPs() authzenpdp.Service { return i.services.public.authZENPDPs }

// NotificationSenders returns the notification sender service.
func (i *Instance) NotificationSenders() notificationsender.Service {
	return i.services.public.notificationSenders
}

// NotificationTemplates returns the notification template service.
func (i *Instance) NotificationTemplates() notificationtemplate.Service {
	return i.services.public.notificationTemplates
}

// Flows returns the flow definition service.
func (i *Instance) Flows() flow.Service { return i.services.public.flows }

// FlowExecution returns the flow execution service.
func (i *Instance) FlowExecution() flowexec.Service { return i.services.public.flowExecution }

// Sessions returns the SSO session service.
func (i *Instance) Sessions() session.Service { return i.services.public.sessions }

// Themes returns the theme service.
func (i *Instance) Themes() theme.Service { return i.services.public.themes }

// Layouts returns the layout service.
func (i *Instance) Layouts() layout.Service { return i.services.public.layouts }

// Translations returns the translation service.
func (i *Instance) Translations() i18n.Service { return i.services.public.translations }

// ServerConfig returns the server configuration service.
func (i *Instance) ServerConfig() serverconfig.Service { return i.services.public.serverConfig }

// AuthorizationDetailTypes returns the authorization detail type service.
func (i *Instance) AuthorizationDetailTypes() authzdetail.Service {
	return i.services.public.authorizationDetailTypes
}

// PresentationDefinitions returns the verifiable presentation definition service.
func (i *Instance) PresentationDefinitions() presentation.Service {
	return i.services.public.presentationDefinitions
}

// CredentialConfigurations returns the verifiable credential configuration service.
func (i *Instance) CredentialConfigurations() credential.Service {
	return i.services.public.credentialConfigurations
}

// AccountAccess returns the account access service, which locks and unlocks accounts.
func (i *Instance) AccountAccess() governance.Service { return i.services.public.accountAccess }

// Consents returns the consent service.
func (i *Instance) Consents() consent.Service { return i.services.public.consents }

// Variables returns the variable service.
func (i *Instance) Variables() variable.Service { return i.services.public.variables }

// Export returns the export service.
func (i *Instance) Export() export.Service { return i.services.public.export }

// Import returns the import service.
func (i *Instance) Import() importer.Service { return i.services.public.importer }

// Tokens returns the token service, which validates, introspects and revokes tokens.
func (i *Instance) Tokens() token.Service { return i.services.public.tokens }
