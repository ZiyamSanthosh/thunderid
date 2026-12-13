// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

// Package sharing holds the types of ThunderID's sharing policies: which organization units a resource
// is shared with, and on what terms. Applications, flows, roles, resources, users and agents use them
// through their own public services. ThunderID uses these types internally too.
package sharing

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	yaml "gopkg.in/yaml.v3"
)

// ResourceType identifies a resource type registered with the sharing framework.
type ResourceType string

// PolicyStage records who issued a policy, independent of which sections it states.
type PolicyStage string

const (
	// StageShare is a policy issued by the resource's own owning organization unit.
	StageShare PolicyStage = "share"
	// StageReshare is a policy issued by an organization unit the resource was shared to.
	StageReshare PolicyStage = "reshare"
)

// Section names one of the decisions a policy states. It is exported because a stored rule
// and a coverage answer both say which decision they belong to.
type Section string

const (
	// SectionAllUnits is the decision to reach every organization unit in the deployment.
	SectionAllUnits Section = "allUnits"
	// SectionChildUnits is the decision about the units beneath the initiator, in its own tree.
	SectionChildUnits Section = "childUnits"
	// SectionOtherTreeRoots is the decision about the root units of other trees, which only the
	// owner makes.
	SectionOtherTreeRoots Section = "otherTreeRoots"
)

// ChildUnitsMode says whether a policy reaches everything beneath its initiator or names the
// direct children it reaches.
type ChildUnitsMode string

const (
	// ChildUnitsAll reaches every organization unit beneath the initiator, any depth.
	ChildUnitsAll ChildUnitsMode = "all"
	// ChildUnitsSelected reaches the direct children the policy names, each as far as it says.
	ChildUnitsSelected ChildUnitsMode = "selected"
)

// OtherTreeRootsMode says whether a policy reaches every other tree's root or names the roots it
// reaches.
type OtherTreeRootsMode string

const (
	// OtherTreeRootsAll reaches the root organization unit of every other tree.
	OtherTreeRootsAll OtherTreeRootsMode = "all"
	// OtherTreeRootsSelected reaches the root organization units the policy names.
	OtherTreeRootsSelected OtherTreeRootsMode = "selected"
)

// UnitReach says how far a named child unit carries the resource.
type UnitReach string

const (
	// ReachUnit stops at the named unit, which may then hand the resource on itself.
	ReachUnit UnitReach = "unit"
	// ReachSubtree carries on to everything beneath the named unit.
	ReachSubtree UnitReach = "subtree"
)

// AllUnits is the decision to reach every organization unit at every depth, current and future.
type AllUnits struct {
	// ExcludedOUIDs withholds organization units, and their subtrees.
	ExcludedOUIDs []string
}

// ChildUnit is one direct child a policy names.
type ChildUnit struct {
	// OUID is the named organization unit.
	OUID string
	// Reach is how far the resource carries from it.
	Reach UnitReach
}

// ChildUnits is the decision about the organization units beneath the initiator.
type ChildUnits struct {
	// Mode selects between everything beneath the initiator and the children named in Units.
	Mode ChildUnitsMode
	// ExcludedOUIDs withholds direct children, and their subtrees. Only mode all carries any.
	ExcludedOUIDs []string
	// Units are the direct children reached. Only mode selected carries any.
	Units []ChildUnit
}

// OtherTreeRoots is the decision about the root organization units of other trees.
type OtherTreeRoots struct {
	// Mode selects between every other tree's root and the roots named in Units.
	Mode OtherTreeRootsMode
	// ExcludedOUIDs withholds roots, and with them their trees. Only mode all carries any.
	ExcludedOUIDs []string
	// Units are the root organization units reached. Only mode selected carries any.
	Units []string
}

// GrantRef identifies one grant inside a policy: a section's blanket reach when OUID is empty, and
// the organization unit that section names otherwise. It is what a rule and a coverage answer point
// at, and it is stable across edits because it is made of what the grant selects.
type GrantRef struct {
	// Section is the decision the grant belongs to.
	Section Section
	// OUID is the named organization unit, empty for a section's blanket grant.
	OUID string
}

// OverlayRule is what one policy says a target organization unit may do with one field.
//
// The three list fields are pointers because absent and empty mean opposite things: omitted leaves
// the field unconstrained, while an explicitly empty list permits nothing. Collapsing them turns
// the most restrictive rule into the least restrictive one.
// omitempty on the pointer fields is what carries absent-versus-empty onto the wire: a nil pointer
// is omitted, while a pointer to an empty list still serializes as [].
type OverlayRule struct {
	// Editable reports whether the target organization unit may write the field.
	Editable bool `json:"editable" yaml:"editable"`
	// Value is what the target starts with, or is pinned to when the field is not editable.
	Value *[]string `json:"value,omitempty" yaml:"value,omitempty"`
	// AllowedValues bounds what the target may choose from. Nil means the field's whole universe.
	AllowedValues *[]string `json:"allowedValues,omitempty" yaml:"allowedValues,omitempty"`
	// ExcludedValues is subtracted from both Value and AllowedValues, last.
	ExcludedValues *[]string `json:"excludedValues,omitempty" yaml:"excludedValues,omitempty"`
	// editableMissing records that a decoded rule left editable out, which a field taking editable
	// alone refuses rather than reading as false.
	editableMissing bool
}

// overlayRuleDocument is an OverlayRule as written, where an absent editable stays absent.
type overlayRuleDocument struct {
	Editable       *bool     `json:"editable" yaml:"editable"`
	Value          *[]string `json:"value,omitempty" yaml:"value,omitempty"`
	AllowedValues  *[]string `json:"allowedValues,omitempty" yaml:"allowedValues,omitempty"`
	ExcludedValues *[]string `json:"excludedValues,omitempty" yaml:"excludedValues,omitempty"`
}

// rule returns the OverlayRule the document states.
func (d overlayRuleDocument) rule() OverlayRule {
	return OverlayRule{
		Editable:        d.Editable != nil && *d.Editable,
		Value:           d.Value,
		AllowedValues:   d.AllowedValues,
		ExcludedValues:  d.ExcludedValues,
		editableMissing: d.Editable == nil,
	}
}

// UnmarshalJSON decodes an OverlayRule, refusing a key it does not declare.
func (r *OverlayRule) UnmarshalJSON(data []byte) error {
	var doc overlayRuleDocument
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&doc); err != nil {
		return err
	}
	*r = doc.rule()
	return nil
}

// UnmarshalYAML decodes an OverlayRule, refusing a key it does not declare.
func (r *OverlayRule) UnmarshalYAML(node *yaml.Node) error {
	var doc overlayRuleDocument
	if err := decodeYAMLStrict(node, &doc); err != nil {
		return err
	}
	*r = doc.rule()
	return nil
}

// StatesEditableOnly reports whether the rule names editable and nothing else.
func (r OverlayRule) StatesEditableOnly() bool {
	return !r.editableMissing && r.Value == nil && r.AllowedValues == nil && r.ExcludedValues == nil
}

// StoredRule keeps what an initiator asked for alongside what it was clamped to.
//
// Both are needed because an ancestor policy can be edited: re-materializing a descendant against a
// changed ancestor has to start from the original request, or repeated narrowing would ratchet
// permanently downward even when the ancestor later widens again.
type StoredRule struct {
	// FieldKey is the field the rule governs.
	FieldKey string
	// Grant is the grant the rule governs. Terms travel with the grant that carries them, so
	// every rule names one.
	Grant GrantRef
	// Resolved is the rule after narrowing against the initiator's own effective rule.
	Resolved OverlayRule
	// Requested is what the initiator asked for, before narrowing.
	Requested OverlayRule
}

// Policy is one organization unit's standing decision about one resource: which organization units
// it reaches, and on what terms. There is exactly one per resource per initiating organization unit.
type Policy struct {
	// ID identifies the policy.
	ID string
	// ResourceType and ResourceID name the shared resource.
	ResourceType ResourceType
	ResourceID   string
	// OwningOUID is the organization unit that owns the resource.
	OwningOUID string
	// InitiatingOUID is the organization unit whose decision this policy is.
	InitiatingOUID string
	// Stage records whether the owner or a sharee issued it.
	Stage PolicyStage
	// ParentPolicyID is the policy that made the initiator visible; empty for owner-issued policies
	// and for anything derived from a declarative one.
	ParentPolicyID string
	// Declared marks a policy loaded from a declarative resource file, which cannot be edited.
	Declared bool
	// Version backs optimistic concurrency on edit.
	Version int
	// AllUnits, ChildUnits and OtherTreeRoots are the three decisions the policy states. A nil one
	// was not made. AllUnits stands alone; the other two may be stated together.
	AllUnits       *AllUnits
	ChildUnits     *ChildUnits
	OtherTreeRoots *OtherTreeRoots
	// Rules holds the overlay rules, each scoped to one grant.
	Rules []StoredRule
}

// PolicyList is one page of a resource's policies, for a management API to serve.
//
// It carries no pagination links: the framework is shared by every resource type, so the path a
// policy is listed under belongs to the type's own API rather than to the framework. The handler
// that knows the path builds the links from these counts.
type PolicyList struct {
	// TotalResults is how many policies the resource has, not how many this page holds.
	TotalResults int
	// StartIndex is the one-based position of the first policy in this page.
	StartIndex int
	// Count is how many policies this page holds.
	Count int
	// Policies is the page itself.
	Policies []Policy
}

// GrantRules returns the overlay rules one grant carries.
func (p Policy) GrantRules(ref GrantRef) map[string]OverlayRule {
	out := make(map[string]OverlayRule)
	for _, r := range p.Rules {
		if r.Grant == ref {
			out[r.FieldKey] = r.Resolved
		}
	}
	return out
}

// AllUnitsRequest asks for every organization unit in the deployment. Only a resource file may
// state it, and it stands alone: a policy stating it states neither of the other two sections.
type AllUnitsRequest struct {
	// ExcludedOUIDs withholds organization units, and their subtrees.
	ExcludedOUIDs []string `json:"excludedOuIds,omitempty" yaml:"excludedOuIds,omitempty"`
	// OverlayRules are the terms every unit reached holds the resource on.
	OverlayRules map[string]OverlayRule `json:"overlayRules,omitempty" yaml:"overlayRules,omitempty"`
}

// UnmarshalYAML decodes a AllUnitsRequest, refusing a key it does not declare.
func (r *AllUnitsRequest) UnmarshalYAML(node *yaml.Node) error {
	type plain AllUnitsRequest
	return decodeYAMLStrict(node, (*plain)(r))
}

// ChildUnitRequest names one direct child of the initiator, with the terms it holds the resource on.
type ChildUnitRequest struct {
	// OUID names the direct child.
	OUID string `json:"ouId" yaml:"ouId"`
	// Reach is how far the resource carries from it.
	Reach UnitReach `json:"reach" yaml:"reach"`
	// OverlayRules are the terms this unit holds the resource on.
	OverlayRules map[string]OverlayRule `json:"overlayRules,omitempty" yaml:"overlayRules,omitempty"`
}

// UnmarshalYAML decodes a ChildUnitRequest, refusing a key it does not declare.
func (r *ChildUnitRequest) UnmarshalYAML(node *yaml.Node) error {
	type plain ChildUnitRequest
	return decodeYAMLStrict(node, (*plain)(r))
}

// ChildUnitsRequest is the decision about the organization units beneath the initiator.
//
// The two modes use different fields. Mode all reaches everything beneath the initiator on one set
// of terms, less what it excludes; mode selected names direct children, each on terms of its own.
type ChildUnitsRequest struct {
	// Mode selects between everything beneath the initiator and the children named in Units.
	Mode ChildUnitsMode `json:"mode" yaml:"mode"`
	// ExcludedOUIDs withholds direct children, and their subtrees. Mode all only.
	ExcludedOUIDs []string `json:"excludedOuIds,omitempty" yaml:"excludedOuIds,omitempty"`
	// OverlayRules are the terms everything reached holds the resource on. Mode all only.
	OverlayRules map[string]OverlayRule `json:"overlayRules,omitempty" yaml:"overlayRules,omitempty"`
	// Units are the direct children reached. Mode selected only.
	Units []ChildUnitRequest `json:"units,omitempty" yaml:"units,omitempty"`
}

// UnmarshalYAML decodes a ChildUnitsRequest, refusing a key it does not declare.
func (r *ChildUnitsRequest) UnmarshalYAML(node *yaml.Node) error {
	type plain ChildUnitsRequest
	return decodeYAMLStrict(node, (*plain)(r))
}

// RootUnitRequest names the root organization unit of one tree, with the terms it holds the
// resource on.
type RootUnitRequest struct {
	// OUID names the root organization unit.
	OUID string `json:"ouId" yaml:"ouId"`
	// OverlayRules are the terms this unit holds the resource on.
	OverlayRules map[string]OverlayRule `json:"overlayRules,omitempty" yaml:"overlayRules,omitempty"`
}

// UnmarshalYAML decodes a RootUnitRequest, refusing a key it does not declare.
func (r *RootUnitRequest) UnmarshalYAML(node *yaml.Node) error {
	type plain RootUnitRequest
	return decodeYAMLStrict(node, (*plain)(r))
}

// OtherTreeRootsRequest is the decision about the root organization units of other trees. A tree is
// reached at its root and no deeper: that unit hands the resource on within its own tree.
//
// The two modes use different fields, the same way child units do. Mode all reaches every other
// tree's root on one set of terms, less what it excludes, and only a resource file may state it;
// mode selected names roots, each on terms of its own.
type OtherTreeRootsRequest struct {
	// Mode selects between every other tree's root and the roots named in Units.
	Mode OtherTreeRootsMode `json:"mode" yaml:"mode"`
	// ExcludedOUIDs withholds roots, and with them their trees. Mode all only.
	ExcludedOUIDs []string `json:"excludedOuIds,omitempty" yaml:"excludedOuIds,omitempty"`
	// OverlayRules are the terms every root reached holds the resource on. Mode all only.
	OverlayRules map[string]OverlayRule `json:"overlayRules,omitempty" yaml:"overlayRules,omitempty"`
	// Units are the root organization units reached. Mode selected only.
	Units []RootUnitRequest `json:"units,omitempty" yaml:"units,omitempty"`
}

// UnmarshalYAML decodes a OtherTreeRootsRequest, refusing a key it does not declare.
func (r *OtherTreeRootsRequest) UnmarshalYAML(node *yaml.Node) error {
	type plain OtherTreeRootsRequest
	return decodeYAMLStrict(node, (*plain)(r))
}

// PolicyRequest is one create or edit of a policy. It states up to three sections, and a resource
// shared with nobody has no policy at all rather than one stating none of them.
type PolicyRequest struct {
	// ID is the policy's own identifier. A resource file declaring a policy has to supply one, the
	// way a declared role supplies its own, so a reshare beneath it points at the same policy on
	// every startup. Ignored on an API create, which mints its own.
	ID string `json:"id,omitempty" yaml:"id,omitempty"`
	// InitiatingOUID is the organization unit making the decision; empty means the resource's owner.
	InitiatingOUID string `json:"initiatingOuId,omitempty" yaml:"initiatingOuId,omitempty"`
	// AllUnits reaches every organization unit in the deployment.
	AllUnits *AllUnitsRequest `json:"allUnits,omitempty" yaml:"allUnits,omitempty"`
	// ChildUnits reaches organization units beneath the initiator.
	ChildUnits *ChildUnitsRequest `json:"childUnits,omitempty" yaml:"childUnits,omitempty"`
	// OtherTreeRoots reaches the root organization units of other trees.
	OtherTreeRoots *OtherTreeRootsRequest `json:"otherTreeRoots,omitempty" yaml:"otherTreeRoots,omitempty"`
	// Version is the policy version the caller believes it is editing. Ignored on create.
	Version int `json:"version,omitempty" yaml:"version,omitempty"`
}

// UnmarshalYAML decodes a PolicyRequest, refusing a key it does not declare.
func (r *PolicyRequest) UnmarshalYAML(node *yaml.Node) error {
	type plain PolicyRequest
	return decodeYAMLStrict(node, (*plain)(r))
}

// IsDeploymentWide reports whether the request reaches beyond where its issuer sits in the tree:
// every organization unit, or the root of every other tree. A management API leaves such a reach to
// resource files and imports.
func (r PolicyRequest) IsDeploymentWide() bool {
	return r.AllUnits != nil || (r.OtherTreeRoots != nil && r.OtherTreeRoots.Mode == OtherTreeRootsAll)
}

// ResolvedOverlay is what one organization unit may do with a shared resource.
type ResolvedOverlay struct {
	// OUID is the organization unit the rules were resolved for.
	OUID string
	// Owned reports whether the organization unit owns the resource rather than being shared it.
	Owned bool
	// Visible reports whether the organization unit can see the resource at all. When false the
	// rules are empty: an organization unit the resource never reached has nothing it may do with
	// it, and reporting the type's defaults would read as though it did.
	Visible bool
	// PolicyIDs names every policy that contributed, so an intersection is traceable to its inputs.
	PolicyIDs []string
	// Rules is the effective rule per field key.
	Rules map[string]OverlayRule
	// Sources records whether each field came from a policy or from the declared default, which is
	// the difference between "the owner decided this" and "nobody said anything".
	Sources map[string]string
}

// Revocation is a pre system flow a sharing change needs beyond the units that lose the resource, with its inputs.
type Revocation struct {
	PreFlow string            `json:"preFlow"`
	Inputs  map[string]string `json:"inputs"`
}

// decodeYAMLStrict decodes a YAML mapping into out, refusing a key out's type does not declare: a
// misspelled excludedOuIds in a resource file or an imported document would otherwise read as a
// section with no exclusions. out points at a struct whose fields all carry yaml tags. A merge key
// is accepted, and the keys of the mappings it merges in are held to the same check.
func decodeYAMLStrict(node *yaml.Node, out interface{}) error {
	if node.Kind == yaml.MappingNode {
		known := yamlFieldNames(reflect.TypeOf(out).Elem())
		if err := checkYAMLKeys(node, known, map[*yaml.Node]bool{}); err != nil {
			return err
		}
	}
	return node.Decode(out)
}

// checkYAMLKeys refuses a key of a YAML mapping that known does not hold, following merge keys into
// the mappings they merge in. visited guards against an anchor that merges itself in.
func checkYAMLKeys(mapping *yaml.Node, known map[string]bool, visited map[*yaml.Node]bool) error {
	if visited[mapping] {
		return nil
	}
	visited[mapping] = true
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		key, value := mapping.Content[i], mapping.Content[i+1]
		if isYAMLMergeKey(key) {
			if err := checkYAMLMergedKeys(value, known, visited); err != nil {
				return err
			}
			continue
		}
		if !known[key.Value] {
			return fmt.Errorf("line %d: unknown sharing policy field %q", key.Line, key.Value)
		}
	}
	return nil
}

// checkYAMLMergedKeys checks the keys of what a merge key merges in: a mapping, an alias of one, or a
// sequence of them. Any other value is left for the decoder to refuse.
func checkYAMLMergedKeys(node *yaml.Node, known map[string]bool, visited map[*yaml.Node]bool) error {
	switch node.Kind {
	case yaml.AliasNode:
		return checkYAMLMergedKeys(node.Alias, known, visited)
	case yaml.MappingNode:
		return checkYAMLKeys(node, known, visited)
	case yaml.SequenceNode:
		for _, item := range node.Content {
			if err := checkYAMLMergedKeys(item, known, visited); err != nil {
				return err
			}
		}
	}
	return nil
}

// isYAMLMergeKey reports whether a mapping key is the merge key, as the yaml.v3 decoder reads one.
func isYAMLMergeKey(key *yaml.Node) bool {
	return key.Kind == yaml.ScalarNode && key.Value == "<<" &&
		(key.Tag == "" || key.Tag == "!" || key.ShortTag() == "!!merge")
}

// yamlFieldNames returns the keys a struct's yaml tags declare.
func yamlFieldNames(t reflect.Type) map[string]bool {
	names := make(map[string]bool, t.NumField())
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("yaml"), ",")
		if name != "" && name != "-" {
			names[name] = true
		}
	}
	return names
}
