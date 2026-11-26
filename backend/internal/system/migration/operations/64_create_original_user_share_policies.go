// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package operations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"

	dbmodel "github.com/thunder-id/thunderid/internal/system/database/model"
	"github.com/thunder-id/thunderid/internal/system/migration/engine"
)

const (
	createOriginalUserSharePoliciesOperationID engine.OperationID = "configdb/" +
		"64_create_original_user_share_policies"
	createOriginalUserSharePoliciesRollbackID engine.OperationID = "configdb/" +
		"64_create_original_user_share_policies_rollback"

	// createOriginalUserSharePoliciesBatchSize is the number of originals shared per batch.
	createOriginalUserSharePoliciesBatchSize = 100

	userSharingPolicySections = `{"childUnits":{"mode":"selected"}}`
)

var (
	queryInsertUserSharingPolicy = dbmodel.DBQuery{
		ID: "MIG-USM-09-01",
		PostgresQuery: `INSERT INTO "RESOURCE_SHARING_POLICY"
			(ID, RESOURCE_TYPE, RESOURCE_ID, OWNING_OU_ID, INITIATING_OU_ID, POLICY_STAGE, PARENT_POLICY_ID,
				SECTIONS, VERSION, DEPLOYMENT_ID)
			VALUES ($1, 'user', $2, $3, $3, 'share', NULL, $4::JSONB, 1, $5)
			ON CONFLICT (DEPLOYMENT_ID, RESOURCE_TYPE, RESOURCE_ID, INITIATING_OU_ID) DO NOTHING`,
	}
	queryInsertUserSharingPolicyUnit = dbmodel.DBQuery{
		ID: "MIG-USM-09-02",
		PostgresQuery: `INSERT INTO "RESOURCE_SHARING_POLICY_UNIT" (POLICY_ID, SECTION, OU_ID, REACH, DEPLOYMENT_ID)
			VALUES ($1, 'childUnits', $2, 'unit', $3)
			ON CONFLICT (DEPLOYMENT_ID, POLICY_ID, OU_ID) DO NOTHING`,
	}
	queryUserSharingPolicies = dbmodel.DBQuery{
		ID: "MIG-USM-09-03",
		PostgresQuery: `SELECT ID, RESOURCE_ID, OWNING_OU_ID, INITIATING_OU_ID, POLICY_STAGE, PARENT_POLICY_ID,
				SECTIONS::TEXT AS SECTIONS, DEPLOYMENT_ID
			FROM "RESOURCE_SHARING_POLICY"
			WHERE RESOURCE_TYPE = 'user' AND RESOURCE_ID = ANY($1::TEXT[]) AND ($2 = '' OR DEPLOYMENT_ID = $2)`,
	}
	queryUserSharingPolicyUnits = dbmodel.DBQuery{
		ID: "MIG-USM-09-04",
		PostgresQuery: `SELECT POLICY_ID, SECTION, OU_ID, REACH FROM "RESOURCE_SHARING_POLICY_UNIT"
			WHERE POLICY_ID = ANY($1::TEXT[]) AND ($2 = '' OR DEPLOYMENT_ID = $2)`,
	}
	queryUserSharingPolicyOverlayRules = dbmodel.DBQuery{
		ID: "MIG-USM-09-05",
		PostgresQuery: `SELECT POLICY_ID FROM "RESOURCE_SHARING_POLICY_OVERLAY_RULE"
			WHERE POLICY_ID = ANY($1::TEXT[]) AND ($2 = '' OR DEPLOYMENT_ID = $2)`,
	}
	queryDeleteUserSharingPolicy = dbmodel.DBQuery{
		ID:            "MIG-USM-09-06",
		PostgresQuery: `DELETE FROM "RESOURCE_SHARING_POLICY" WHERE ID = $1 AND DEPLOYMENT_ID = $2`,
	}
)

// NewCreateOriginalUserSharePoliciesOperation shares each original from its owner organization unit to its
// own unit and to the unit of every duplicate. The policy names each unit as a direct child with unit reach
// and carries no overlay rules, because users get their roles through the groups of each unit.
func NewCreateOriginalUserSharePoliciesOperation() engine.Operation {
	return &createOriginalUserSharePoliciesOperation{}
}

type createOriginalUserSharePoliciesOperation struct{}

func (*createOriginalUserSharePoliciesOperation) Definition() engine.OperationDefinition {
	return engine.OperationDefinition{
		ID:               createOriginalUserSharePoliciesOperationID,
		Description:      "Share each original user to its own organization unit and to those of its duplicates",
		StoreID:          engine.StoreIDConfigDB,
		ReadStoreIDs:     []engine.StoreID{engine.StoreIDEntityDB},
		Kind:             engine.OperationKindDataChange,
		InterruptionMode: engine.InterruptionModeResumable,
	}
}

func (*createOriginalUserSharePoliciesOperation) ResolveTargets(
	_ context.Context,
	_ engine.ReadAccess,
	selection engine.MigrationSelection,
) ([]engine.ExecutionTarget, error) {
	if len(selection.DeploymentIDs) == 0 {
		return []engine.ExecutionTarget{{}}, nil
	}
	targets := make([]engine.ExecutionTarget, 0, len(selection.DeploymentIDs))
	for _, deploymentID := range selection.DeploymentIDs {
		targets = append(targets, engine.ExecutionTarget{DeploymentID: deploymentID})
	}
	return targets, nil
}

func (*createOriginalUserSharePoliciesOperation) CheckReadiness(
	ctx context.Context,
	access engine.ReadAccess,
	_ engine.PlanContext,
) (engine.ReadinessResult, error) {
	return readinessAfterMigrationTable(
		snapshotDuplicateUsersOperationID, verifyOriginalUserSharePolicies)(ctx, access)
}

func (*createOriginalUserSharePoliciesOperation) PreVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyOriginalUserSharePolicies(ctx, access, target.DeploymentID)
}

func (*createOriginalUserSharePoliciesOperation) ExecuteBatch(
	ctx context.Context,
	execution engine.OperationExecution,
	checkpointData json.RawMessage,
) (engine.ResumableBatchResult, error) {
	checkpoint := createOriginalUserSharePoliciesCheckpoint{}
	if len(checkpointData) > 0 {
		if err := json.Unmarshal(checkpointData, &checkpoint); err != nil {
			return engine.ResumableBatchResult{}, fmt.Errorf(
				"decode %s checkpoint: %w", createOriginalUserSharePoliciesOperationID, err)
		}
	}
	next, completed, err := createOriginalUserSharePoliciesBatch(ctx, execution.Access(), execution.Target(),
		checkpoint)
	if err != nil {
		return engine.ResumableBatchResult{}, err
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return engine.ResumableBatchResult{}, fmt.Errorf(
			"encode %s checkpoint: %w", createOriginalUserSharePoliciesOperationID, err)
	}
	return engine.ResumableBatchResult{CheckpointData: encoded, Completed: completed}, nil
}

func (*createOriginalUserSharePoliciesOperation) PostVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyOriginalUserSharePolicies(ctx, access, target.DeploymentID)
}

// NewRollbackCreateOriginalUserSharePoliciesOperation returns the rollback of the matching forward operation.
func NewRollbackCreateOriginalUserSharePoliciesOperation() engine.RollbackOperation {
	return &rollbackCreateOriginalUserSharePoliciesOperation{}
}

type rollbackCreateOriginalUserSharePoliciesOperation struct{}

func (*rollbackCreateOriginalUserSharePoliciesOperation) Definition() engine.OperationDefinition {
	return engine.OperationDefinition{
		ID:               createOriginalUserSharePoliciesRollbackID,
		Description:      "Remove the sharing policies created for original users",
		StoreID:          engine.StoreIDConfigDB,
		ReadStoreIDs:     []engine.StoreID{engine.StoreIDEntityDB},
		Kind:             engine.OperationKindDataChange,
		InterruptionMode: engine.InterruptionModeResumable,
	}
}

func (*rollbackCreateOriginalUserSharePoliciesOperation) ResolveTargets(
	_ context.Context,
	_ engine.ReadAccess,
	selection engine.MigrationSelection,
) ([]engine.ExecutionTarget, error) {
	if len(selection.DeploymentIDs) == 0 {
		return []engine.ExecutionTarget{{}}, nil
	}
	targets := make([]engine.ExecutionTarget, 0, len(selection.DeploymentIDs))
	for _, deploymentID := range selection.DeploymentIDs {
		targets = append(targets, engine.ExecutionTarget{DeploymentID: deploymentID})
	}
	return targets, nil
}

func (*rollbackCreateOriginalUserSharePoliciesOperation) CheckReadiness(
	ctx context.Context,
	access engine.ReadAccess,
	_ engine.PlanContext,
) (engine.ReadinessResult, error) {
	return readinessFromVerification(ctx, access, verifyOriginalUserSharePoliciesRemoved)
}

func (*rollbackCreateOriginalUserSharePoliciesOperation) PreVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyOriginalUserSharePoliciesRemoved(ctx, access, target.DeploymentID)
}

func (*rollbackCreateOriginalUserSharePoliciesOperation) ExecuteBatch(
	ctx context.Context,
	execution engine.OperationExecution,
	checkpointData json.RawMessage,
) (engine.ResumableBatchResult, error) {
	checkpoint := createOriginalUserSharePoliciesCheckpoint{}
	if len(checkpointData) > 0 {
		if err := json.Unmarshal(checkpointData, &checkpoint); err != nil {
			return engine.ResumableBatchResult{}, fmt.Errorf(
				"decode %s checkpoint: %w", createOriginalUserSharePoliciesRollbackID, err)
		}
	}
	next, completed, err := removeOriginalUserSharePoliciesBatch(ctx, execution.Access(), execution.Target(),
		checkpoint)
	if err != nil {
		return engine.ResumableBatchResult{}, err
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return engine.ResumableBatchResult{}, fmt.Errorf(
			"encode %s checkpoint: %w", createOriginalUserSharePoliciesRollbackID, err)
	}
	return engine.ResumableBatchResult{CheckpointData: encoded, Completed: completed}, nil
}

func (*rollbackCreateOriginalUserSharePoliciesOperation) PostVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyOriginalUserSharePoliciesRemoved(ctx, access, target.DeploymentID)
}

func (*rollbackCreateOriginalUserSharePoliciesOperation) ForwardOperationID() engine.OperationID {
	return createOriginalUserSharePoliciesOperationID
}

func createOriginalUserSharePoliciesBatch(
	ctx context.Context,
	access engine.ExecutionAccess,
	target engine.ExecutionTarget,
	checkpoint createOriginalUserSharePoliciesCheckpoint,
) (createOriginalUserSharePoliciesCheckpoint, bool, error) {
	return createOriginalUserSharePoliciesGroupBatch(ctx, access, target, checkpoint,
		createOriginalUserSharePoliciesBatchSize,
		func(group migrationGroup) error {
			original := group.original
			if original.sharingPolicyID == "" || original.ownerOUID == "" {
				return fmt.Errorf("original %q has no recorded sharing policy or owner", original.userID)
			}
			if _, err := access.Execute(ctx, engine.StoreIDConfigDB, queryInsertUserSharingPolicy,
				original.sharingPolicyID, original.userID, original.ownerOUID, userSharingPolicySections,
				original.deploymentID); err != nil {
				return fmt.Errorf("create sharing policy for user %q: %w", original.userID, err)
			}
			for _, ouID := range group.sharedOUs() {
				if _, err := access.Execute(ctx, engine.StoreIDConfigDB, queryInsertUserSharingPolicyUnit,
					original.sharingPolicyID, ouID, original.deploymentID); err != nil {
					return fmt.Errorf("share user %q to organization unit %q: %w", original.userID, ouID, err)
				}
			}
			return nil
		})
}

func removeOriginalUserSharePoliciesBatch(
	ctx context.Context,
	access engine.ExecutionAccess,
	target engine.ExecutionTarget,
	checkpoint createOriginalUserSharePoliciesCheckpoint,
) (createOriginalUserSharePoliciesCheckpoint, bool, error) {
	return createOriginalUserSharePoliciesGroupBatch(ctx, access, target, checkpoint,
		createOriginalUserSharePoliciesBatchSize,
		func(group migrationGroup) error {
			if group.original.sharingPolicyID == "" {
				return nil
			}
			if _, err := access.Execute(ctx, engine.StoreIDConfigDB, queryDeleteUserSharingPolicy,
				group.original.sharingPolicyID, group.original.deploymentID); err != nil {
				return fmt.Errorf("remove sharing policy of user %q: %w", group.original.userID, err)
			}
			return nil
		})
}

// sharedOUs returns the organization units the original is shared to: its own and each duplicate's.
func (g migrationGroup) sharedOUs() []string {
	ous := make([]string, 0, 1+len(g.duplicates))
	ous = append(ous, g.original.ouID)
	for _, duplicate := range g.duplicates {
		ous = append(ous, duplicate.ouID)
	}
	sort.Strings(ous)
	return ous
}

// userSharingPolicy is one user sharing policy and its named units.
type userSharingPolicy struct {
	id             string
	resourceID     string
	owningOUID     string
	initiatingOUID string
	stage          string
	parentPolicyID string
	sections       string
	units          []string
}

func verifyOriginalUserSharePolicies(
	ctx context.Context,
	access engine.ReadAccess,
	deploymentID string,
) (engine.VerificationResult, error) {
	groups, err := createOriginalUserSharePoliciesGroups(ctx, access, deploymentID)
	if err != nil {
		return engine.VerificationResult{}, err
	}
	policies, err := readUserSharingPolicies(ctx, access, groups, deploymentID)
	if err != nil {
		return engine.VerificationResult{}, err
	}
	shared := 0
	for _, group := range groups {
		original := group.original
		var matching *userSharingPolicy
		for index := range policies[original.userID] {
			policy := &policies[original.userID][index]
			if policy.id != original.sharingPolicyID {
				return invalidVerification("unexpected_user_sharing_policy", fmt.Sprintf(
					"User %q already has sharing policy %q", original.userID, policy.id)), nil
			}
			matching = policy
		}
		if matching == nil {
			continue
		}
		if finding := matching.mismatch(original.ownerOUID, group.sharedOUs()); finding != "" {
			return invalidVerification("unexpected_user_sharing_policy", fmt.Sprintf(
				"Sharing policy %q of user %q %s", matching.id, original.userID, finding)), nil
		}
		if len(matching.units) == len(group.sharedOUs()) {
			shared++
		}
	}
	if shared == len(groups) {
		return engine.VerificationResult{State: engine.VerificationTarget, Summary: fmt.Sprintf(
			"All %d original users are shared to their organization units", shared)}, nil
	}
	return engine.VerificationResult{State: engine.VerificationSource, Summary: fmt.Sprintf(
		"%d of %d original users are shared to their organization units", shared, len(groups))}, nil
}

func verifyOriginalUserSharePoliciesRemoved(
	ctx context.Context,
	access engine.ReadAccess,
	deploymentID string,
) (engine.VerificationResult, error) {
	groups, err := createOriginalUserSharePoliciesGroups(ctx, access, deploymentID)
	if err != nil {
		return engine.VerificationResult{}, err
	}
	policies, err := readUserSharingPolicies(ctx, access, groups, deploymentID)
	if err != nil {
		return engine.VerificationResult{}, err
	}
	remaining := 0
	for _, group := range groups {
		for _, policy := range policies[group.original.userID] {
			if policy.id == group.original.sharingPolicyID {
				remaining++
			}
		}
	}
	if remaining == 0 {
		return engine.VerificationResult{
			State: engine.VerificationTarget, Summary: "No sharing policy created for an original user remains",
		}, nil
	}
	return engine.VerificationResult{State: engine.VerificationSource, Summary: fmt.Sprintf(
		"%d sharing policies created for original users remain", remaining)}, nil
}

// mismatch describes how the policy differs from the expected share, or returns an empty string. Named units
// that are still missing are not a mismatch, because a batch adds them.
func (p userSharingPolicy) mismatch(ownerOUID string, sharedOUs []string) string {
	if p.owningOUID != ownerOUID || p.initiatingOUID != ownerOUID {
		return fmt.Sprintf("is not owned and initiated by organization unit %q", ownerOUID)
	}
	if p.stage != "share" || p.parentPolicyID != "" {
		return "is not a first-stage share"
	}
	var actual, expected interface{}
	if json.Unmarshal([]byte(p.sections), &actual) != nil ||
		json.Unmarshal([]byte(userSharingPolicySections), &expected) != nil || !reflect.DeepEqual(actual, expected) {
		return fmt.Sprintf("has sections %s", p.sections)
	}
	allowed := map[string]bool{}
	for _, ouID := range sharedOUs {
		allowed[ouID] = true
	}
	for _, unit := range p.units {
		if !allowed[unit] {
			return fmt.Sprintf("names unexpected unit %s", unit)
		}
	}
	return ""
}

// readUserSharingPolicies returns the user sharing policies of the originals, keyed by user ID, with their
// named units. A unit that is not a child unit with unit reach, or any overlay rule, is reported as a unit
// the share does not expect.
func readUserSharingPolicies(
	ctx context.Context,
	access engine.ReadAccess,
	groups []migrationGroup,
	deploymentID string,
) (map[string][]userSharingPolicy, error) {
	originalIDs := make([]string, 0, len(groups))
	for _, group := range groups {
		originalIDs = append(originalIDs, group.original.userID)
	}
	policies := map[string][]userSharingPolicy{}
	if len(originalIDs) == 0 {
		return policies, nil
	}
	rows, err := access.Query(ctx, engine.StoreIDConfigDB, queryUserSharingPolicies,
		textArray(originalIDs), deploymentID)
	if err != nil {
		return nil, fmt.Errorf("read user sharing policies: %w", err)
	}
	byID := map[string]*userSharingPolicy{}
	var policyIDs []string
	for _, row := range rows {
		id, idErr := row.String("id")
		resourceID, resourceErr := row.String("resource_id")
		owning, owningErr := row.String("owning_ou_id")
		initiating, initiatingErr := row.String("initiating_ou_id")
		stage, stageErr := row.String("policy_stage")
		parent, parentErr := optionalString(row, "parent_policy_id")
		sections, sectionsErr := row.String("sections")
		if err := errors.Join(idErr, resourceErr, owningErr, initiatingErr, stageErr, parentErr,
			sectionsErr); err != nil {
			return nil, fmt.Errorf("read user sharing policy: %w", err)
		}
		policies[resourceID] = append(policies[resourceID], userSharingPolicy{
			id: id, resourceID: resourceID, owningOUID: owning, initiatingOUID: initiating, stage: stage,
			parentPolicyID: parent, sections: sections,
		})
		policyIDs = append(policyIDs, id)
	}
	if len(policyIDs) == 0 {
		return policies, nil
	}
	for resourceID := range policies {
		for index := range policies[resourceID] {
			byID[policies[resourceID][index].id] = &policies[resourceID][index]
		}
	}
	unitRows, err := access.Query(ctx, engine.StoreIDConfigDB, queryUserSharingPolicyUnits,
		textArray(policyIDs), deploymentID)
	if err != nil {
		return nil, fmt.Errorf("read user sharing policy units: %w", err)
	}
	for _, row := range unitRows {
		policyID, policyErr := row.String("policy_id")
		section, sectionErr := row.String("section")
		ouID, ouErr := row.String("ou_id")
		reach, reachErr := row.String("reach")
		if err := errors.Join(policyErr, sectionErr, ouErr, reachErr); err != nil {
			return nil, fmt.Errorf("read user sharing policy unit: %w", err)
		}
		if policy, exists := byID[policyID]; exists {
			unit := ouID
			if section != "childUnits" || reach != "unit" {
				unit = fmt.Sprintf("%s (%s, %s)", ouID, section, reach)
			}
			policy.units = append(policy.units, unit)
		}
	}
	ruleRows, err := access.Query(ctx, engine.StoreIDConfigDB, queryUserSharingPolicyOverlayRules,
		textArray(policyIDs), deploymentID)
	if err != nil {
		return nil, fmt.Errorf("read user sharing policy overlay rules: %w", err)
	}
	for _, row := range ruleRows {
		policyID, err := row.String("policy_id")
		if err != nil {
			return nil, fmt.Errorf("read user sharing policy overlay rule: %w", err)
		}
		if policy, exists := byID[policyID]; exists {
			policy.units = append(policy.units, "overlay rule")
		}
	}
	return policies, nil
}

// createOriginalUserSharePoliciesCheckpoint is the durable position of this operation: the last deployment and key
// it committed.
type createOriginalUserSharePoliciesCheckpoint struct {
	DeploymentID string `json:"deploymentId,omitempty"`
	Key          string `json:"key,omitempty"`
	Processed    int64  `json:"processed,omitempty"`
}

// createOriginalUserSharePoliciesGroups reads the working table and pairs each original with its duplicates,
// ordered by
// deployment and original user ID.
func createOriginalUserSharePoliciesGroups(ctx context.Context, access engine.ReadAccess, deploymentID string) (
	[]migrationGroup, error) {
	users, err := readMigrationUsers(ctx, access, deploymentID)
	if err != nil {
		return nil, err
	}
	groups, err := groupMigrationUsers(users)
	if err != nil {
		return nil, err
	}
	// The database collation may order IDs differently from Go; paging compares in Go.
	sort.SliceStable(groups, func(i, j int) bool {
		if groups[i].original.deploymentID != groups[j].original.deploymentID {
			return groups[i].original.deploymentID < groups[j].original.deploymentID
		}
		return groups[i].original.userID < groups[j].original.userID
	})
	return groups, nil
}

// createOriginalUserSharePoliciesNextGroups returns up to size groups after the checkpoint, which names the last
// original
// processed. The working table holds only duplicate groups, so it is read whole and paged in memory.
func createOriginalUserSharePoliciesNextGroups(groups []migrationGroup,
	checkpoint createOriginalUserSharePoliciesCheckpoint, size int) []migrationGroup {
	start := sort.Search(len(groups), func(index int) bool {
		group := groups[index].original
		return group.deploymentID > checkpoint.DeploymentID ||
			(group.deploymentID == checkpoint.DeploymentID && group.userID > checkpoint.Key)
	})
	end := start + size
	if end > len(groups) {
		end = len(groups)
	}
	return groups[start:end]
}

// createOriginalUserSharePoliciesGroupBatch runs one batch of groups after the checkpoint and advances it past the
// last group.
//
//nolint:unparam // each operation passes its own batch size constant, which may differ in future
func createOriginalUserSharePoliciesGroupBatch(
	ctx context.Context,
	access engine.ExecutionAccess,
	target engine.ExecutionTarget,
	checkpoint createOriginalUserSharePoliciesCheckpoint,
	size int,
	apply func(group migrationGroup) error,
) (createOriginalUserSharePoliciesCheckpoint, bool, error) {
	groups, err := createOriginalUserSharePoliciesGroups(ctx, access, target.DeploymentID)
	if err != nil {
		return checkpoint, false, err
	}
	batch := createOriginalUserSharePoliciesNextGroups(groups, checkpoint, size)
	for _, group := range batch {
		if err := apply(group); err != nil {
			return checkpoint, false, err
		}
		checkpoint = createOriginalUserSharePoliciesCheckpoint{DeploymentID: group.original.deploymentID,
			Key: group.original.userID}
	}
	return checkpoint, len(batch) < size, nil
}
