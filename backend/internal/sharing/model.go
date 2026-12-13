// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package sharing

import (
	"context"
	"sync"

	"github.com/thunder-id/thunderid/internal/system/utils"
	tidservices "github.com/thunder-id/thunderid/pkg/thunderid/services"
	tidsharing "github.com/thunder-id/thunderid/pkg/thunderid/services/sharing"
	tidcommon "github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

// FieldKind tells the framework how to interpret a field's members, which it cannot otherwise know.
// It mirrors the resource type's own declaration.
type FieldKind string

const (
	// FieldScalar is one opaque value, compared by equality.
	FieldScalar FieldKind = "scalar"
	// FieldReferenceSet is a set of ids naming other resources, compared by set membership.
	FieldReferenceSet FieldKind = "referenceSet"
	// FieldHierarchy is a set of delimiter-joined paths, where a path denotes itself and everything
	// beneath it.
	FieldHierarchy FieldKind = "hierarchy"
)

// grantScope is the breadth of one grant, as the chain walk reads it.
type grantScope string

const (
	// scopeAllOUs reaches every organization unit at every depth, current and future.
	scopeAllOUs grantScope = "allOus"
	// scopeAllRoots reaches every tree's root organization unit.
	scopeAllRoots grantScope = "allRoots"
	// scopeRoot reaches one named root organization unit.
	scopeRoot grantScope = "root"
	// scopeAllChildren reaches every organization unit beneath the initiator, any depth.
	scopeAllChildren grantScope = "allChildren"
	// scopeChild reaches one direct child of the initiator alone.
	scopeChild grantScope = "child"
	// scopeChildSubtree reaches one direct child and everything beneath it.
	scopeChildSubtree grantScope = "childSubtree"
)

// grant is one organization unit selection a policy makes, flattened out of its sections for the
// chain walk.
type grant struct {
	// ref names the section, and the unit within it, the grant came from.
	ref tidsharing.GrantRef
	// scope is the breadth this grant reaches.
	scope grantScope
	// ouID is the organization unit the grant anchors on. Empty only for allOus and allRoots:
	// every other scope anchors on a unit, allChildren included, where it holds the issuing unit.
	ouID string
	// excludedOUIDs withholds organization units, and their subtrees. Only a blanket grant
	// carries any.
	excludedOUIDs []string
}

// Coverage records which policy and grant made one chain position visible.
type Coverage struct {
	// Policy is the covering policy.
	Policy tidsharing.Policy
	// Grant is the grant that covered the position.
	Grant tidsharing.GrantRef
	// ByAllOUs marks coverage that only a deployment-wide policy provided.
	ByAllOUs bool
}

// sectionKind is what one section of a policy holds, which is all an edit is checked against.
type sectionKind string

const (
	// kindNone is a section the policy does not state.
	kindNone sectionKind = "none"
	// kindSelected is a section naming organization units one by one.
	kindSelected sectionKind = "selected"
	// kindBlanket is a section reaching everything in its family.
	kindBlanket sectionKind = "blanket"
)

// Lineage is the parent link of one policy, which is all the ordering and cascade walks need.
type Lineage struct {
	// ID identifies the policy.
	ID string
	// ParentID is the policy that made this one's initiator visible. Empty for owner-issued
	// policies and for anything derived from a declared one.
	ParentID string
}

// policyGrants flattens the policy's sections into the selections the chain walk reads. A blanket
// section yields one grant and a selected one yields a grant per named unit.
func policyGrants(p tidsharing.Policy) []grant {
	var out []grant
	if p.AllUnits != nil {
		out = append(out, grant{
			ref:           tidsharing.GrantRef{Section: tidsharing.SectionAllUnits},
			scope:         scopeAllOUs,
			excludedOUIDs: p.AllUnits.ExcludedOUIDs,
		})
	}
	if c := p.ChildUnits; c != nil {
		switch c.Mode {
		case tidsharing.ChildUnitsAll:
			out = append(out, grant{
				ref:   tidsharing.GrantRef{Section: tidsharing.SectionChildUnits},
				scope: scopeAllChildren,
				// The blanket grant anchors on the unit issuing it.
				ouID:          p.InitiatingOUID,
				excludedOUIDs: c.ExcludedOUIDs,
			})
		case tidsharing.ChildUnitsSelected:
			for _, u := range c.Units {
				scope := scopeChild
				if u.Reach == tidsharing.ReachSubtree {
					scope = scopeChildSubtree
				}
				out = append(out, grant{
					ref:   tidsharing.GrantRef{Section: tidsharing.SectionChildUnits, OUID: u.OUID},
					scope: scope,
					ouID:  u.OUID,
				})
			}
		}
	}
	if t := p.OtherTreeRoots; t != nil {
		switch t.Mode {
		case tidsharing.OtherTreeRootsAll:
			out = append(out, grant{
				ref:           tidsharing.GrantRef{Section: tidsharing.SectionOtherTreeRoots},
				scope:         scopeAllRoots,
				excludedOUIDs: t.ExcludedOUIDs,
			})
		case tidsharing.OtherTreeRootsSelected:
			for _, ouID := range t.Units {
				out = append(out, grant{
					ref:   tidsharing.GrantRef{Section: tidsharing.SectionOtherTreeRoots, OUID: ouID},
					scope: scopeRoot,
					ouID:  ouID,
				})
			}
		}
	}
	return out
}

// policyKindOf reports what one section of the policy holds.
func policyKindOf(p tidsharing.Policy, section tidsharing.Section) sectionKind {
	switch section {
	case tidsharing.SectionAllUnits:
		if p.AllUnits != nil {
			return kindBlanket
		}
	case tidsharing.SectionChildUnits:
		if p.ChildUnits != nil {
			if p.ChildUnits.Mode == tidsharing.ChildUnitsAll {
				return kindBlanket
			}
			return kindSelected
		}
	case tidsharing.SectionOtherTreeRoots:
		if p.OtherTreeRoots != nil {
			if p.OtherTreeRoots.Mode == tidsharing.OtherTreeRootsAll {
				return kindBlanket
			}
			return kindSelected
		}
	}
	return kindNone
}

// requestedGrant is the terms a request attaches to one grant.
type requestedGrant struct {
	// ref names the grant the terms belong to.
	ref tidsharing.GrantRef
	// rules are the terms as the request states them, before narrowing.
	rules map[string]tidsharing.OverlayRule
}

// requestedGrantsOf lists the terms a request carries, grant by grant. Only the fields its mode uses
// are read from a section, so validation has to have refused the others first.
func requestedGrantsOf(r tidsharing.PolicyRequest) []requestedGrant {
	var out []requestedGrant
	if r.AllUnits != nil {
		out = append(
			out,
			requestedGrant{tidsharing.GrantRef{Section: tidsharing.SectionAllUnits}, r.AllUnits.OverlayRules},
		)
	}
	if c := r.ChildUnits; c != nil {
		if c.Mode == tidsharing.ChildUnitsAll {
			out = append(
				out,
				requestedGrant{tidsharing.GrantRef{Section: tidsharing.SectionChildUnits}, c.OverlayRules},
			)
		}
		for _, u := range c.Units {
			out = append(
				out,
				requestedGrant{
					tidsharing.GrantRef{Section: tidsharing.SectionChildUnits, OUID: u.OUID},
					u.OverlayRules,
				},
			)
		}
	}
	if t := r.OtherTreeRoots; t != nil {
		if t.Mode == tidsharing.OtherTreeRootsAll {
			out = append(
				out,
				requestedGrant{tidsharing.GrantRef{Section: tidsharing.SectionOtherTreeRoots}, t.OverlayRules},
			)
		}
		for _, root := range t.Units {
			ref := tidsharing.GrantRef{Section: tidsharing.SectionOtherTreeRoots, OUID: root.OUID}
			out = append(out, requestedGrant{ref, root.OverlayRules})
		}
	}
	return out
}

// ReplayablePolicy is a policy in the form that recreates it, for export and declarative round-trip.
type ReplayablePolicy struct {
	// InitiatingOUID is the organization unit whose policy this is.
	InitiatingOUID string `json:"initiatingOuId" yaml:"initiatingOuId"`
	// Request recreates the policy when replayed through the create path.
	Request tidsharing.PolicyRequest `json:"request" yaml:"request"`
}

// DeclaredResourcePolicies is the sharing half of one resource's declarative document: the resource
// the policies belong to, and the policies themselves.
//
// It is a bundle rather than a single policy because a document declares a list, and the loader
// stores one object per document.
type DeclaredResourcePolicies struct {
	// ResourceID identifies the resource the policies are declared on.
	ResourceID string
	// ResourceName is carried so a startup failure can name the offending document.
	ResourceName string
	// OwningOUID is the organization unit that owns the resource.
	OwningOUID string
	// Policies are the decisions the document declares, in the order it declares them.
	Policies []tidsharing.PolicyRequest
}

// DeclarativeLoaderConfig tells the framework where a resource type's documents live and how to
// read the sharing half out of them. The directory is the resource type's own: a policy has no
// document of its own, it is carried inside the resource it shares.
type DeclarativeLoaderConfig struct {
	// ResourceType is the sharing resource type the policies are declared for.
	ResourceType tidsharing.ResourceType
	// DirectoryName is the declarative resources subdirectory the documents live in.
	DirectoryName string
	// Parser reads one document and returns its sharing half, or nil when it declares none.
	Parser func(data []byte) (*DeclaredResourcePolicies, error)
}

// FieldDeclaration describes one field a resource type exposes to sharing policies.
type FieldDeclaration struct {
	// Key identifies the field.
	Key string
	// FallbackKey names a coarser field consulted when no rule names Key itself.
	FallbackKey string
	// Kind tells the framework how to compare the field's members.
	Kind FieldKind
	// DynamicKeys makes Key a prefix, so Key + "." + <id> is also a valid rule key.
	DynamicKeys bool
	// EditableOnly makes a rule for the field state editable and nothing else.
	EditableOnly bool
	// Default is the rule that applies when no policy names the field.
	Default *tidsharing.OverlayRule
}

// Rule sources reported on a resolved overlay.
const (
	// SourcePolicy marks a field some policy named explicitly.
	SourcePolicy = "policy"
	// SourceDefault marks a field no policy named, resolved from the type's declaration.
	SourceDefault = "default"
)

// FieldRule is the rule one organization unit holds for one field key of a shared resource.
//
// It answers for a single key, which is what a dynamic member needs: ResolvedOverlay reports the fields a type
// declares, and a member such as "variables.brand" is not one of them.
type FieldRule struct {
	// OUID is the organization unit the rule was resolved for.
	OUID string
	// Owned reports whether the organization unit owns the resource rather than being shared it.
	Owned bool
	// Visible reports whether the organization unit can see the resource at all. When false there is no rule.
	Visible bool
	// Source records whether a policy or the type's declared default governs the field. It is empty when nothing
	// does, in which case Rule is the zero rule.
	Source string
	// Rule is the effective rule.
	Rule tidsharing.OverlayRule
}

// ResolvedValue is what one organization unit effectively holds for one field of a shared resource.
type ResolvedValue struct {
	// Value is the effective member set, after the governing rule's bound and carve-outs.
	Value []string
	// Source records whether the organization unit chose this itself or took it from the rule.
	Source string
	// Editable reports whether the organization unit may still change it, which is what tells a
	// caller apart a value it happens to agree with from one it has no say over.
	Editable bool
}

// ResolvedValues is the effective value per field for one organization unit.
//
// Separate from ResolvedOverlay because the two answer different questions: the rules say what an
// organization unit may do with a resource, these say what it currently holds. A caller rendering
// a shared resource needs the second; a caller deciding whether to offer an edit needs the first.
type ResolvedValues struct {
	// OUID is the organization unit the values were resolved for.
	OUID string
	// Owned reports whether the organization unit owns the resource rather than being shared it.
	Owned bool
	// Visible reports whether the organization unit can see the resource at all. When false the
	// values are empty, for the same reason the rules are.
	Visible bool
	// Values is the effective value per field key. A field governed by no rule has no entry, and a
	// dynamic member appears under its own key rather than under the prefix that declared it.
	Values map[string]ResolvedValue
}

// Value sources reported on a resolved value.
const (
	// SourceOverlay marks a value the organization unit chose for itself.
	SourceOverlay = "overlay"
	// SourceRule marks a value the organization unit took from the governing rule, either because
	// it has chosen nothing or because the field is not its to choose.
	SourceRule = "rule"
)

// The types below are the wire shape a management API serves, shared by every resource type that
// mounts sharing endpoints of its own.

// PolicyCreateBody is a sharing policy as a management API creates one, which is narrower than what
// the framework can hold. It carries no policy id, which is the framework's to mint on an
// interactive create. Its terms are checked against the fields the resource type declares, so a type
// that declares none refuses every rule.
type PolicyCreateBody struct {
	InitiatingOUID string `json:"initiatingOuId,omitempty"`
	PolicyUpdateBody
}

// PolicyUpdateBody is an edit of a sharing policy: its sections and the version being edited. Whose
// decision the policy is cannot change, since that would be another policy, so an edit does not
// carry it.
type PolicyUpdateBody struct {
	AllUnits       *AllUnitsBody       `json:"allUnits,omitempty"`
	ChildUnits     *ChildUnitsBody     `json:"childUnits,omitempty"`
	OtherTreeRoots *OtherTreeRootsBody `json:"otherTreeRoots,omitempty"`
	Version        int                 `json:"version,omitempty"`
}

// AllUnitsBody is the section reaching every organization unit. A create may not state it; an edit
// restates it to rewrite the exclusions of a policy that already holds it.
type AllUnitsBody struct {
	ExcludedOUIDs []string                          `json:"excludedOuIds,omitempty"`
	OverlayRules  map[string]tidsharing.OverlayRule `json:"overlayRules,omitempty"`
}

// ChildUnitsBody is the section about the organization units beneath the issuer.
type ChildUnitsBody struct {
	Mode          string                            `json:"mode"`
	ExcludedOUIDs []string                          `json:"excludedOuIds,omitempty"`
	OverlayRules  map[string]tidsharing.OverlayRule `json:"overlayRules,omitempty"`
	Units         []ChildUnitBody                   `json:"units,omitempty"`
}

// ChildUnitBody names one direct child of the issuer and how far the resource carries from it.
type ChildUnitBody struct {
	OUID         string                            `json:"ouId"`
	Reach        string                            `json:"reach"`
	OverlayRules map[string]tidsharing.OverlayRule `json:"overlayRules,omitempty"`
}

// OtherTreeRootsBody is the section about the root organization units of other trees.
type OtherTreeRootsBody struct {
	Mode          string                            `json:"mode"`
	ExcludedOUIDs []string                          `json:"excludedOuIds,omitempty"`
	OverlayRules  map[string]tidsharing.OverlayRule `json:"overlayRules,omitempty"`
	Units         []RootUnitBody                    `json:"units,omitempty"`
}

// RootUnitBody names the root organization unit of one other tree.
type RootUnitBody struct {
	OUID         string                            `json:"ouId"`
	OverlayRules map[string]tidsharing.OverlayRule `json:"overlayRules,omitempty"`
}

// ToPolicyRequest turns the body into the request the framework takes, naming whose decision it is.
func (b PolicyCreateBody) ToPolicyRequest() tidsharing.PolicyRequest {
	req := b.PolicyUpdateBody.ToPolicyRequest()
	req.InitiatingOUID = b.InitiatingOUID
	return req
}

// ToPolicyRequest turns the body into the request the framework takes. The framework is what
// validates it, so a mode or a reach the schema does not list is carried across as it was sent and
// refused there.
func (b PolicyUpdateBody) ToPolicyRequest() tidsharing.PolicyRequest {
	req := tidsharing.PolicyRequest{Version: b.Version}
	if b.AllUnits != nil {
		req.AllUnits = &tidsharing.AllUnitsRequest{
			ExcludedOUIDs: b.AllUnits.ExcludedOUIDs,
			OverlayRules:  b.AllUnits.OverlayRules,
		}
	}
	if c := b.ChildUnits; c != nil {
		req.ChildUnits = &tidsharing.ChildUnitsRequest{
			Mode: tidsharing.ChildUnitsMode(c.Mode), ExcludedOUIDs: c.ExcludedOUIDs, OverlayRules: c.OverlayRules,
		}
		for _, u := range c.Units {
			req.ChildUnits.Units = append(
				req.ChildUnits.Units,
				tidsharing.ChildUnitRequest{
					OUID:         u.OUID,
					Reach:        tidsharing.UnitReach(u.Reach),
					OverlayRules: u.OverlayRules,
				},
			)
		}
	}
	if t := b.OtherTreeRoots; t != nil {
		req.OtherTreeRoots = &tidsharing.OtherTreeRootsRequest{
			Mode: tidsharing.OtherTreeRootsMode(t.Mode), ExcludedOUIDs: t.ExcludedOUIDs, OverlayRules: t.OverlayRules,
		}
		for _, u := range t.Units {
			req.OtherTreeRoots.Units = append(req.OtherTreeRoots.Units, tidsharing.RootUnitRequest(u))
		}
	}
	return req
}

// PolicyResponse is one recorded policy as an API returns it. Its sections come back in the shape
// a request states them in, so an edit copies them, with the version, into its request.
type PolicyResponse struct {
	ID string `json:"id"`
	// InitiatingOUID is whose decision this policy is. The owning unit is not carried: it belongs
	// to the resource, which these endpoints are already mounted under.
	InitiatingOUID string `json:"initiatingOuId"`
	Stage          string `json:"stage"`
	ParentPolicyID string `json:"parentPolicyId,omitempty"`
	IsReadOnly     bool   `json:"isReadOnly"`
	Version        int    `json:"version"`
	// AllUnits, ChildUnits and OtherTreeRoots are the sections the policy states. One it does not
	// state is left out.
	AllUnits       *tidsharing.AllUnitsRequest       `json:"allUnits,omitempty"`
	ChildUnits     *tidsharing.ChildUnitsRequest     `json:"childUnits,omitempty"`
	OtherTreeRoots *tidsharing.OtherTreeRootsRequest `json:"otherTreeRoots,omitempty"`
}

// PolicyListResponse is one page of a resource's policies.
type PolicyListResponse struct {
	TotalResults int                `json:"totalResults"`
	StartIndex   int                `json:"startIndex"`
	Count        int                `json:"count"`
	Policies     []PolicyResponse   `json:"policies"`
	Links        []tidservices.Link `json:"links"`
}

// ResolvedOverlayResponse is what one organization unit may do with a resource. A type that
// declares no overlay fields answers with empty rules.
type ResolvedOverlayResponse struct {
	OUID        string                            `json:"ouId"`
	IsOwnedByOU bool                              `json:"isOwnedByOU"`
	Visible     bool                              `json:"visible"`
	PolicyIDs   []string                          `json:"policyIds"`
	Rules       map[string]tidsharing.OverlayRule `json:"rules"`
}

// ToPolicyResponse shapes a stored policy for an API.
func ToPolicyResponse(p tidsharing.Policy) PolicyResponse {
	sections := requestFromPolicy(p)
	return PolicyResponse{
		ID:             p.ID,
		InitiatingOUID: p.InitiatingOUID,
		Stage:          string(p.Stage),
		ParentPolicyID: p.ParentPolicyID,
		IsReadOnly:     p.Declared,
		Version:        p.Version,
		AllUnits:       sections.AllUnits,
		ChildUnits:     sections.ChildUnits,
		OtherTreeRoots: sections.OtherTreeRoots,
	}
}

// ToPolicyListResponse shapes one page of policies for an API. basePath is where the resource type
// mounts its policy listing, which the framework does not know; the page links are built on it.
func ToPolicyListResponse(list tidsharing.PolicyList, basePath string, limit, offset int) PolicyListResponse {
	policies := make([]PolicyResponse, 0, len(list.Policies))
	for _, p := range list.Policies {
		policies = append(policies, ToPolicyResponse(p))
	}
	return PolicyListResponse{
		TotalResults: list.TotalResults,
		StartIndex:   list.StartIndex,
		Count:        list.Count,
		Policies:     policies,
		Links:        utils.BuildPaginationLinks(basePath, limit, offset, list.TotalResults, ""),
	}
}

// ToResolvedOverlayResponse shapes a resolved overlay for an API. The empty collections are built
// rather than left nil, so a caller reads them without guarding against null.
func ToResolvedOverlayResponse(overlay tidsharing.ResolvedOverlay) ResolvedOverlayResponse {
	rules := overlay.Rules
	if rules == nil {
		rules = map[string]tidsharing.OverlayRule{}
	}
	policyIDs := overlay.PolicyIDs
	if policyIDs == nil {
		policyIDs = []string{}
	}
	return ResolvedOverlayResponse{
		OUID:        overlay.OUID,
		IsOwnedByOU: overlay.Owned,
		Visible:     overlay.Visible,
		PolicyIDs:   policyIDs,
		Rules:       rules,
	}
}

type forcedEditsKey struct{}

// WithForcedEdits marks a context so that replaying a document applies an edit the update rules of the API refuse, such
// as a different reach, as a rewrite of the policy. The reshares the new policy still covers are kept and the rest are
// removed, as a delete and a create would leave them. Without it a replay edits under the rules of the API.
func WithForcedEdits(ctx context.Context) context.Context {
	return context.WithValue(ctx, forcedEditsKey{}, true)
}

func forcedEdits(ctx context.Context) bool {
	v, _ := ctx.Value(forcedEditsKey{}).(bool)
	return v
}

type replayReportKey struct{}

// ReplayReport collects what the replays run under a context removed, so a caller that cannot see inside a service
// that replays on its behalf can still say what the change cost.
type ReplayReport struct {
	mu      sync.Mutex
	removed []RemovedPolicy
}

// Removed returns the policies removed by replays that finished under the context.
func (r *ReplayReport) Removed() []RemovedPolicy {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]RemovedPolicy(nil), r.removed...)
}

func (r *ReplayReport) add(removed []RemovedPolicy) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.removed = append(r.removed, removed...)
}

// RecordRemoved adds policies a replay took away to the report on the context, when there is one. A removal reports
// through the replay it returns, so it is not recorded here, and a caller is never told of one twice.
func RecordRemoved(ctx context.Context, removed []RemovedPolicy) {
	if report, ok := ctx.Value(replayReportKey{}).(*ReplayReport); ok && len(removed) > 0 {
		report.add(removed)
	}
}

// WithReplayReport returns a context under which replays record what they removed, and the report they record to.
func WithReplayReport(ctx context.Context) (context.Context, *ReplayReport) {
	report := &ReplayReport{}
	return context.WithValue(ctx, replayReportKey{}, report), report
}

// lossCollectorKey carries, on the context of a sharing change that revokes, the lossCollector its runs record to.
type lossCollectorKey struct{}

// lossCollector records the organization units a change takes one resource away from, and the revocations its hooks
// require. With the planned sets present, a loss or a revocation outside them refuses the change.
type lossCollector struct {
	rt         tidsharing.ResourceType
	resourceID string
	owningOUID string
	planned    map[string]struct{}
	lost       []string
	// required are the revocations the change's hooks asked for, keyed to drop repeats.
	required        map[string]tidsharing.Revocation
	plannedRequired map[string]struct{}
	unplanned       bool
	// dryRun marks the run that is rolled back, whose reads are not cached.
	dryRun bool
	// removedHolders are, by unit, the entities whose access the change's cleanup took away there.
	removedHolders map[string][]string
}

// PolicyReplay reports what a replay did that its caller has to say something about. A policy the
// document carries for an organization unit a declaration already governs is dropped, and the
// replay still succeeds, so the caller is told which ones lost rather than discovering it later.
type PolicyReplay struct {
	Skipped []SkippedPolicy
	// Removed lists the policies the replay took away: those it was told to remove and the
	// reshares that lost their standing with them or with an edit.
	Removed []RemovedPolicy
}

// RemovedPolicy is one policy a replay removed.
type RemovedPolicy struct {
	PolicyID       string
	InitiatingOUID string
	// Reshare is true for a policy a sharee issued, false for one the owner issued.
	Reshare bool
}

// SkippedPolicy is one policy a replay left out, named the way a document names it: by position.
type SkippedPolicy struct {
	Index            int
	InitiatingOUID   string
	DeclaredPolicyID string
}

// OverlayReplaceError is the refusal of one field of a replacement of the values an organization unit holds, carrying
// which field it was so the caller can say so.
type OverlayReplaceError struct {
	FieldKey string
	Err      *tidcommon.ServiceError
}

// PolicyReplayError is a refusal of one of the document's policies, carrying where in the document
// it sat so the caller can say which one, because a document names them only by position.
type PolicyReplayError struct {
	Index          int
	InitiatingOUID string
	Err            *tidcommon.ServiceError
	// Whole is set when the refusal is of the change as a whole, such as its revocation, so it names no policy.
	Whole bool
}
