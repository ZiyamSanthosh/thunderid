// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package operations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	dbmodel "github.com/thunder-id/thunderid/internal/system/database/model"
	"github.com/thunder-id/thunderid/internal/system/migration/engine"
)

const (
	mergeDuplicateLinkedAccountsOperationID engine.OperationID = "entitydb/" +
		"67_merge_duplicate_linked_accounts"
	mergeDuplicateLinkedAccountsRollbackID engine.OperationID = "entitydb/" +
		"67_merge_duplicate_linked_accounts_rollback"

	// mergeDuplicateLinkedAccountsBatchSize is the number of originals whose links are merged per batch.
	mergeDuplicateLinkedAccountsBatchSize = 100

	// mergedLinksCTE lists the distinct (original, IdP, subject) links of every person that has duplicates,
	// from the snapshot of each user's links in the working table. $1 limits it to the given originals, or to
	// every original when NULL, and $2 limits it to one deployment.
	mergedLinksCTE = `links AS (
			SELECT DISTINCT m.DEPLOYMENT_ID AS DEP, m.ORIGINAL_USER_ID AS OID, c.KEY AS IDP, s.KEY AS SUB
			FROM "USER_SHARE_MIGRATION" m
			CROSS JOIN LATERAL JSONB_EACH(m.LINKED_ACCOUNTS) c
			CROSS JOIN LATERAL JSONB_OBJECT_KEYS(c.VALUE) s(KEY)
			WHERE ($1::TEXT[] IS NULL OR m.ORIGINAL_USER_ID = ANY($1::TEXT[])) AND ($2 = '' OR m.DEPLOYMENT_ID = $2)
				AND EXISTS (SELECT 1 FROM "USER_SHARE_MIGRATION" d
					WHERE d.DEPLOYMENT_ID = m.DEPLOYMENT_ID AND d.ORIGINAL_USER_ID = m.ORIGINAL_USER_ID
						AND NOT d.IS_ORIGINAL)
		)`
)

var (
	// queryMergeLinkedAccounts replaces the original's linkedIds with the union of its own and its
	// duplicates' links, keyed by IdP and subject, so a subject held by several users is stored once. Other
	// system attributes are kept.
	queryMergeLinkedAccounts = dbmodel.DBQuery{
		ID: "MIG-USM-13-01",
		PostgresQuery: `WITH ` + mergedLinksCTE + `,
			per_idp AS (
				SELECT DEP, OID, IDP, JSONB_OBJECT_AGG(SUB, '{}'::JSONB) AS SUBS FROM links GROUP BY DEP, OID, IDP
			), merged AS (
				SELECT DEP, OID, JSONB_OBJECT_AGG(IDP, SUBS) AS LINKS FROM per_idp GROUP BY DEP, OID
			)
			UPDATE "ENTITY" e
			SET SYSTEM_ATTRIBUTES = JSONB_SET(COALESCE(e.SYSTEM_ATTRIBUTES, '{}'::JSONB), '{linkedIds}',
				merged.LINKS, TRUE)
			FROM merged
			WHERE e.ID = merged.OID AND e.DEPLOYMENT_ID = merged.DEP AND e.CATEGORY = 'user'
				AND (e.SYSTEM_ATTRIBUTES -> 'linkedIds') IS DISTINCT FROM merged.LINKS`,
	}
	// queryIndexLinkedAccounts adds the identifier row the entity store keeps for each linked subject. The
	// conflict target is omitted so that the statement works with any unique key on the table.
	queryIndexLinkedAccounts = dbmodel.DBQuery{
		ID: "MIG-USM-13-02",
		PostgresQuery: `WITH ` + mergedLinksCTE + `
			INSERT INTO "ENTITY_IDENTIFIER" (ENTITY_ID, NAME, VALUE, SOURCE, CREATED_AT, DEPLOYMENT_ID)
			SELECT OID, 'linkedIds.' || IDP, SUB, 'system', NOW(), DEP FROM links
			ON CONFLICT DO NOTHING`,
	}
	// queryLinkConflicts lists the originals linked, across their users, to more than one subject of one IdP.
	// A person has one subject per IdP, so users linked to different ones are not the same person.
	queryLinkConflicts = dbmodel.DBQuery{
		ID: "MIG-USM-13-03",
		PostgresQuery: `SELECT m.ORIGINAL_USER_ID AS ORIGINAL_USER_ID, c.KEY AS IDP
			FROM "USER_SHARE_MIGRATION" m
			CROSS JOIN LATERAL JSONB_EACH(m.LINKED_ACCOUNTS) c
			CROSS JOIN LATERAL JSONB_OBJECT_KEYS(c.VALUE) s(KEY)
			WHERE ($1 = '' OR m.DEPLOYMENT_ID = $1)
			GROUP BY m.DEPLOYMENT_ID, m.ORIGINAL_USER_ID, c.KEY
			HAVING COUNT(DISTINCT s.KEY) > 1
			ORDER BY 1, 2`,
	}
	// queryMissingLinks counts the merged links an original still lacks in its attributes or in the index.
	queryMissingLinks = dbmodel.DBQuery{
		ID: "MIG-USM-13-04",
		PostgresQuery: `WITH ` + mergedLinksCTE + `
			SELECT COUNT(*) AS links,
				COUNT(*) FILTER (WHERE NOT JSONB_EXISTS(COALESCE(e.SYSTEM_ATTRIBUTES -> 'linkedIds' -> l.IDP,
					'{}'::JSONB), l.SUB)) AS missing_in_attributes,
				COUNT(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM "ENTITY_IDENTIFIER" i
					WHERE i.ENTITY_ID = l.OID AND i.DEPLOYMENT_ID = l.DEP AND i.NAME = 'linkedIds.' || l.IDP
						AND i.VALUE = l.SUB)) AS missing_in_index
			FROM links l LEFT JOIN "ENTITY" e ON e.ID = l.OID AND e.DEPLOYMENT_ID = l.DEP AND e.CATEGORY = 'user'`,
	}
	// queryRestoreOriginalLinks puts back each original's own links, as the snapshot recorded them.
	queryRestoreOriginalLinks = dbmodel.DBQuery{
		ID: "MIG-USM-13-05",
		PostgresQuery: `UPDATE "ENTITY" e
			SET SYSTEM_ATTRIBUTES = CASE WHEN m.LINKED_ACCOUNTS = '{}'::JSONB
					THEN COALESCE(e.SYSTEM_ATTRIBUTES, '{}'::JSONB) - 'linkedIds'
					ELSE JSONB_SET(COALESCE(e.SYSTEM_ATTRIBUTES, '{}'::JSONB), '{linkedIds}', m.LINKED_ACCOUNTS, TRUE)
				END
			FROM "USER_SHARE_MIGRATION" m
			WHERE m.USER_ID = ANY($1::TEXT[]) AND m.IS_ORIGINAL AND ($2 = '' OR m.DEPLOYMENT_ID = $2)
				AND e.ID = m.USER_ID AND e.DEPLOYMENT_ID = m.DEPLOYMENT_ID AND e.CATEGORY = 'user'
				AND EXISTS (SELECT 1 FROM "USER_SHARE_MIGRATION" d
					WHERE d.DEPLOYMENT_ID = m.DEPLOYMENT_ID AND d.ORIGINAL_USER_ID = m.USER_ID AND NOT d.IS_ORIGINAL)
				AND (e.SYSTEM_ATTRIBUTES -> 'linkedIds')
					IS DISTINCT FROM NULLIF(m.LINKED_ACCOUNTS, '{}'::JSONB)`,
	}
	// queryRemoveMergedIdentifiers removes the identifier rows the merge added: the duplicates' links that the
	// original did not hold itself.
	queryRemoveMergedIdentifiers = dbmodel.DBQuery{
		ID: "MIG-USM-13-06",
		PostgresQuery: `DELETE FROM "ENTITY_IDENTIFIER" i
			USING (
				SELECT DISTINCT d.DEPLOYMENT_ID AS DEP, d.ORIGINAL_USER_ID AS OID, c.KEY AS IDP, s.KEY AS SUB
				FROM "USER_SHARE_MIGRATION" d
				CROSS JOIN LATERAL JSONB_EACH(d.LINKED_ACCOUNTS) c
				CROSS JOIN LATERAL JSONB_OBJECT_KEYS(c.VALUE) s(KEY)
				WHERE NOT d.IS_ORIGINAL AND d.ORIGINAL_USER_ID = ANY($1::TEXT[]) AND ($2 = '' OR d.DEPLOYMENT_ID = $2)
			) x
			WHERE i.ENTITY_ID = x.OID AND i.DEPLOYMENT_ID = x.DEP AND i.NAME = 'linkedIds.' || x.IDP
				AND i.VALUE = x.SUB
				AND NOT EXISTS (SELECT 1 FROM "USER_SHARE_MIGRATION" o
					WHERE o.USER_ID = x.OID AND o.DEPLOYMENT_ID = x.DEP
						AND JSONB_EXISTS(COALESCE(o.LINKED_ACCOUNTS -> x.IDP, '{}'::JSONB), x.SUB))`,
	}
	// queryMergeResidue counts, for the rollback, the originals whose links still differ from their own and the
	// merged identifier rows that remain.
	queryMergeResidue = dbmodel.DBQuery{
		ID: "MIG-USM-13-07",
		PostgresQuery: `SELECT
				(SELECT COUNT(*) FROM "USER_SHARE_MIGRATION" m
					INNER JOIN "ENTITY" e ON e.ID = m.USER_ID AND e.DEPLOYMENT_ID = m.DEPLOYMENT_ID
						AND e.CATEGORY = 'user'
					WHERE m.IS_ORIGINAL AND ($1 = '' OR m.DEPLOYMENT_ID = $1)
						AND EXISTS (SELECT 1 FROM "USER_SHARE_MIGRATION" d
							WHERE d.DEPLOYMENT_ID = m.DEPLOYMENT_ID AND d.ORIGINAL_USER_ID = m.USER_ID
								AND NOT d.IS_ORIGINAL)
						AND (e.SYSTEM_ATTRIBUTES -> 'linkedIds') IS DISTINCT FROM NULLIF(m.LINKED_ACCOUNTS,
							'{}'::JSONB)
				) AS wrong_links,
				(SELECT COUNT(*) FROM (
					SELECT DISTINCT d.DEPLOYMENT_ID AS DEP, d.ORIGINAL_USER_ID AS OID, c.KEY AS IDP, s.KEY AS SUB
					FROM "USER_SHARE_MIGRATION" d
					CROSS JOIN LATERAL JSONB_EACH(d.LINKED_ACCOUNTS) c
					CROSS JOIN LATERAL JSONB_OBJECT_KEYS(c.VALUE) s(KEY)
					WHERE NOT d.IS_ORIGINAL AND ($1 = '' OR d.DEPLOYMENT_ID = $1)
				) x INNER JOIN "ENTITY_IDENTIFIER" i ON i.ENTITY_ID = x.OID AND i.DEPLOYMENT_ID = x.DEP
					AND i.NAME = 'linkedIds.' || x.IDP AND i.VALUE = x.SUB
				WHERE NOT EXISTS (SELECT 1 FROM "USER_SHARE_MIGRATION" o
					WHERE o.USER_ID = x.OID AND o.DEPLOYMENT_ID = x.DEP
						AND JSONB_EXISTS(COALESCE(o.LINKED_ACCOUNTS -> x.IDP, '{}'::JSONB), x.SUB))
				) AS remaining_identifiers`,
	}
)

// NewMergeDuplicateLinkedAccountsOperation gives each original every federated subject its duplicates were
// linked to, so a sign-in through any of those subjects resolves to the original once the duplicates are gone.
// The links are taken from the working table and written with set-based statements: SYSTEM_ATTRIBUTES.linkedIds
// on the original, and one ENTITY_IDENTIFIER row per linked subject, as the entity store does.
func NewMergeDuplicateLinkedAccountsOperation() engine.Operation {
	return &mergeDuplicateLinkedAccountsOperation{}
}

type mergeDuplicateLinkedAccountsOperation struct{}

func (*mergeDuplicateLinkedAccountsOperation) Definition() engine.OperationDefinition {
	return engine.OperationDefinition{
		ID:               mergeDuplicateLinkedAccountsOperationID,
		Description:      "Link each original user to the federated subjects of its duplicates",
		StoreID:          engine.StoreIDEntityDB,
		Kind:             engine.OperationKindDataChange,
		InterruptionMode: engine.InterruptionModeResumable,
	}
}

func (*mergeDuplicateLinkedAccountsOperation) ResolveTargets(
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

func (*mergeDuplicateLinkedAccountsOperation) CheckReadiness(
	ctx context.Context,
	access engine.ReadAccess,
	_ engine.PlanContext,
) (engine.ReadinessResult, error) {
	return readinessAfterMigrationTable(
		snapshotDuplicateUsersOperationID, verifyDuplicateLinksMerged)(ctx, access)
}

func (*mergeDuplicateLinkedAccountsOperation) PreVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyDuplicateLinksMerged(ctx, access, target.DeploymentID)
}

func (*mergeDuplicateLinkedAccountsOperation) ExecuteBatch(
	ctx context.Context,
	execution engine.OperationExecution,
	checkpointData json.RawMessage,
) (engine.ResumableBatchResult, error) {
	checkpoint := mergeDuplicateLinkedAccountsCheckpoint{}
	if len(checkpointData) > 0 {
		if err := json.Unmarshal(checkpointData, &checkpoint); err != nil {
			return engine.ResumableBatchResult{}, fmt.Errorf(
				"decode %s checkpoint: %w", mergeDuplicateLinkedAccountsOperationID, err)
		}
	}
	next, completed, err := mergeDuplicateLinkedAccountsBatch(ctx, execution.Access(), execution.Target(), checkpoint)
	if err != nil {
		return engine.ResumableBatchResult{}, err
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return engine.ResumableBatchResult{}, fmt.Errorf(
			"encode %s checkpoint: %w", mergeDuplicateLinkedAccountsOperationID, err)
	}
	return engine.ResumableBatchResult{CheckpointData: encoded, Completed: completed}, nil
}

func (*mergeDuplicateLinkedAccountsOperation) PostVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyDuplicateLinksMerged(ctx, access, target.DeploymentID)
}

// NewRollbackMergeDuplicateLinkedAccountsOperation returns the rollback of the matching forward operation.
func NewRollbackMergeDuplicateLinkedAccountsOperation() engine.RollbackOperation {
	return &rollbackMergeDuplicateLinkedAccountsOperation{}
}

type rollbackMergeDuplicateLinkedAccountsOperation struct{}

func (*rollbackMergeDuplicateLinkedAccountsOperation) Definition() engine.OperationDefinition {
	return engine.OperationDefinition{
		ID:               mergeDuplicateLinkedAccountsRollbackID,
		Description:      "Restore each original user's own federated subject links",
		StoreID:          engine.StoreIDEntityDB,
		Kind:             engine.OperationKindDataChange,
		InterruptionMode: engine.InterruptionModeResumable,
	}
}

func (*rollbackMergeDuplicateLinkedAccountsOperation) ResolveTargets(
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

func (*rollbackMergeDuplicateLinkedAccountsOperation) CheckReadiness(
	ctx context.Context,
	access engine.ReadAccess,
	_ engine.PlanContext,
) (engine.ReadinessResult, error) {
	return readinessFromVerification(ctx, access, verifyOriginalLinksRestored)
}

func (*rollbackMergeDuplicateLinkedAccountsOperation) PreVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyOriginalLinksRestored(ctx, access, target.DeploymentID)
}

func (*rollbackMergeDuplicateLinkedAccountsOperation) ExecuteBatch(
	ctx context.Context,
	execution engine.OperationExecution,
	checkpointData json.RawMessage,
) (engine.ResumableBatchResult, error) {
	checkpoint := mergeDuplicateLinkedAccountsCheckpoint{}
	if len(checkpointData) > 0 {
		if err := json.Unmarshal(checkpointData, &checkpoint); err != nil {
			return engine.ResumableBatchResult{}, fmt.Errorf(
				"decode %s checkpoint: %w", mergeDuplicateLinkedAccountsRollbackID, err)
		}
	}
	next, completed, err := restoreOriginalLinksBatch(ctx, execution.Access(), execution.Target(), checkpoint)
	if err != nil {
		return engine.ResumableBatchResult{}, err
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return engine.ResumableBatchResult{}, fmt.Errorf(
			"encode %s checkpoint: %w", mergeDuplicateLinkedAccountsRollbackID, err)
	}
	return engine.ResumableBatchResult{CheckpointData: encoded, Completed: completed}, nil
}

func (*rollbackMergeDuplicateLinkedAccountsOperation) PostVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	return verifyOriginalLinksRestored(ctx, access, target.DeploymentID)
}

func (*rollbackMergeDuplicateLinkedAccountsOperation) ForwardOperationID() engine.OperationID {
	return mergeDuplicateLinkedAccountsOperationID
}

func mergeDuplicateLinkedAccountsBatch(
	ctx context.Context,
	access engine.ExecutionAccess,
	target engine.ExecutionTarget,
	checkpoint mergeDuplicateLinkedAccountsCheckpoint,
) (mergeDuplicateLinkedAccountsCheckpoint, bool, error) {
	return mergeDuplicateLinkedAccountsGroupBatchWithIDs(ctx, access, target, checkpoint,
		mergeDuplicateLinkedAccountsBatchSize,
		func(originalIDs []string) error {
			conflicts, err := readLinkConflicts(ctx, access, target.DeploymentID)
			if err != nil {
				return err
			}
			if conflicts != "" {
				return errors.New(conflicts)
			}
			ids := textArray(originalIDs)
			if _, err := access.Execute(ctx, engine.StoreIDEntityDB, queryMergeLinkedAccounts,
				ids, target.DeploymentID); err != nil {
				return fmt.Errorf("merge the linked accounts of duplicate users: %w", err)
			}
			if _, err := access.Execute(ctx, engine.StoreIDEntityDB, queryIndexLinkedAccounts,
				ids, target.DeploymentID); err != nil {
				return fmt.Errorf("index the merged linked accounts: %w", err)
			}
			return nil
		})
}

func restoreOriginalLinksBatch(
	ctx context.Context,
	access engine.ExecutionAccess,
	target engine.ExecutionTarget,
	checkpoint mergeDuplicateLinkedAccountsCheckpoint,
) (mergeDuplicateLinkedAccountsCheckpoint, bool, error) {
	return mergeDuplicateLinkedAccountsGroupBatchWithIDs(ctx, access, target, checkpoint,
		mergeDuplicateLinkedAccountsBatchSize,
		func(originalIDs []string) error {
			ids := textArray(originalIDs)
			if _, err := access.Execute(ctx, engine.StoreIDEntityDB, queryRestoreOriginalLinks,
				ids, target.DeploymentID); err != nil {
				return fmt.Errorf("restore the linked accounts of original users: %w", err)
			}
			if _, err := access.Execute(ctx, engine.StoreIDEntityDB, queryRemoveMergedIdentifiers,
				ids, target.DeploymentID); err != nil {
				return fmt.Errorf("remove the merged linked account identifiers: %w", err)
			}
			return nil
		})
}

// readLinkConflicts describes the originals whose users are linked to different subjects of one IdP, or
// returns an empty string.
func readLinkConflicts(ctx context.Context, access engine.ReadAccess, deploymentID string) (string, error) {
	rows, err := access.Query(ctx, engine.StoreIDEntityDB, queryLinkConflicts, deploymentID)
	if err != nil {
		return "", fmt.Errorf("check linked accounts: %w", err)
	}
	findings := make([]string, 0, len(rows))
	for _, row := range rows {
		originalID, originalErr := row.String("original_user_id")
		idp, idpErr := row.String("idp")
		if err := errors.Join(originalErr, idpErr); err != nil {
			return "", fmt.Errorf("read linked account conflict: %w", err)
		}
		findings = append(findings, fmt.Sprintf(
			"User %q and its duplicates are linked to different subjects of connection %q", originalID, idp))
	}
	return strings.Join(findings, "; "), nil
}

// verifyDuplicateLinksMerged is at target when every original that has duplicates holds, and indexes, the
// links of all its users. Links are keyed by connection and subject, so a subject held by several users is
// stored once. It is invalid when users of one email are linked to different subjects of one connection.
func verifyDuplicateLinksMerged(ctx context.Context, access engine.ReadAccess, deploymentID string) (
	engine.VerificationResult, error) {
	conflicts, err := readLinkConflicts(ctx, access, deploymentID)
	if err != nil {
		return engine.VerificationResult{}, err
	}
	if conflicts != "" {
		return invalidVerification("conflicting_linked_accounts", conflicts), nil
	}
	links, inAttributes, inIndex, err := countMissingLinks(ctx, access, nil, deploymentID)
	if err != nil {
		return engine.VerificationResult{}, err
	}
	if inAttributes == 0 && inIndex == 0 {
		return engine.VerificationResult{State: engine.VerificationTarget, Summary: fmt.Sprintf(
			"All %d merged links are held and indexed by their original users", links)}, nil
	}
	return engine.VerificationResult{State: engine.VerificationSource, Summary: fmt.Sprintf(
		"%d merged links are missing in attributes and %d in the index", inAttributes, inIndex)}, nil
}

// countMissingLinks counts the merged links of the given originals, or of every original when ids is nil.
func countMissingLinks(ctx context.Context, access engine.ReadAccess, originalIDs []string, deploymentID string) (
	int64, int64, int64, error) {
	var ids interface{}
	if originalIDs != nil {
		ids = textArray(originalIDs)
	}
	rows, err := access.Query(ctx, engine.StoreIDEntityDB, queryMissingLinks, ids, deploymentID)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("count merged links: %w", err)
	}
	if len(rows) != 1 {
		return 0, 0, 0, fmt.Errorf("count merged links: expected one row, found %d", len(rows))
	}
	links, linksErr := rows[0].Int64("links")
	inAttributes, attributesErr := rows[0].Int64("missing_in_attributes")
	inIndex, indexErr := rows[0].Int64("missing_in_index")
	if err := errors.Join(linksErr, attributesErr, indexErr); err != nil {
		return 0, 0, 0, err
	}
	return links, inAttributes, inIndex, nil
}

// verifyOriginalLinksRestored is at target when every original holds exactly its own links again and no
// identifier added by the merge remains.
func verifyOriginalLinksRestored(ctx context.Context, access engine.ReadAccess, deploymentID string) (
	engine.VerificationResult, error) {
	rows, err := access.Query(ctx, engine.StoreIDEntityDB, queryMergeResidue, deploymentID)
	if err != nil {
		return engine.VerificationResult{}, fmt.Errorf("count merged links left by the merge: %w", err)
	}
	if len(rows) != 1 {
		return engine.VerificationResult{}, fmt.Errorf("count merged links left by the merge: expected one row")
	}
	wrongLinks, wrongErr := rows[0].Int64("wrong_links")
	remaining, remainingErr := rows[0].Int64("remaining_identifiers")
	if err := errors.Join(wrongErr, remainingErr); err != nil {
		return engine.VerificationResult{}, err
	}
	if wrongLinks == 0 && remaining == 0 {
		return engine.VerificationResult{State: engine.VerificationTarget,
			Summary: "All original users hold only their own links"}, nil
	}
	return engine.VerificationResult{State: engine.VerificationSource, Summary: fmt.Sprintf(
		"%d original users still hold merged links and %d merged identifiers remain", wrongLinks, remaining)}, nil
}

// mergeDuplicateLinkedAccountsCheckpoint is the durable position of this operation: the last deployment and key it
// committed.
type mergeDuplicateLinkedAccountsCheckpoint struct {
	DeploymentID string `json:"deploymentId,omitempty"`
	Key          string `json:"key,omitempty"`
	Processed    int64  `json:"processed,omitempty"`
}

// mergeDuplicateLinkedAccountsGroups reads the working table and pairs each original with its duplicates, ordered by
// deployment and original user ID.
func mergeDuplicateLinkedAccountsGroups(ctx context.Context, access engine.ReadAccess, deploymentID string) (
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

// mergeDuplicateLinkedAccountsNextGroups returns up to size groups after the checkpoint, which names the last
// original
// processed. The working table holds only duplicate groups, so it is read whole and paged in memory.
func mergeDuplicateLinkedAccountsNextGroups(groups []migrationGroup,
	checkpoint mergeDuplicateLinkedAccountsCheckpoint, size int) []migrationGroup {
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

// mergeDuplicateLinkedAccountsGroupBatchWithIDs runs one batch of groups after the checkpoint with a single call
// that receives the IDs of
// the batch's originals, and advances the checkpoint past the last group. It is for operations that change
// the database with one set-based statement joined to the working table.
//
//nolint:unparam // each operation passes its own batch size constant, which may differ in future
func mergeDuplicateLinkedAccountsGroupBatchWithIDs(
	ctx context.Context,
	access engine.ExecutionAccess,
	target engine.ExecutionTarget,
	checkpoint mergeDuplicateLinkedAccountsCheckpoint,
	size int,
	apply func(originalIDs []string) error,
) (mergeDuplicateLinkedAccountsCheckpoint, bool, error) {
	groups, err := mergeDuplicateLinkedAccountsGroups(ctx, access, target.DeploymentID)
	if err != nil {
		return checkpoint, false, err
	}
	batch := mergeDuplicateLinkedAccountsNextGroups(groups, checkpoint, size)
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
	return mergeDuplicateLinkedAccountsCheckpoint{DeploymentID: last.deploymentID, Key: last.userID},
		len(batch) < size, nil
}
