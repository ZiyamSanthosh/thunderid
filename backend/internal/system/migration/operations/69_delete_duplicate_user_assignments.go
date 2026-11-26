// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package operations

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	dbmodel "github.com/thunder-id/thunderid/internal/system/database/model"
	"github.com/thunder-id/thunderid/internal/system/migration/engine"
)

const (
	deleteDuplicateUserAssignmentsOperationID engine.OperationID = "configdb/" +
		"69_delete_duplicate_user_assignments"

	// deleteDuplicateUserAssignmentsBatchSize is the number of originals whose duplicates' configuration rows
	// are removed per batch.
	deleteDuplicateUserAssignmentsBatchSize = 100
)

var (
	queryDeleteDuplicateRoleAssignments = dbmodel.DBQuery{
		ID: "MIG-USM-15-01",
		PostgresQuery: `DELETE FROM "ROLE_ASSIGNMENT"
			WHERE ASSIGNEE_TYPE = 'entity' AND ASSIGNEE_ID = ANY($1::TEXT[]) AND ($2 = '' OR DEPLOYMENT_ID = $2)`,
	}
	queryDeleteDuplicateSharingPolicies = dbmodel.DBQuery{
		ID: "MIG-USM-15-02",
		PostgresQuery: `DELETE FROM "RESOURCE_SHARING_POLICY"
			WHERE RESOURCE_TYPE = 'user' AND RESOURCE_ID = ANY($1::TEXT[]) AND ($2 = '' OR DEPLOYMENT_ID = $2)`,
	}
)

// NewDeleteDuplicateUserAssignmentsOperation removes the configuration that names a duplicate user: direct
// role assignments and sharing policies of the user. Operation 10's checks keep the first at zero; both are
// removed so no reference to a deleted user remains. A policy's units and overlay rules cascade.
func NewDeleteDuplicateUserAssignmentsOperation() engine.Operation {
	return &deleteDuplicateUserAssignmentsOperation{}
}

type deleteDuplicateUserAssignmentsOperation struct{}

func (*deleteDuplicateUserAssignmentsOperation) Definition() engine.OperationDefinition {
	return engine.OperationDefinition{
		ID:               deleteDuplicateUserAssignmentsOperationID,
		Description:      "Delete the role assignments and sharing policies of duplicate users",
		StoreID:          engine.StoreIDConfigDB,
		ReadStoreIDs:     []engine.StoreID{engine.StoreIDEntityDB},
		Kind:             engine.OperationKindDataChange,
		InterruptionMode: engine.InterruptionModeResumable,
	}
}

func (*deleteDuplicateUserAssignmentsOperation) ResolveTargets(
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

func (*deleteDuplicateUserAssignmentsOperation) CheckReadiness(
	ctx context.Context,
	access engine.ReadAccess,
	_ engine.PlanContext,
) (engine.ReadinessResult, error) {
	return readinessAfterMigrationTable(
		snapshotDuplicateUsersOperationID, verifyDuplicateAssignmentsDeleted)(ctx, access)
}

func (*deleteDuplicateUserAssignmentsOperation) PreVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyDuplicateAssignmentsDeleted(ctx, access, target.DeploymentID)
}

func (*deleteDuplicateUserAssignmentsOperation) ExecuteBatch(
	ctx context.Context,
	execution engine.OperationExecution,
	checkpointData json.RawMessage,
) (engine.ResumableBatchResult, error) {
	checkpoint := deleteDuplicateUserAssignmentsCheckpoint{}
	if len(checkpointData) > 0 {
		if err := json.Unmarshal(checkpointData, &checkpoint); err != nil {
			return engine.ResumableBatchResult{}, fmt.Errorf(
				"decode %s checkpoint: %w", deleteDuplicateUserAssignmentsOperationID, err)
		}
	}
	next, completed, err := deleteDuplicateUserAssignmentsBatch(ctx, execution.Access(), execution.Target(),
		checkpoint)
	if err != nil {
		return engine.ResumableBatchResult{}, err
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return engine.ResumableBatchResult{}, fmt.Errorf(
			"encode %s checkpoint: %w", deleteDuplicateUserAssignmentsOperationID, err)
	}
	return engine.ResumableBatchResult{CheckpointData: encoded, Completed: completed}, nil
}

func (*deleteDuplicateUserAssignmentsOperation) PostVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyDuplicateAssignmentsDeleted(ctx, access, target.DeploymentID)
}

func deleteDuplicateUserAssignmentsBatch(
	ctx context.Context,
	access engine.ExecutionAccess,
	target engine.ExecutionTarget,
	checkpoint deleteDuplicateUserAssignmentsCheckpoint,
) (deleteDuplicateUserAssignmentsCheckpoint, bool, error) {
	groups, err := deleteDuplicateUserAssignmentsGroups(ctx, access, target.DeploymentID)
	if err != nil {
		return checkpoint, false, err
	}
	batch := deleteDuplicateUserAssignmentsNextGroups(groups, checkpoint, deleteDuplicateUserAssignmentsBatchSize)
	if ids := duplicateIDs(batch); len(ids) > 0 {
		for _, query := range []dbmodel.DBQuery{
			queryDeleteDuplicateRoleAssignments, queryDeleteDuplicateSharingPolicies,
		} {
			if _, err := access.Execute(ctx, engine.StoreIDConfigDB, query, textArray(ids),
				target.DeploymentID); err != nil {
				return checkpoint, false, fmt.Errorf("delete duplicate users' configuration: %w", err)
			}
		}
	}
	if len(batch) > 0 {
		last := batch[len(batch)-1].original
		checkpoint = deleteDuplicateUserAssignmentsCheckpoint{DeploymentID: last.deploymentID, Key: last.userID}
	}
	return checkpoint, len(batch) < deleteDuplicateUserAssignmentsBatchSize, nil
}

func verifyDuplicateAssignmentsDeleted(ctx context.Context, access engine.ReadAccess, deploymentID string) (
	engine.VerificationResult, error) {
	groups, err := deleteDuplicateUserAssignmentsGroups(ctx, access, deploymentID)
	if err != nil {
		return engine.VerificationResult{}, err
	}
	ids := duplicateIDs(groups)
	if len(ids) == 0 {
		return engine.VerificationResult{State: engine.VerificationTarget, Summary: "There are no duplicate users"},
			nil
	}
	remaining := 0
	for _, query := range []dbmodel.DBQuery{queryDirectUserRoleAssignments, queryUserSharingPolicies} {
		rows, err := access.Query(ctx, engine.StoreIDConfigDB, query, textArray(ids), deploymentID)
		if err != nil {
			return engine.VerificationResult{}, fmt.Errorf("read duplicate users' configuration: %w", err)
		}
		remaining += len(rows)
	}
	if remaining == 0 {
		return engine.VerificationResult{
			State: engine.VerificationTarget, Summary: "No role assignment or sharing policy names a duplicate user",
		}, nil
	}
	return engine.VerificationResult{State: engine.VerificationSource, Summary: fmt.Sprintf(
		"%d role assignments or sharing policies name duplicate users", remaining)}, nil
}

// deleteDuplicateUserAssignmentsCheckpoint is the durable position of this operation: the last deployment and key
// it committed.
type deleteDuplicateUserAssignmentsCheckpoint struct {
	DeploymentID string `json:"deploymentId,omitempty"`
	Key          string `json:"key,omitempty"`
	Processed    int64  `json:"processed,omitempty"`
}

// deleteDuplicateUserAssignmentsGroups reads the working table and pairs each original with its duplicates,
// ordered by
// deployment and original user ID.
func deleteDuplicateUserAssignmentsGroups(ctx context.Context, access engine.ReadAccess, deploymentID string) (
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

// deleteDuplicateUserAssignmentsNextGroups returns up to size groups after the checkpoint, which names the last
// original
// processed. The working table holds only duplicate groups, so it is read whole and paged in memory.
func deleteDuplicateUserAssignmentsNextGroups(groups []migrationGroup,
	checkpoint deleteDuplicateUserAssignmentsCheckpoint, size int) []migrationGroup {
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
