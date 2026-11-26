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
	deleteDuplicateUserSessionsOperationID engine.OperationID = "runtime_persistent/" +
		"68_delete_duplicate_user_sessions"

	// deleteDuplicateUserSessionsBatchSize is the number of originals whose duplicates' runtime state is
	// removed per batch.
	deleteDuplicateUserSessionsBatchSize = 100
)

// duplicateRuntimeTable is a runtime_persistent table that holds rows for a user. Tables that a deployment
// may not have are skipped when absent.
type duplicateRuntimeTable struct {
	name     string
	optional bool
	remove   dbmodel.DBQuery
	count    dbmodel.DBQuery
}

// The session's context and participants are removed before the session that identifies them.
var duplicateRuntimeTables = []duplicateRuntimeTable{
	{
		name: "SSO_SESSION_CONTEXT",
		remove: dbmodel.DBQuery{ID: "MIG-USM-14-01", PostgresQuery: `DELETE FROM "SSO_SESSION_CONTEXT" c
			USING "SESSION" s
			WHERE c.SESSION_ID = s.SESSION_ID AND c.DEPLOYMENT_ID = s.DEPLOYMENT_ID
				AND s.SUBJECT_ID = ANY($1::TEXT[]) AND ($2 = '' OR s.DEPLOYMENT_ID = $2)`},
		count: dbmodel.DBQuery{ID: "MIG-USM-14-02", PostgresQuery: `SELECT COUNT(*) AS row_count
			FROM "SSO_SESSION_CONTEXT" c INNER JOIN "SESSION" s
				ON c.SESSION_ID = s.SESSION_ID AND c.DEPLOYMENT_ID = s.DEPLOYMENT_ID
			WHERE s.SUBJECT_ID = ANY($1::TEXT[]) AND ($2 = '' OR s.DEPLOYMENT_ID = $2)`},
	},
	{
		name: "SESSION_PARTICIPANT",
		remove: dbmodel.DBQuery{ID: "MIG-USM-14-03", PostgresQuery: `DELETE FROM "SESSION_PARTICIPANT" p
			USING "SESSION" s
			WHERE p.SESSION_ID = s.SESSION_ID AND p.DEPLOYMENT_ID = s.DEPLOYMENT_ID
				AND s.SUBJECT_ID = ANY($1::TEXT[]) AND ($2 = '' OR s.DEPLOYMENT_ID = $2)`},
		count: dbmodel.DBQuery{ID: "MIG-USM-14-04", PostgresQuery: `SELECT COUNT(*) AS row_count
			FROM "SESSION_PARTICIPANT" p INNER JOIN "SESSION" s
				ON p.SESSION_ID = s.SESSION_ID AND p.DEPLOYMENT_ID = s.DEPLOYMENT_ID
			WHERE s.SUBJECT_ID = ANY($1::TEXT[]) AND ($2 = '' OR s.DEPLOYMENT_ID = $2)`},
	},
	{
		name: "SESSION",
		remove: dbmodel.DBQuery{ID: "MIG-USM-14-05", PostgresQuery: `DELETE FROM "SESSION"
			WHERE SUBJECT_ID = ANY($1::TEXT[]) AND ($2 = '' OR DEPLOYMENT_ID = $2)`},
		count: dbmodel.DBQuery{ID: "MIG-USM-14-06", PostgresQuery: `SELECT COUNT(*) AS row_count FROM "SESSION"
			WHERE SUBJECT_ID = ANY($1::TEXT[]) AND ($2 = '' OR DEPLOYMENT_ID = $2)`},
	},
	{
		name: "ENTITY_RUNTIME_DATA", optional: true,
		remove: dbmodel.DBQuery{ID: "MIG-USM-14-07", PostgresQuery: `DELETE FROM "ENTITY_RUNTIME_DATA"
			WHERE ENTITY_ID = ANY($1::TEXT[]) AND ($2 = '' OR DEPLOYMENT_ID = $2)`},
		count: dbmodel.DBQuery{ID: "MIG-USM-14-08", PostgresQuery: `SELECT COUNT(*) AS row_count
			FROM "ENTITY_RUNTIME_DATA" WHERE ENTITY_ID = ANY($1::TEXT[]) AND ($2 = '' OR DEPLOYMENT_ID = $2)`},
	},
	{
		name: "CONSENT_AUTHORIZATION", optional: true,
		remove: dbmodel.DBQuery{ID: "MIG-USM-14-09", PostgresQuery: `DELETE FROM "CONSENT_AUTHORIZATION"
			WHERE USER_ID = ANY($1::TEXT[]) AND ($2 = '' OR DEPLOYMENT_ID = $2)`},
		count: dbmodel.DBQuery{ID: "MIG-USM-14-10", PostgresQuery: `SELECT COUNT(*) AS row_count
			FROM "CONSENT_AUTHORIZATION" WHERE USER_ID = ANY($1::TEXT[]) AND ($2 = '' OR DEPLOYMENT_ID = $2)`},
	},
}

// NewDeleteDuplicateUserSessionsOperation removes the runtime state of the duplicate users before the users
// themselves are deleted: their sessions with each session's participants and context, their entity runtime
// data and their consent authorizations.
func NewDeleteDuplicateUserSessionsOperation() engine.Operation {
	return &deleteDuplicateUserSessionsOperation{}
}

type deleteDuplicateUserSessionsOperation struct{}

func (*deleteDuplicateUserSessionsOperation) Definition() engine.OperationDefinition {
	return engine.OperationDefinition{
		ID:               deleteDuplicateUserSessionsOperationID,
		Description:      "Delete the sessions and runtime data of duplicate users",
		StoreID:          engine.StoreIDRuntimePersistent,
		ReadStoreIDs:     []engine.StoreID{engine.StoreIDEntityDB},
		Kind:             engine.OperationKindDataChange,
		InterruptionMode: engine.InterruptionModeResumable,
	}
}

func (*deleteDuplicateUserSessionsOperation) ResolveTargets(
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

func (*deleteDuplicateUserSessionsOperation) CheckReadiness(
	ctx context.Context,
	access engine.ReadAccess,
	_ engine.PlanContext,
) (engine.ReadinessResult, error) {
	return readinessAfterMigrationTable(
		snapshotDuplicateUsersOperationID, verifyDuplicateRuntimeStateDeleted)(ctx, access)
}

func (*deleteDuplicateUserSessionsOperation) PreVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyDuplicateRuntimeStateDeleted(ctx, access, target.DeploymentID)
}

func (*deleteDuplicateUserSessionsOperation) ExecuteBatch(
	ctx context.Context,
	execution engine.OperationExecution,
	checkpointData json.RawMessage,
) (engine.ResumableBatchResult, error) {
	checkpoint := deleteDuplicateUserSessionsCheckpoint{}
	if len(checkpointData) > 0 {
		if err := json.Unmarshal(checkpointData, &checkpoint); err != nil {
			return engine.ResumableBatchResult{}, fmt.Errorf(
				"decode %s checkpoint: %w", deleteDuplicateUserSessionsOperationID, err)
		}
	}
	next, completed, err := deleteDuplicateUserSessionsBatch(ctx, execution.Access(), execution.Target(), checkpoint)
	if err != nil {
		return engine.ResumableBatchResult{}, err
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return engine.ResumableBatchResult{}, fmt.Errorf(
			"encode %s checkpoint: %w", deleteDuplicateUserSessionsOperationID, err)
	}
	return engine.ResumableBatchResult{CheckpointData: encoded, Completed: completed}, nil
}

func (*deleteDuplicateUserSessionsOperation) PostVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyDuplicateRuntimeStateDeleted(ctx, access, target.DeploymentID)
}

func deleteDuplicateUserSessionsBatch(
	ctx context.Context,
	access engine.ExecutionAccess,
	target engine.ExecutionTarget,
	checkpoint deleteDuplicateUserSessionsCheckpoint,
) (deleteDuplicateUserSessionsCheckpoint, bool, error) {
	groups, err := deleteDuplicateUserSessionsGroups(ctx, access, target.DeploymentID)
	if err != nil {
		return checkpoint, false, err
	}
	batch := deleteDuplicateUserSessionsNextGroups(groups, checkpoint, deleteDuplicateUserSessionsBatchSize)
	if ids := duplicateIDs(batch); len(ids) > 0 {
		tables, err := presentRuntimeTables(ctx, access)
		if err != nil {
			return checkpoint, false, err
		}
		for _, table := range tables {
			if _, err := access.Execute(ctx, engine.StoreIDRuntimePersistent, table.remove,
				textArray(ids), target.DeploymentID); err != nil {
				return checkpoint, false, fmt.Errorf("delete duplicate users' rows from %s: %w", table.name, err)
			}
		}
	}
	if len(batch) > 0 {
		last := batch[len(batch)-1].original
		checkpoint = deleteDuplicateUserSessionsCheckpoint{DeploymentID: last.deploymentID, Key: last.userID}
	}
	return checkpoint, len(batch) < deleteDuplicateUserSessionsBatchSize, nil
}

func verifyDuplicateRuntimeStateDeleted(ctx context.Context, access engine.ReadAccess, deploymentID string) (
	engine.VerificationResult, error) {
	groups, err := deleteDuplicateUserSessionsGroups(ctx, access, deploymentID)
	if err != nil {
		return engine.VerificationResult{}, err
	}
	ids := duplicateIDs(groups)
	if len(ids) == 0 {
		return engine.VerificationResult{State: engine.VerificationTarget, Summary: "There are no duplicate users"},
			nil
	}
	tables, err := presentRuntimeTables(ctx, access)
	if err != nil {
		return engine.VerificationResult{}, err
	}
	remaining := int64(0)
	for _, table := range tables {
		rows, err := access.Query(ctx, engine.StoreIDRuntimePersistent, table.count, textArray(ids), deploymentID)
		if err != nil {
			return engine.VerificationResult{}, fmt.Errorf("count duplicate users' rows in %s: %w", table.name, err)
		}
		if len(rows) != 1 {
			return engine.VerificationResult{}, fmt.Errorf("count duplicate users' rows in %s: expected one row",
				table.name)
		}
		count, err := rows[0].Int64("row_count")
		if err != nil {
			return engine.VerificationResult{}, err
		}
		remaining += count
	}
	if remaining == 0 {
		return engine.VerificationResult{
			State: engine.VerificationTarget, Summary: "No session or runtime data of a duplicate user remains",
		}, nil
	}
	return engine.VerificationResult{State: engine.VerificationSource, Summary: fmt.Sprintf(
		"%d session and runtime rows of duplicate users remain", remaining)}, nil
}

// presentRuntimeTables returns the runtime tables to clean, leaving out optional tables the store lacks.
func presentRuntimeTables(ctx context.Context, access engine.ReadAccess) ([]duplicateRuntimeTable, error) {
	tables := make([]duplicateRuntimeTable, 0, len(duplicateRuntimeTables))
	for _, table := range duplicateRuntimeTables {
		exists, err := relationExists(ctx, access, engine.StoreIDRuntimePersistent, table.name)
		if err != nil {
			return nil, err
		}
		if !exists {
			if table.optional {
				continue
			}
			return nil, fmt.Errorf("table %s does not exist", table.name)
		}
		tables = append(tables, table)
	}
	return tables, nil
}

// deleteDuplicateUserSessionsCheckpoint is the durable position of this operation: the last deployment and key it
// committed.
type deleteDuplicateUserSessionsCheckpoint struct {
	DeploymentID string `json:"deploymentId,omitempty"`
	Key          string `json:"key,omitempty"`
	Processed    int64  `json:"processed,omitempty"`
}

// deleteDuplicateUserSessionsGroups reads the working table and pairs each original with its duplicates, ordered by
// deployment and original user ID.
func deleteDuplicateUserSessionsGroups(ctx context.Context, access engine.ReadAccess, deploymentID string) (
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

// deleteDuplicateUserSessionsNextGroups returns up to size groups after the checkpoint, which names the last original
// processed. The working table holds only duplicate groups, so it is read whole and paged in memory.
func deleteDuplicateUserSessionsNextGroups(groups []migrationGroup, checkpoint deleteDuplicateUserSessionsCheckpoint,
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
