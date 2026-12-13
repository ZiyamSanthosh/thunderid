// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package thunderid

import (
	"net/http"

	"github.com/thunder-id/thunderid/internal/system/cache"
	"github.com/thunder-id/thunderid/internal/system/config"
	"github.com/thunder-id/thunderid/internal/system/eventbus"
	"github.com/thunder-id/thunderid/internal/system/frontendapp"
	"github.com/thunder-id/thunderid/internal/system/middleware"
	"github.com/thunder-id/thunderid/internal/system/security"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/agent"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/application"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/authzdetail"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/authzenpdp"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/credential"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/entity"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/entitytype"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/export"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/flow"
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
	"github.com/thunder-id/thunderid/pkg/thunderid/services/theme"
	"github.com/thunder-id/thunderid/pkg/thunderid/services/user"
)

// ControlPlane is ThunderID's Control Plane running inside the host process. The Control Plane is where
// configuration is authored and validated, and from where it reaches the gateways it administers: it serves
// the management APIs and the Console, and no runtime traffic, so no token issuance, sign-in or flow execution.
// Its accessors are the management services; the runtime ones are on Instance only.
type ControlPlane struct {
	*base
	services *controlPlaneServices
}

// NewControlPlane builds and starts ThunderID's Control Plane, as the ThunderID Control Plane server does: it
// loads the configuration, connects to the databases, builds every management service, and starts the
// background workers. The options are New's, except that WithFlowExecutor, WithFlowInterceptor and
// WithAuthnProvider are refused, since the Control Plane runs no flows. It returns ErrAlreadyStarted if
// ThunderID has already been started in this process, as either plane. If it fails, ThunderID cannot be
// started again in the same process.
func NewControlPlane(opts ...Option) (*ControlPlane, error) {
	o := newOptions(opts)
	if !o.extensions.isEmpty() {
		return nil, errControlPlaneExtensions
	}
	var svcs *controlPlaneServices
	c, err := start(o, plane{
		mode:            config.ServerModeControlPlane,
		initPermissions: security.InitControlPlanePermissions,
		// The Gate login application belongs to a data plane.
		frontendApps: []string{frontendapp.Console},
		middleware:   middleware.WithControlPlaneMiddleware,
		register: func(mux *http.ServeMux, cacheManager cache.CacheManagerInterface,
			bus eventbus.EventBusInterface) (*planeServices, error) {
			var err error
			svcs, err = registerControlPlaneServices(mux, cacheManager, bus)
			if err != nil {
				return nil, err
			}
			return svcs.planeServices(), nil
		},
	})
	if err != nil {
		return nil, err
	}
	return &ControlPlane{base: c, services: svcs}, nil
}

// planeServices returns what starting the Control Plane keeps. A successful change to the configuration is
// captured as the current version once it is answered, so the change capture wraps the routes inside the
// middleware, for the user it authenticated, and is flushed first at shutdown. The gateway sweeps are the
// background workers.
func (s *controlPlaneServices) planeServices() *planeServices {
	return &planeServices{
		jwtService:       s.jwtService,
		runtimeCryptoSvc: s.runtimeCryptoSvc,
		mcpServer:        s.mcpServer,
		importService:    s.importService,
		observabilitySvc: s.observabilitySvc,
		routes:           s.changeCapture.Middleware,
		flush:            s.changeCapture.Flush,
		stop: func() {
			if s.gatewayStopper != nil {
				s.gatewayStopper.Stop()
			}
		},
	}
}

// Applications returns the application service.
func (c *ControlPlane) Applications() application.Service { return c.services.public.applications }

// Users returns the user service.
func (c *ControlPlane) Users() user.Service { return c.services.public.users }

// Agents returns the agent service.
func (c *ControlPlane) Agents() agent.Service { return c.services.public.agents }

// Groups returns the group service.
func (c *ControlPlane) Groups() group.Service { return c.services.public.groups }

// Roles returns the role service.
func (c *ControlPlane) Roles() role.Service { return c.services.public.roles }

// RoleAssignments returns the role assignment service.
func (c *ControlPlane) RoleAssignments() roleassignment.Service {
	return c.services.public.roleAssignments
}

// OrganizationUnits returns the organization unit service.
func (c *ControlPlane) OrganizationUnits() ou.Service { return c.services.public.organizationUnits }

// Entities returns the entity service, the common base of users, agents and applications.
func (c *ControlPlane) Entities() entity.Service { return c.services.public.entities }

// EntityTypes returns the user and agent type service.
func (c *ControlPlane) EntityTypes() entitytype.Service { return c.services.public.entityTypes }

// Resources returns the resource server service.
func (c *ControlPlane) Resources() resource.Service { return c.services.public.resources }

// IdentityProviders returns the identity provider service.
func (c *ControlPlane) IdentityProviders() idp.Service { return c.services.public.identityProviders }

// HTTPConnections returns the HTTP connection service.
func (c *ControlPlane) HTTPConnections() httpconnection.Service {
	return c.services.public.httpConnections
}

// AuthZENPDPs returns the AuthZEN policy decision point connection service.
func (c *ControlPlane) AuthZENPDPs() authzenpdp.Service { return c.services.public.authZENPDPs }

// NotificationSenders returns the notification sender service.
func (c *ControlPlane) NotificationSenders() notificationsender.Service {
	return c.services.public.notificationSenders
}

// NotificationTemplates returns the notification template service.
func (c *ControlPlane) NotificationTemplates() notificationtemplate.Service {
	return c.services.public.notificationTemplates
}

// Flows returns the flow definition service.
func (c *ControlPlane) Flows() flow.Service { return c.services.public.flows }

// Themes returns the theme service.
func (c *ControlPlane) Themes() theme.Service { return c.services.public.themes }

// Layouts returns the layout service.
func (c *ControlPlane) Layouts() layout.Service { return c.services.public.layouts }

// Translations returns the translation service.
func (c *ControlPlane) Translations() i18n.Service { return c.services.public.translations }

// ServerConfig returns the server configuration service.
func (c *ControlPlane) ServerConfig() serverconfig.Service { return c.services.public.serverConfig }

// AuthorizationDetailTypes returns the authorization detail type service.
func (c *ControlPlane) AuthorizationDetailTypes() authzdetail.Service {
	return c.services.public.authorizationDetailTypes
}

// PresentationDefinitions returns the verifiable presentation definition service.
func (c *ControlPlane) PresentationDefinitions() presentation.Service {
	return c.services.public.presentationDefinitions
}

// CredentialConfigurations returns the verifiable credential configuration service.
func (c *ControlPlane) CredentialConfigurations() credential.Service {
	return c.services.public.credentialConfigurations
}

// AccountAccess returns the account access service, which locks and unlocks accounts.
func (c *ControlPlane) AccountAccess() governance.Service { return c.services.public.accountAccess }

// Export returns the export service.
func (c *ControlPlane) Export() export.Service { return c.services.public.export }

// Import returns the import service.
func (c *ControlPlane) Import() importer.Service { return c.services.public.importer }
