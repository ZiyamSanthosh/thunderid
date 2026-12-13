// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package sharing

import (
	"context"
	"net/http"

	tidsharing "github.com/thunder-id/thunderid/pkg/thunderid/services/sharing"
	tidcommon "github.com/thunder-id/thunderid/pkg/thunderidengine/common"

	oupkg "github.com/thunder-id/thunderid/internal/ou"
	"github.com/thunder-id/thunderid/internal/system/error/apierror"
	"github.com/thunder-id/thunderid/internal/system/log"
	"github.com/thunder-id/thunderid/internal/system/security"
	"github.com/thunder-id/thunderid/internal/system/sysauthz"
	sysutils "github.com/thunder-id/thunderid/internal/system/utils"
)

// DecodePolicyBody reads a policy request body through the strict decoder, which refuses a field the
// body does not declare: a misspelled excludedOuIds would otherwise read as a section with no
// exclusions and share the resource with the organization unit the caller named to keep it from. On
// a malformed body it answers 400 with invalidFormat, the mounting resource type's own error, and
// reports false.
func DecodePolicyBody[T PolicyCreateBody | PolicyUpdateBody](
	ctx context.Context, w http.ResponseWriter, r *http.Request, invalidFormat tidcommon.ServiceError,
) (*T, bool) {
	body, err := sysutils.DecodeJSONBodyStrict[T](r)
	if err != nil {
		sysutils.WriteErrorResponse(ctx, w, http.StatusBadRequest, apierror.ErrorResponse{
			Code:        invalidFormat.Code,
			Message:     invalidFormat.Error,
			Description: invalidFormat.ErrorDescription,
		})
		return nil, false
	}
	return body, true
}

// copyStrings returns a copy of a member list, so a stored rule cannot be mutated through a
// pointer the caller still holds.
func copyStrings(in *[]string) *[]string {
	if in == nil {
		return nil
	}
	out := append([]string{}, *in...)
	return &out
}

// copyRule returns a rule whose member lists share nothing with the rules it was folded from.
//
// The algebra composes by taking whichever side won, so its result aliases its inputs: a resolved
// rule would otherwise point at the parent policy's own slices, and at a cached resolution's. The
// copy is taken where a folded rule escapes into a stored row or a cache, not on the way in.
func copyRule(r tidsharing.OverlayRule) tidsharing.OverlayRule {
	r.Value = copyStrings(r.Value)
	r.AllowedValues = copyStrings(r.AllowedValues)
	r.ExcludedValues = copyStrings(r.ExcludedValues)
	return r
}

// ListReadablePolicies returns one page of the sharing policies of a resource that the caller may read. A
// caller who may read the resource in its owning organization unit reads every policy. Any other caller
// reads the policies its own organization units made, and is refused with tidcommon.ErrorUnauthorized
// when it made none. A resource holds at most one policy per organization unit, so those are paged in
// memory. mayRead checks the caller may read the resource in an organization unit, and translate maps an
// error of the sharing framework to the resource type's own codes.
func ListReadablePolicies(ctx context.Context, sharingService SharingServiceInterface, rt tidsharing.ResourceType,
	resourceID, owningOUID string, limit, offset int, mayRead func(ouID string) *tidcommon.ServiceError,
	translate func(*tidcommon.ServiceError) *tidcommon.ServiceError,
) (tidsharing.PolicyList, *tidcommon.ServiceError) {
	svcErr := mayRead(owningOUID)
	if svcErr == nil {
		list, svcErr := sharingService.GetPolicyList(ctx, rt, resourceID, limit, offset)
		if svcErr != nil {
			return tidsharing.PolicyList{}, translate(svcErr)
		}
		return list, nil
	}
	if svcErr.Code != tidcommon.ErrorUnauthorized.Code {
		return tidsharing.PolicyList{}, svcErr
	}

	if svcErr := validatePaginationParams(limit, offset); svcErr != nil {
		return tidsharing.PolicyList{}, translate(svcErr)
	}
	policies, svcErr := sharingService.ListPolicies(ctx, rt, resourceID)
	if svcErr != nil {
		return tidsharing.PolicyList{}, translate(svcErr)
	}
	own := make([]tidsharing.Policy, 0, len(policies))
	for _, p := range policies {
		svcErr := mayRead(p.InitiatingOUID)
		if svcErr == nil {
			own = append(own, p)
			continue
		}
		if svcErr.Code != tidcommon.ErrorUnauthorized.Code {
			return tidsharing.PolicyList{}, svcErr
		}
	}
	if len(own) == 0 {
		return tidsharing.PolicyList{}, &tidcommon.ErrorUnauthorized
	}
	return pagePolicies(own, limit, offset), nil
}

// pagePolicies returns one page of a set of policies narrowed in memory.
func pagePolicies(policies []tidsharing.Policy, limit, offset int) tidsharing.PolicyList {
	page := []tidsharing.Policy{}
	if offset < len(policies) {
		page = policies[offset : offset+min(limit, len(policies)-offset)]
	}
	return tidsharing.PolicyList{
		TotalResults: len(policies),
		StartIndex:   offset + 1,
		Count:        len(page),
		Policies:     page,
	}
}

// SharedIntoCallerOU answers a caller refused access to a resource in its owning organization unit with the
// organization unit the caller is confined to, when the resource is shared into that unit. It returns empty when the
// refusal is not one a share can lift, the resource is not shared there, or that unit no longer exists.
func SharedIntoCallerOU(
	ctx context.Context,
	authzService sysauthz.SystemAuthorizationServiceInterface,
	sharingService SharingServiceInterface,
	logger *log.Logger,
	rt tidsharing.ResourceType,
	resourceID, ownerOUID string,
	refusal *tidcommon.ServiceError,
) (string, *tidcommon.ServiceError) {
	ouID := sysauthz.SharedAccessOU(ctx, authzService, ownerOUID, refusal)
	if ouID == "" {
		return "", nil
	}
	// Asked as the runtime, as the caller may not read the organization units above its own.
	visible, svcErr := sharingService.IsVisible(security.WithRuntimeContext(ctx), rt, resourceID, ouID)
	if svcErr != nil {
		// The organization unit the token names no longer exists, so nothing is shared into it.
		if svcErr.Code == oupkg.ErrorOrganizationUnitNotFound.Code {
			return "", nil
		}
		logger.Error(ctx, "Failed to check whether the resource is shared into the organization unit",
			log.String("resourceType", string(rt)), log.MaskedString("resourceID", resourceID),
			log.String("ouID", ouID), log.Any("error", svcErr))
		return "", &tidcommon.InternalServerError
	}
	if !visible {
		return "", nil
	}
	return ouID, nil
}
