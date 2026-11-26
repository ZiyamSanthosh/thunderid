// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package operations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	dbmodel "github.com/thunder-id/thunderid/internal/system/database/model"
	"github.com/thunder-id/thunderid/internal/system/migration/engine"
)

const migrateFlowEntityTypeReferencesOperationID engine.OperationID = "configdb/" +
	"45_migrate_flow_entity_type_references"

var (
	queryFlowEntityTypeReferences = dbmodel.DBQuery{
		ID: "MIG-CFG_MGT-33",
		PostgresQuery: `SELECT FLOW_ID AS ID, VERSION, NODES, DEPLOYMENT_ID FROM "FLOW_VERSION"
			WHERE ($1 = '' OR DEPLOYMENT_ID = $1)
			ORDER BY DEPLOYMENT_ID, FLOW_ID, VERSION`,
	}
	queryFlowEntityTypeReferenceBatch = dbmodel.DBQuery{
		ID: "MIG-CFG_MGT-34",
		PostgresQuery: `SELECT FLOW_ID AS ID, VERSION, NODES, DEPLOYMENT_ID FROM "FLOW_VERSION"
			WHERE ($4 = '' OR DEPLOYMENT_ID = $4)
			AND (DEPLOYMENT_ID > $1
				OR (DEPLOYMENT_ID = $1 AND FLOW_ID > $2)
				OR (DEPLOYMENT_ID = $1 AND FLOW_ID = $2 AND VERSION > $3))
			ORDER BY DEPLOYMENT_ID, FLOW_ID, VERSION LIMIT 100`,
	}
	queryUpdateFlowEntityTypeReferences = dbmodel.DBQuery{
		ID: "MIG-CFG_MGT-35",
		PostgresQuery: `UPDATE "FLOW_VERSION" SET NODES = $1
			WHERE FLOW_ID = $2 AND VERSION = $3 AND NODES = $4 AND DEPLOYMENT_ID = $5`,
	}
)

// NewMigrateFlowEntityTypeReferencesOperation returns the operation of that name.
func NewMigrateFlowEntityTypeReferencesOperation(declared *declarativeEntityTypeSource) engine.Operation {
	return &migrateFlowEntityTypeReferencesOperation{
		id:          migrateFlowEntityTypeReferencesOperationID,
		description: "Replace entity type names with handles in every flow version",
		direction:   entityTypeReferenceForward,
		declared:    declared,
	}
}

// NewRollbackFlowEntityTypeReferencesOperation returns the rollback of the matching forward operation.
func NewRollbackFlowEntityTypeReferencesOperation(
	declared *declarativeEntityTypeSource,
) engine.RollbackOperation {
	return &rollbackFlowEntityTypeReferencesOperation{
		migrateFlowEntityTypeReferencesOperation: &migrateFlowEntityTypeReferencesOperation{
			id:          "configdb/45_migrate_flow_entity_type_references_rollback",
			description: "Restore entity type names in every flow version",
			direction:   entityTypeReferenceRollback,
			declared:    declared,
		},
	}
}

type migrateFlowEntityTypeReferencesOperation struct {
	id          engine.OperationID
	description string
	direction   entityTypeReferenceDirection
	declared    *declarativeEntityTypeSource
}

type rollbackFlowEntityTypeReferencesOperation struct {
	*migrateFlowEntityTypeReferencesOperation
}

func (*rollbackFlowEntityTypeReferencesOperation) ForwardOperationID() engine.OperationID {
	return migrateFlowEntityTypeReferencesOperationID
}

func (o *migrateFlowEntityTypeReferencesOperation) Definition() engine.OperationDefinition {
	return engine.OperationDefinition{
		ID:               o.id,
		Description:      o.description,
		StoreID:          engine.StoreIDConfigDB,
		Kind:             engine.OperationKindDataChange,
		InterruptionMode: engine.InterruptionModeResumable,
	}
}

func (*migrateFlowEntityTypeReferencesOperation) ResolveTargets(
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

func (o *migrateFlowEntityTypeReferencesOperation) CheckReadiness(
	ctx context.Context,
	access engine.ReadAccess,
	_ engine.PlanContext,
) (engine.ReadinessResult, error) {
	columns, err := inspectEntityTypeMigrationColumns(ctx, access)
	if err != nil {
		return engine.ReadinessResult{}, err
	}
	handle, exists := columns["HANDLE"]
	if !exists {
		return engine.ReadinessResult{
			State:         engine.ReadinessDeferred,
			Summary:       "Entity-type reference migration depends on the entity-type handle column",
			DeferredUntil: []engine.OperationID{addEntityTypeHandleOperationID},
		}, nil
	}
	if !matchesEntityTypeColumn(handle, "YES") && !matchesEntityTypeColumn(handle, "NO") {
		return engine.ReadinessResult{
			State:   engine.ReadinessBlocked,
			Summary: "The entity-type handle column has an unexpected definition",
			Findings: []engine.Finding{{
				Code:        "unexpected_flow_entity_type_references",
				Message:     "The entity-type handle column has an unexpected definition",
				Remediation: "Reconcile the ENTITY_TYPES.HANDLE column before retrying",
			}},
		}, nil
	}
	mapping, complete, err := o.readMapping(ctx, access, "")
	if err != nil {
		var ambiguity *ambiguousEntityTypeReferenceError
		if errors.As(err, &ambiguity) {
			return engine.ReadinessResult{
				State:   engine.ReadinessBlocked,
				Summary: ambiguity.Error(),
				Findings: []engine.Finding{{
					Code:        "unexpected_flow_entity_type_references",
					Message:     ambiguity.Error(),
					Remediation: "Rename the conflicting entity type before retrying",
				}},
			}, nil
		}
		return engine.ReadinessResult{}, err
	}
	if !complete {
		return engine.ReadinessResult{
			State:         engine.ReadinessDeferred,
			Summary:       "Entity-type reference migration depends on the completed handle backfill",
			DeferredUntil: []engine.OperationID{backfillEntityTypeHandleOperationID},
		}, nil
	}
	verification, err := o.verify(ctx, access, engine.ExecutionTarget{}, mapping)
	if err != nil {
		return engine.ReadinessResult{}, err
	}
	if verification.State == engine.VerificationInvalid {
		return engine.ReadinessResult{
			State:    engine.ReadinessBlocked,
			Summary:  verification.Summary,
			Findings: verification.Findings,
		}, nil
	}
	return engine.ReadinessResult{
		State:   engine.ReadinessReady,
		Summary: "Entity-type references are ready to be migrated",
	}, nil
}

func (o *migrateFlowEntityTypeReferencesOperation) PreVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	mapping, complete, err := o.readMapping(ctx, access, target.DeploymentID)
	if err != nil {
		return engine.VerificationResult{}, err
	}
	if !complete {
		return o.invalidVerification("Entity-type handles have not been completely backfilled"), nil
	}
	return o.verify(ctx, access, target, mapping)
}

func (o *migrateFlowEntityTypeReferencesOperation) ExecuteBatch(
	ctx context.Context,
	execution engine.OperationExecution,
	checkpointData json.RawMessage,
) (engine.ResumableBatchResult, error) {
	checkpoint := migrateFlowEntityTypeReferencesCursor{}
	if len(checkpointData) > 0 {
		if err := json.Unmarshal(checkpointData, &checkpoint); err != nil {
			return engine.ResumableBatchResult{}, fmt.Errorf("decode entity-type reference checkpoint: %w", err)
		}
	}
	mapping, complete, err := o.readMapping(
		ctx, execution.Access(), execution.Target().DeploymentID)
	if err != nil {
		return engine.ResumableBatchResult{}, err
	}
	if !complete {
		return engine.ResumableBatchResult{}, fmt.Errorf("entity-type handles have not been completely backfilled")
	}
	rows, err := execution.Access().Query(ctx, engine.StoreIDConfigDB, queryFlowEntityTypeReferenceBatch,
		o.batchArgs(checkpoint, execution.Target())...)
	if err != nil {
		return engine.ResumableBatchResult{}, fmt.Errorf("read entity-type reference batch: %w", err)
	}
	if len(rows) == 0 {
		return o.batchResult(checkpoint, true)
	}

	for _, row := range rows {
		cursor, err := o.cursor(row)
		if err != nil {
			return engine.ResumableBatchResult{}, err
		}
		payload, err := readEntityTypeReferencePayload(row, "nodes", false)
		if err != nil {
			return engine.ResumableBatchResult{}, err
		}
		updated, changed, err := o.transform(
			payload, cursor.DeploymentID, row, mapping, o.direction)
		if err != nil {
			return engine.ResumableBatchResult{}, err
		}
		if changed {
			args, err := o.updateArgs(updated, payload, row)
			if err != nil {
				return engine.ResumableBatchResult{}, err
			}
			affected, err := execution.Access().Execute(
				ctx, engine.StoreIDConfigDB, queryUpdateFlowEntityTypeReferences, args...)
			if err != nil {
				return engine.ResumableBatchResult{}, fmt.Errorf("update entity-type references: %w", err)
			}
			if affected != 1 {
				return engine.ResumableBatchResult{}, fmt.Errorf(
					"update entity-type references: source value changed concurrently for deployment %q and ID %q",
					cursor.DeploymentID, cursor.ID)
			}
		}
		checkpoint = cursor
	}
	return o.batchResult(checkpoint, len(rows) < migrateFlowEntityTypeReferencesBatchSize)
}

func (o *migrateFlowEntityTypeReferencesOperation) PostVerify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
) (engine.VerificationResult, error) {
	mapping, complete, err := o.readMapping(ctx, access, target.DeploymentID)
	if err != nil {
		return engine.VerificationResult{}, err
	}
	if !complete {
		return o.invalidVerification("Entity-type handles have not been completely backfilled"), nil
	}
	return o.verifyTarget(ctx, access, target, mapping)
}

func (o *migrateFlowEntityTypeReferencesOperation) verifyTarget(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
	mapping entityTypeReferenceMapping,
) (engine.VerificationResult, error) {
	rows, err := access.Query(ctx, engine.StoreIDConfigDB, queryFlowEntityTypeReferences, target.DeploymentID)
	if err != nil {
		return engine.VerificationResult{}, fmt.Errorf("inspect entity-type references: %w", err)
	}
	validationDirection := entityTypeReferenceRollback
	if o.direction == entityTypeReferenceRollback {
		validationDirection = entityTypeReferenceForward
	}
	for _, row := range rows {
		cursor, err := o.cursor(row)
		if err != nil {
			return engine.VerificationResult{}, err
		}
		payload, err := readEntityTypeReferencePayload(row, "nodes", false)
		if err != nil {
			return o.invalidVerification(err.Error()), nil
		}
		if _, _, err := o.transform(
			payload, cursor.DeploymentID, row, mapping, validationDirection); err != nil {
			return o.invalidVerification(err.Error()), nil
		}
	}
	return engine.VerificationResult{
		State: engine.VerificationTarget, Summary: o.targetSummary(),
	}, nil
}

func (o *migrateFlowEntityTypeReferencesOperation) verify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
	mapping entityTypeReferenceMapping,
) (engine.VerificationResult, error) {
	rows, err := access.Query(ctx, engine.StoreIDConfigDB, queryFlowEntityTypeReferences, target.DeploymentID)
	if err != nil {
		return engine.VerificationResult{}, fmt.Errorf("inspect entity-type references: %w", err)
	}
	needsMigration := false
	for _, row := range rows {
		cursor, err := o.cursor(row)
		if err != nil {
			return engine.VerificationResult{}, err
		}
		payload, err := readEntityTypeReferencePayload(row, "nodes", false)
		if err != nil {
			return o.invalidVerification(err.Error()), nil
		}
		_, changed, err := o.transform(payload, cursor.DeploymentID, row, mapping, o.direction)
		if err != nil {
			return o.invalidVerification(err.Error()), nil
		}
		needsMigration = needsMigration || changed
	}
	if needsMigration {
		return engine.VerificationResult{
			State: engine.VerificationSource, Summary: o.sourceSummary(),
		}, nil
	}
	return engine.VerificationResult{
		State: engine.VerificationTarget, Summary: o.targetSummary(),
	}, nil
}

func (o *migrateFlowEntityTypeReferencesOperation) invalidVerification(
	summary string,
) engine.VerificationResult {
	return engine.VerificationResult{
		State:   engine.VerificationInvalid,
		Summary: summary,
		Findings: []engine.Finding{{
			Code:        "unexpected_flow_entity_type_references",
			Message:     summary,
			Remediation: "Reconcile the entity-type mapping and stored references before retrying",
		}},
	}
}

// readMapping reads the entity type mapping from the database and adds the declarative entity types.
func (o *migrateFlowEntityTypeReferencesOperation) readMapping(
	ctx context.Context,
	access engine.ReadAccess,
	deploymentID string,
) (entityTypeReferenceMapping, bool, error) {
	mapping, complete, err := readEntityTypeReferenceMapping(ctx, access, deploymentID)
	if err != nil {
		return entityTypeReferenceMapping{}, false, err
	}
	declared, err := o.declared.list(ctx)
	if err != nil {
		return entityTypeReferenceMapping{}, false, fmt.Errorf("read declarative entity types: %w", err)
	}
	mapping.addDeclared(declared)
	if err := mapping.validateUnambiguous(); err != nil {
		return entityTypeReferenceMapping{}, false, err
	}
	return mapping, complete, nil
}

func (o *migrateFlowEntityTypeReferencesOperation) targetSummary() string {
	if o.direction == entityTypeReferenceRollback {
		return "Some flow versions still use entity-type names"
	}
	return "Every flow version uses entity-type handles"
}

func (o *migrateFlowEntityTypeReferencesOperation) sourceSummary() string {
	if o.direction == entityTypeReferenceRollback {
		return "Every flow version uses entity-type handles"
	}
	return "Some flow versions still use entity-type names"
}

func (*migrateFlowEntityTypeReferencesOperation) updateArgs(
	updated string,
	original string,
	row engine.QueryRow,
) ([]interface{}, error) {
	id, err := row.String("id")
	if err != nil {
		return nil, err
	}
	version, err := row.Int64("version")
	if err != nil {
		return nil, err
	}
	deploymentID, err := row.String("deployment_id")
	if err != nil {
		return nil, err
	}
	return []interface{}{updated, id, version, original, deploymentID}, nil
}

func (o *migrateFlowEntityTypeReferencesOperation) transform(
	payload string,
	deploymentID string,
	_ engine.QueryRow,
	mapping entityTypeReferenceMapping,
	direction entityTypeReferenceDirection,
) (string, bool, error) {
	return transformFlowEntityTypeReferences(payload, deploymentID, o.translator(mapping), direction)
}

const migrateFlowEntityTypeReferencesBatchSize = 100

type migrateFlowEntityTypeReferencesCursor struct {
	DeploymentID string `json:"deploymentID"`
	ID           string `json:"id"`
	Version      int64  `json:"version,omitempty"`
}

func (*migrateFlowEntityTypeReferencesOperation) batchResult(
	checkpoint migrateFlowEntityTypeReferencesCursor,
	completed bool,
) (engine.ResumableBatchResult, error) {
	checkpointData, err := json.Marshal(checkpoint)
	if err != nil {
		return engine.ResumableBatchResult{}, fmt.Errorf("encode entity-type reference checkpoint: %w", err)
	}
	return engine.ResumableBatchResult{CheckpointData: checkpointData, Completed: completed}, nil
}

func (*migrateFlowEntityTypeReferencesOperation) batchArgs(
	checkpoint migrateFlowEntityTypeReferencesCursor,
	target engine.ExecutionTarget,
) []interface{} {
	return []interface{}{checkpoint.DeploymentID, checkpoint.ID, checkpoint.Version, target.DeploymentID}
}

func (*migrateFlowEntityTypeReferencesOperation) cursor(
	row engine.QueryRow,
) (migrateFlowEntityTypeReferencesCursor, error) {
	deploymentID, err := row.String("deployment_id")
	if err != nil {
		return migrateFlowEntityTypeReferencesCursor{}, err
	}
	id, err := row.String("id")
	if err != nil {
		return migrateFlowEntityTypeReferencesCursor{}, err
	}
	version, err := row.Int64("version")
	if err != nil {
		return migrateFlowEntityTypeReferencesCursor{}, err
	}
	return migrateFlowEntityTypeReferencesCursor{DeploymentID: deploymentID, ID: id, Version: version}, nil
}

func (o *migrateFlowEntityTypeReferencesOperation) translator(mapping entityTypeReferenceMapping) entityTypeTranslator {
	return func(
		deploymentID string,
		category string,
		value string,
		direction entityTypeReferenceDirection,
	) (string, bool, error) {
		return o.translate(mapping, deploymentID, category, value, direction)
	}
}

func (*migrateFlowEntityTypeReferencesOperation) translate(
	m entityTypeReferenceMapping,
	deploymentID string,
	category string,
	value string,
	direction entityTypeReferenceDirection,
) (string, bool, error) {
	keyPrefix := deploymentID + "\x00" + category + "\x00"
	declaredPrefix := category + "\x00"
	// Forward maps a type name to its handle, rollback maps a handle back to its name.
	stored, storedOpposite := m.byName, m.byHandle
	declared, declaredOpposite := m.declaredByName, m.declaredByHandle
	if direction != entityTypeReferenceForward {
		stored, storedOpposite = m.byHandle, m.byName
		declared, declaredOpposite = m.declaredByHandle, m.declaredByName
	}
	storedTranslated, inStored := stored[keyPrefix+value]
	declaredTranslated, inDeclared := declared[declaredPrefix+value]
	if inStored && inDeclared && storedTranslated != declaredTranslated {
		return "", false, fmt.Errorf(
			"entity-type reference %q is defined differently in deployment %q (%q) and in declarative "+
				"resources (%q) for category %q",
			value, deploymentID, storedTranslated, declaredTranslated, category)
	}
	if inStored {
		return storedTranslated, storedTranslated != value, nil
	}
	if _, exists := storedOpposite[keyPrefix+value]; exists {
		return value, false, nil
	}
	if inDeclared {
		return declaredTranslated, declaredTranslated != value, nil
	}
	if _, exists := declaredOpposite[declaredPrefix+value]; exists {
		return value, false, nil
	}
	return "", false, fmt.Errorf(
		"entity-type reference %q has no %s mapping in deployment %q for category %q",
		value, direction, deploymentID, category)
}
