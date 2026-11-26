// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package operations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	dbmodel "github.com/thunder-id/thunderid/internal/system/database/model"
	"github.com/thunder-id/thunderid/internal/system/migration/engine"
)

const (
	rehomeOriginalUsersOperationID engine.OperationID = "entitydb/66_rehome_original_users"
	rehomeOriginalUsersRollbackID  engine.OperationID = "entitydb/" +
		"66_rehome_original_users_rollback"

	// rehomeOriginalUsersBatchSize is the number of originals moved per batch.
	rehomeOriginalUsersBatchSize = 100
)

var (
	// The statements leave UPDATED_AT alone, as every data operation of the previous release does: the column
	// records when a user was last edited, and moving the owner is not an edit. It also lets the rollback
	// restore the rows exactly.
	//
	// queryMoveOriginals moves the batch's originals from the organization unit the snapshot recorded to the
	// owner organization unit, taking both from the working table. An original that is anywhere else was moved
	// by someone else and is left alone; the verification then reports it.
	queryMoveOriginals = dbmodel.DBQuery{
		ID: "MIG-USM-12-01",
		PostgresQuery: `UPDATE "ENTITY" e SET OU_ID = m.OWNER_OU_ID
			FROM "USER_SHARE_MIGRATION" m
			WHERE m.USER_ID = ANY($1::TEXT[]) AND m.IS_ORIGINAL AND ($2 = '' OR m.DEPLOYMENT_ID = $2)
				AND e.ID = m.USER_ID AND e.DEPLOYMENT_ID = m.DEPLOYMENT_ID AND e.CATEGORY = 'user'
				AND e.OU_ID = m.OU_ID`,
	}
	queryReturnOriginals = dbmodel.DBQuery{
		ID: "MIG-USM-12-02",
		PostgresQuery: `UPDATE "ENTITY" e SET OU_ID = m.OU_ID
			FROM "USER_SHARE_MIGRATION" m
			WHERE m.USER_ID = ANY($1::TEXT[]) AND m.IS_ORIGINAL AND ($2 = '' OR m.DEPLOYMENT_ID = $2)
				AND e.ID = m.USER_ID AND e.DEPLOYMENT_ID = m.DEPLOYMENT_ID AND e.CATEGORY = 'user'
				AND e.OU_ID = m.OWNER_OU_ID`,
	}
	// queryOriginalOUCounts counts the originals by where they are now compared with the working table.
	queryOriginalOUCounts = dbmodel.DBQuery{
		ID: "MIG-USM-12-03",
		PostgresQuery: `SELECT
				COUNT(*) AS originals,
				COUNT(*) FILTER (WHERE e.OU_ID = m.OWNER_OU_ID) AS at_owner,
				COUNT(*) FILTER (WHERE e.OU_ID = m.OU_ID) AS at_origin,
				COUNT(*) FILTER (WHERE e.ID IS NULL) AS missing,
				COUNT(*) FILTER (WHERE e.ID IS NOT NULL AND e.OU_ID <> m.OWNER_OU_ID
					AND e.OU_ID <> m.OU_ID) AS elsewhere
			FROM "USER_SHARE_MIGRATION" m
			LEFT JOIN "ENTITY" e ON e.ID = m.USER_ID AND e.DEPLOYMENT_ID = m.DEPLOYMENT_ID
				AND e.CATEGORY = 'user'
			WHERE m.IS_ORIGINAL AND ($1 = '' OR m.DEPLOYMENT_ID = $1)`,
	}
)

// NewRehomeOriginalUsersOperation moves each original to its owner organization unit, the common parent that
// shares it to its former unit and to its duplicates' units. It runs in migrate, because the previous release
// lists and manages users by their own organization unit only.
func NewRehomeOriginalUsersOperation() engine.Operation {
	return &rehomeOriginalUsersOperation{}
}

type rehomeOriginalUsersOperation struct{}

func (*rehomeOriginalUsersOperation) Definition() engine.OperationDefinition {
	return engine.OperationDefinition{
		ID:               rehomeOriginalUsersOperationID,
		Description:      "Move each original user to the organization unit that shares it",
		StoreID:          engine.StoreIDEntityDB,
		Kind:             engine.OperationKindDataChange,
		InterruptionMode: engine.InterruptionModeResumable,
	}
}

func (*rehomeOriginalUsersOperation) ResolveTargets(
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

func (*rehomeOriginalUsersOperation) CheckReadiness(
	ctx context.Context,
	access engine.ReadAccess,
	_ engine.PlanContext,
) (engine.ReadinessResult, error) {
	return readinessAfterMigrationTable(
		snapshotDuplicateUsersOperationID, verifyOriginalsRehomed)(ctx, access)
}

func (*rehomeOriginalUsersOperation) PreVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyOriginalsRehomed(ctx, access, target.DeploymentID)
}

func (*rehomeOriginalUsersOperation) ExecuteBatch(
	ctx context.Context,
	execution engine.OperationExecution,
	checkpointData json.RawMessage,
) (engine.ResumableBatchResult, error) {
	checkpoint := rehomeOriginalUsersCheckpoint{}
	if len(checkpointData) > 0 {
		if err := json.Unmarshal(checkpointData, &checkpoint); err != nil {
			return engine.ResumableBatchResult{}, fmt.Errorf(
				"decode %s checkpoint: %w", rehomeOriginalUsersOperationID, err)
		}
	}
	next, completed, err := rehomeOriginalUsersBatch(ctx, execution.Access(), execution.Target(), checkpoint)
	if err != nil {
		return engine.ResumableBatchResult{}, err
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return engine.ResumableBatchResult{}, fmt.Errorf(
			"encode %s checkpoint: %w", rehomeOriginalUsersOperationID, err)
	}
	return engine.ResumableBatchResult{CheckpointData: encoded, Completed: completed}, nil
}

func (*rehomeOriginalUsersOperation) PostVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyOriginalsRehomed(ctx, access, target.DeploymentID)
}

// NewRollbackRehomeOriginalUsersOperation returns the rollback operation that undoes rehome original users.
func NewRollbackRehomeOriginalUsersOperation() engine.RollbackOperation {
	return &rollbackRehomeOriginalUsersOperation{}
}

type rollbackRehomeOriginalUsersOperation struct{}

func (*rollbackRehomeOriginalUsersOperation) Definition() engine.OperationDefinition {
	return engine.OperationDefinition{
		ID:               rehomeOriginalUsersRollbackID,
		Description:      "Move each original user back to its former organization unit",
		StoreID:          engine.StoreIDEntityDB,
		Kind:             engine.OperationKindDataChange,
		InterruptionMode: engine.InterruptionModeResumable,
	}
}

func (*rollbackRehomeOriginalUsersOperation) ResolveTargets(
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

func (*rollbackRehomeOriginalUsersOperation) CheckReadiness(
	ctx context.Context,
	access engine.ReadAccess,
	_ engine.PlanContext,
) (engine.ReadinessResult, error) {
	return readinessFromVerification(ctx, access, verifyOriginalsReturned)
}

func (*rollbackRehomeOriginalUsersOperation) PreVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyOriginalsReturned(ctx, access, target.DeploymentID)
}

func (*rollbackRehomeOriginalUsersOperation) ExecuteBatch(
	ctx context.Context,
	execution engine.OperationExecution,
	checkpointData json.RawMessage,
) (engine.ResumableBatchResult, error) {
	checkpoint := rehomeOriginalUsersCheckpoint{}
	if len(checkpointData) > 0 {
		if err := json.Unmarshal(checkpointData, &checkpoint); err != nil {
			return engine.ResumableBatchResult{}, fmt.Errorf(
				"decode %s checkpoint: %w", rehomeOriginalUsersRollbackID, err)
		}
	}
	next, completed, err := returnOriginalUsersBatch(ctx, execution.Access(), execution.Target(), checkpoint)
	if err != nil {
		return engine.ResumableBatchResult{}, err
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return engine.ResumableBatchResult{}, fmt.Errorf(
			"encode %s checkpoint: %w", rehomeOriginalUsersRollbackID, err)
	}
	return engine.ResumableBatchResult{CheckpointData: encoded, Completed: completed}, nil
}

func (*rollbackRehomeOriginalUsersOperation) PostVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyOriginalsReturned(ctx, access, target.DeploymentID)
}

func (*rollbackRehomeOriginalUsersOperation) ForwardOperationID() engine.OperationID {
	return rehomeOriginalUsersOperationID
}

func rehomeOriginalUsersBatch(
	ctx context.Context,
	access engine.ExecutionAccess,
	target engine.ExecutionTarget,
	checkpoint rehomeOriginalUsersCheckpoint,
) (rehomeOriginalUsersCheckpoint, bool, error) {
	return rehomeOriginalUsersGroupBatchWithIDs(ctx, access, target, checkpoint, rehomeOriginalUsersBatchSize,
		func(originalIDs []string) error {
			if _, err := access.Execute(ctx, engine.StoreIDEntityDB, queryMoveOriginals,
				textArray(originalIDs), target.DeploymentID); err != nil {
				return fmt.Errorf("move original users to their owner organization unit: %w", err)
			}
			return nil
		})
}

func returnOriginalUsersBatch(
	ctx context.Context,
	access engine.ExecutionAccess,
	target engine.ExecutionTarget,
	checkpoint rehomeOriginalUsersCheckpoint,
) (rehomeOriginalUsersCheckpoint, bool, error) {
	return rehomeOriginalUsersGroupBatchWithIDs(ctx, access, target, checkpoint, rehomeOriginalUsersBatchSize,
		func(originalIDs []string) error {
			if _, err := access.Execute(ctx, engine.StoreIDEntityDB, queryReturnOriginals,
				textArray(originalIDs), target.DeploymentID); err != nil {
				return fmt.Errorf("move original users back to their former organization unit: %w", err)
			}
			return nil
		})
}

func verifyOriginalsRehomed(ctx context.Context, access engine.ReadAccess, deploymentID string) (
	engine.VerificationResult, error) {
	return verifyOriginalOUs(ctx, access, deploymentID, true)
}

func verifyOriginalsReturned(ctx context.Context, access engine.ReadAccess, deploymentID string) (
	engine.VerificationResult, error) {
	return verifyOriginalOUs(ctx, access, deploymentID, false)
}

// verifyOriginalOUs is at target when every original is in its owner unit (or, when returning, its former
// unit), at source while some are still in the other one, and invalid when an original is missing or anywhere
// else.
func verifyOriginalOUs(ctx context.Context, access engine.ReadAccess, deploymentID string, toOwner bool) (
	engine.VerificationResult, error) {
	rows, err := access.Query(ctx, engine.StoreIDEntityDB, queryOriginalOUCounts, deploymentID)
	if err != nil {
		return engine.VerificationResult{}, fmt.Errorf("count original users by organization unit: %w", err)
	}
	if len(rows) != 1 {
		return engine.VerificationResult{}, fmt.Errorf("count original users: expected one row, found %d", len(rows))
	}
	originals, originalsErr := rows[0].Int64("originals")
	atOwner, ownerErr := rows[0].Int64("at_owner")
	atOrigin, originErr := rows[0].Int64("at_origin")
	missing, missingErr := rows[0].Int64("missing")
	elsewhere, elsewhereErr := rows[0].Int64("elsewhere")
	if err := errors.Join(originalsErr, ownerErr, originErr, missingErr, elsewhereErr); err != nil {
		return engine.VerificationResult{}, err
	}
	if missing > 0 || elsewhere > 0 {
		return invalidVerification("original_user_moved", fmt.Sprintf(
			"%d original users are missing and %d are in an organization unit that is neither their former nor "+
				"their owner unit", missing, elsewhere)), nil
	}
	pending, done := atOwner, atOrigin
	if toOwner {
		pending, done = atOrigin, atOwner
	}
	if pending == 0 {
		return engine.VerificationResult{State: engine.VerificationTarget, Summary: fmt.Sprintf(
			"All %d original users are in their expected organization unit", originals)}, nil
	}
	return engine.VerificationResult{State: engine.VerificationSource, Summary: fmt.Sprintf(
		"%d of %d original users are still to be moved", pending, done+pending)}, nil
}

// rehomeOriginalUsersCheckpoint is the durable position of this operation: the last deployment and key it committed.
type rehomeOriginalUsersCheckpoint struct {
	DeploymentID string `json:"deploymentId,omitempty"`
	Key          string `json:"key,omitempty"`
	Processed    int64  `json:"processed,omitempty"`
}

// rehomeOriginalUsersGroups reads the working table and pairs each original with its duplicates, ordered by
// deployment and original user ID.
func rehomeOriginalUsersGroups(ctx context.Context, access engine.ReadAccess, deploymentID string) (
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

// rehomeOriginalUsersNextGroups returns up to size groups after the checkpoint, which names the last original
// processed. The working table holds only duplicate groups, so it is read whole and paged in memory.
func rehomeOriginalUsersNextGroups(groups []migrationGroup, checkpoint rehomeOriginalUsersCheckpoint,
	size int) []migrationGroup {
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

// rehomeOriginalUsersGroupBatchWithIDs runs one batch of groups after the checkpoint with a single call that
// receives the IDs of
// the batch's originals, and advances the checkpoint past the last group. It is for operations that change
// the database with one set-based statement joined to the working table.
//
//nolint:unparam // each operation passes its own batch size constant, which may differ in future
func rehomeOriginalUsersGroupBatchWithIDs(
	ctx context.Context,
	access engine.ExecutionAccess,
	target engine.ExecutionTarget,
	checkpoint rehomeOriginalUsersCheckpoint,
	size int,
	apply func(originalIDs []string) error,
) (rehomeOriginalUsersCheckpoint, bool, error) {
	groups, err := rehomeOriginalUsersGroups(ctx, access, target.DeploymentID)
	if err != nil {
		return checkpoint, false, err
	}
	batch := rehomeOriginalUsersNextGroups(groups, checkpoint, size)
	if len(batch) == 0 {
		return checkpoint, true, nil
	}
	ids := make([]string, 0, len(batch))
	for _, group := range batch {
		ids = append(ids, group.original.userID)
	}
	if err := apply(ids); err != nil {
		return checkpoint, false, err
	}
	last := batch[len(batch)-1].original
	return rehomeOriginalUsersCheckpoint{DeploymentID: last.deploymentID, Key: last.userID}, len(batch) < size, nil
}
