// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

//nolint:dupl // Mirrors the sibling reference operation; only the column it rewrites differs.
package operations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	dbmodel "github.com/thunder-id/thunderid/internal/system/database/model"
	"github.com/thunder-id/thunderid/internal/system/migration/engine"
)

const migrateInboundClientEntityTypeReferencesOperationID engine.OperationID = "configdb/" +
	"43_migrate_inbound_client_entity_type_references"

var (
	queryInboundClientEntityTypeReferences = dbmodel.DBQuery{
		ID: "MIG-CFG_MGT-24",
		PostgresQuery: `SELECT ENTITY_ID AS ID, PROPERTIES, DEPLOYMENT_ID FROM "INBOUND_CLIENT"
			WHERE ($1 = '' OR DEPLOYMENT_ID = $1)
			ORDER BY DEPLOYMENT_ID, ENTITY_ID`,
	}
	queryInboundClientEntityTypeReferenceBatch = dbmodel.DBQuery{
		ID: "MIG-CFG_MGT-25",
		PostgresQuery: `SELECT ENTITY_ID AS ID, PROPERTIES, DEPLOYMENT_ID FROM "INBOUND_CLIENT"
			WHERE ($3 = '' OR DEPLOYMENT_ID = $3)
			AND (DEPLOYMENT_ID > $1 OR (DEPLOYMENT_ID = $1 AND ENTITY_ID > $2))
			ORDER BY DEPLOYMENT_ID, ENTITY_ID LIMIT 100`,
	}
	queryUpdateInboundClientEntityTypeReferences = dbmodel.DBQuery{
		ID: "MIG-CFG_MGT-26",
		PostgresQuery: `UPDATE "INBOUND_CLIENT" SET PROPERTIES = $1
			WHERE ENTITY_ID = $2 AND PROPERTIES = $3 AND DEPLOYMENT_ID = $4`,
	}
)

// NewMigrateInboundClientEntityTypeReferencesOperation returns the operation of that name.
func NewMigrateInboundClientEntityTypeReferencesOperation(declared *declarativeEntityTypeSource) engine.Operation {
	return &migrateInboundClientEntityTypeReferencesOperation{
		id:          migrateInboundClientEntityTypeReferencesOperationID,
		description: "Replace entity type names with handles in inbound client configuration",
		direction:   entityTypeReferenceForward,
		declared:    declared,
	}
}

// NewRollbackInboundClientEntityTypeReferencesOperation returns the rollback of the matching forward operation.
func NewRollbackInboundClientEntityTypeReferencesOperation(
	declared *declarativeEntityTypeSource,
) engine.RollbackOperation {
	return &rollbackInboundClientEntityTypeReferencesOperation{
		migrateInboundClientEntityTypeReferencesOperation: &migrateInboundClientEntityTypeReferencesOperation{
			id:          "configdb/43_migrate_inbound_client_entity_type_references_rollback",
			description: "Restore entity type names in inbound client configuration",
			direction:   entityTypeReferenceRollback,
			declared:    declared,
		},
	}
}

type migrateInboundClientEntityTypeReferencesOperation struct {
	id          engine.OperationID
	description string
	direction   entityTypeReferenceDirection
	declared    *declarativeEntityTypeSource
}

type rollbackInboundClientEntityTypeReferencesOperation struct {
	*migrateInboundClientEntityTypeReferencesOperation
}

func (*rollbackInboundClientEntityTypeReferencesOperation) ForwardOperationID() engine.OperationID {
	return migrateInboundClientEntityTypeReferencesOperationID
}

func (o *migrateInboundClientEntityTypeReferencesOperation) Definition() engine.OperationDefinition {
	return engine.OperationDefinition{
		ID:               o.id,
		Description:      o.description,
		StoreID:          engine.StoreIDConfigDB,
		Kind:             engine.OperationKindDataChange,
		InterruptionMode: engine.InterruptionModeResumable,
	}
}

func (*migrateInboundClientEntityTypeReferencesOperation) ResolveTargets(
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

func (o *migrateInboundClientEntityTypeReferencesOperation) CheckReadiness(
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
				Code:        "unexpected_inbound_client_entity_type_references",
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
					Code:        "unexpected_inbound_client_entity_type_references",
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

func (o *migrateInboundClientEntityTypeReferencesOperation) PreVerify(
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

func (o *migrateInboundClientEntityTypeReferencesOperation) ExecuteBatch(
	ctx context.Context,
	execution engine.OperationExecution,
	checkpointData json.RawMessage,
) (engine.ResumableBatchResult, error) {
	checkpoint := migrateInboundClientEntityTypeReferencesCursor{}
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
	rows, err := execution.Access().Query(ctx, engine.StoreIDConfigDB, queryInboundClientEntityTypeReferenceBatch,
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
		payload, err := readEntityTypeReferencePayload(row, "properties", true)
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
				ctx, engine.StoreIDConfigDB, queryUpdateInboundClientEntityTypeReferences, args...)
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
	return o.batchResult(checkpoint, len(rows) < migrateInboundClientEntityTypeReferencesBatchSize)
}

func (o *migrateInboundClientEntityTypeReferencesOperation) PostVerify(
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

func (o *migrateInboundClientEntityTypeReferencesOperation) verifyTarget(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
	mapping entityTypeReferenceMapping,
) (engine.VerificationResult, error) {
	rows, err := access.Query(ctx, engine.StoreIDConfigDB, queryInboundClientEntityTypeReferences, target.DeploymentID)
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
		payload, err := readEntityTypeReferencePayload(row, "properties", true)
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

func (o *migrateInboundClientEntityTypeReferencesOperation) verify(
	ctx context.Context,
	access engine.ReadAccess,
	target engine.ExecutionTarget,
	mapping entityTypeReferenceMapping,
) (engine.VerificationResult, error) {
	rows, err := access.Query(ctx, engine.StoreIDConfigDB, queryInboundClientEntityTypeReferences, target.DeploymentID)
	if err != nil {
		return engine.VerificationResult{}, fmt.Errorf("inspect entity-type references: %w", err)
	}
	needsMigration := false
	for _, row := range rows {
		cursor, err := o.cursor(row)
		if err != nil {
			return engine.VerificationResult{}, err
		}
		payload, err := readEntityTypeReferencePayload(row, "properties", true)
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

func (o *migrateInboundClientEntityTypeReferencesOperation) invalidVerification(
	summary string,
) engine.VerificationResult {
	return engine.VerificationResult{
		State:   engine.VerificationInvalid,
		Summary: summary,
		Findings: []engine.Finding{{
			Code:        "unexpected_inbound_client_entity_type_references",
			Message:     summary,
			Remediation: "Reconcile the entity-type mapping and stored references before retrying",
		}},
	}
}

// readMapping reads the entity type mapping from the database and adds the declarative entity types.
func (o *migrateInboundClientEntityTypeReferencesOperation) readMapping(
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

func (o *migrateInboundClientEntityTypeReferencesOperation) targetSummary() string {
	if o.direction == entityTypeReferenceRollback {
		return "Some inbound clients still use entity-type names"
	}
	return "Every inbound client uses entity-type handles"
}

func (o *migrateInboundClientEntityTypeReferencesOperation) sourceSummary() string {
	if o.direction == entityTypeReferenceRollback {
		return "Every inbound client uses entity-type handles"
	}
	return "Some inbound clients still use entity-type names"
}

func (*migrateInboundClientEntityTypeReferencesOperation) updateArgs(
	updated string,
	original string,
	row engine.QueryRow,
) ([]interface{}, error) {
	id, err := row.String("id")
	if err != nil {
		return nil, err
	}
	deploymentID, err := row.String("deployment_id")
	if err != nil {
		return nil, err
	}
	return []interface{}{updated, id, original, deploymentID}, nil
}

func (o *migrateInboundClientEntityTypeReferencesOperation) transform(
	payload string,
	deploymentID string,
	_ engine.QueryRow,
	mapping entityTypeReferenceMapping,
	direction entityTypeReferenceDirection,
) (string, bool, error) {
	return transformInboundClientEntityTypeReferences(payload, deploymentID, o.translator(mapping), direction)
}

const migrateInboundClientEntityTypeReferencesBatchSize = 100

type migrateInboundClientEntityTypeReferencesCursor struct {
	DeploymentID string `json:"deploymentID"`
	ID           string `json:"id"`
}

func (*migrateInboundClientEntityTypeReferencesOperation) batchResult(
	checkpoint migrateInboundClientEntityTypeReferencesCursor,
	completed bool,
) (engine.ResumableBatchResult, error) {
	checkpointData, err := json.Marshal(checkpoint)
	if err != nil {
		return engine.ResumableBatchResult{}, fmt.Errorf("encode entity-type reference checkpoint: %w", err)
	}
	return engine.ResumableBatchResult{CheckpointData: checkpointData, Completed: completed}, nil
}

func (*migrateInboundClientEntityTypeReferencesOperation) batchArgs(
	checkpoint migrateInboundClientEntityTypeReferencesCursor,
	target engine.ExecutionTarget,
) []interface{} {
	return []interface{}{checkpoint.DeploymentID, checkpoint.ID, target.DeploymentID}
}

func (*migrateInboundClientEntityTypeReferencesOperation) cursor(
	row engine.QueryRow,
) (migrateInboundClientEntityTypeReferencesCursor, error) {
	deploymentID, err := row.String("deployment_id")
	if err != nil {
		return migrateInboundClientEntityTypeReferencesCursor{}, err
	}
	id, err := row.String("id")
	if err != nil {
		return migrateInboundClientEntityTypeReferencesCursor{}, err
	}
	return migrateInboundClientEntityTypeReferencesCursor{DeploymentID: deploymentID, ID: id}, nil
}

func (o *migrateInboundClientEntityTypeReferencesOperation) translator(
	mapping entityTypeReferenceMapping,
) entityTypeTranslator {
	return func(
		deploymentID string,
		category string,
		value string,
		direction entityTypeReferenceDirection,
	) (string, bool, error) {
		return o.translate(mapping, deploymentID, category, value, direction)
	}
}

func (*migrateInboundClientEntityTypeReferencesOperation) translate(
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
