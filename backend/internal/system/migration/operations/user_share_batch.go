// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package operations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	dbmodel "github.com/thunder-id/thunderid/internal/system/database/model"
	"github.com/thunder-id/thunderid/internal/system/migration/engine"
)

const userShareMigrationTableName = "USER_SHARE_MIGRATION"

var queryMigrationUsers = dbmodel.DBQuery{
	ID: "MIG-USM-BAT-01",
	PostgresQuery: `SELECT DEPLOYMENT_ID, USER_ID, IS_ORIGINAL, ORIGINAL_USER_ID, EMAIL, OU_ID,
			SHARING_POLICY_ID, OWNER_OU_ID, ADDED_GROUP_IDS
		FROM "USER_SHARE_MIGRATION"
		WHERE ($1 = '' OR DEPLOYMENT_ID = $1)
		ORDER BY DEPLOYMENT_ID, ORIGINAL_USER_ID, IS_ORIGINAL DESC, USER_ID`,
}

// This file holds the helpers shared by the user share migration family, operations 63 to 70 and their
// rollbacks: readers for the USER_SHARE_MIGRATION working table and small utilities. Each operation owns its
// checkpoint, paging and behaviour, and implements the engine interfaces itself.

// readinessAfterMigrationTable defers an operation that reads the working table until the operation that
// fills it, and otherwise applies the verification-based readiness.
func readinessAfterMigrationTable(
	until engine.OperationID,
	verify targetVerifier,
) func(context.Context, engine.ReadAccess) (engine.ReadinessResult, error) {
	return func(ctx context.Context, access engine.ReadAccess) (engine.ReadinessResult, error) {
		exists, err := relationExists(ctx, access, engine.StoreIDEntityDB, userShareMigrationTableName)
		if err != nil {
			return engine.ReadinessResult{}, err
		}
		if !exists {
			return engine.ReadinessResult{
				State:         engine.ReadinessDeferred,
				Summary:       "The operation waits for the user share migration table",
				DeferredUntil: []engine.OperationID{until},
			}, nil
		}
		return readinessFromVerification(ctx, access, verify)
	}
}

func relationExists(ctx context.Context, access engine.ReadAccess, storeID engine.StoreID, name string) (
	bool, error) {
	rows, err := access.Query(ctx, storeID, queryTableRelation, name)
	if err != nil {
		return false, fmt.Errorf("inspect relation %s: %w", name, err)
	}
	return len(rows) > 0, nil
}

// migrationUser is one row of the working table.
type migrationUser struct {
	deploymentID    string
	userID          string
	isOriginal      bool
	originalUserID  string
	email           string
	ouID            string
	sharingPolicyID string
	ownerOUID       string
	addedGroupIDs   []string
}

// migrationGroup is an original and its duplicates.
type migrationGroup struct {
	original   migrationUser
	duplicates []migrationUser
}

func readMigrationUsers(ctx context.Context, access engine.ReadAccess, deploymentID string) (
	[]migrationUser, error) {
	rows, err := access.Query(ctx, engine.StoreIDEntityDB, queryMigrationUsers, deploymentID)
	if err != nil {
		return nil, fmt.Errorf("read user share migration table: %w", err)
	}
	users := make([]migrationUser, 0, len(rows))
	for _, row := range rows {
		user, err := readMigrationUser(row)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func readMigrationUser(row engine.QueryRow) (migrationUser, error) {
	deploymentID, deploymentErr := row.String("deployment_id")
	userID, userErr := row.String("user_id")
	isOriginal, originalErr := row.Bool("is_original")
	originalUserID, originalUserErr := row.String("original_user_id")
	email, emailErr := row.String("email")
	ouID, ouErr := row.String("ou_id")
	sharingPolicyID, policyErr := optionalString(row, "sharing_policy_id")
	ownerOUID, ownerErr := optionalString(row, "owner_ou_id")
	added, addedErr := optionalString(row, "added_group_ids")
	if err := errors.Join(deploymentErr, userErr, originalErr, originalUserErr, emailErr, ouErr,
		policyErr, ownerErr, addedErr); err != nil {
		return migrationUser{}, fmt.Errorf("read user share migration row: %w", err)
	}
	var addedGroupIDs []string
	if added != "" {
		if err := json.Unmarshal([]byte(added), &addedGroupIDs); err != nil {
			return migrationUser{}, fmt.Errorf("user %q has invalid added group IDs: %w", userID, err)
		}
	}
	return migrationUser{
		deploymentID: deploymentID, userID: userID, isOriginal: isOriginal, originalUserID: originalUserID,
		email: email, ouID: ouID, sharingPolicyID: sharingPolicyID,
		ownerOUID: ownerOUID, addedGroupIDs: addedGroupIDs,
	}, nil
}

// groupMigrationUsers pairs each original with its duplicates. The rows must be ordered by deployment and
// original, with the original first.
func groupMigrationUsers(users []migrationUser) ([]migrationGroup, error) {
	var groups []migrationGroup
	for _, user := range users {
		if user.isOriginal {
			if user.originalUserID != user.userID {
				return nil, fmt.Errorf("original %q names another original %q", user.userID, user.originalUserID)
			}
			groups = append(groups, migrationGroup{original: user})
			continue
		}
		if len(groups) == 0 {
			return nil, fmt.Errorf("duplicate %q has no original", user.userID)
		}
		current := &groups[len(groups)-1]
		if current.original.userID != user.originalUserID || current.original.deploymentID != user.deploymentID {
			return nil, fmt.Errorf("duplicate %q has no original", user.userID)
		}
		current.duplicates = append(current.duplicates, user)
	}
	return groups, nil
}

func optionalString(row engine.QueryRow, column string) (string, error) {
	value, exists := row[column]
	if !exists || value == nil {
		return "", nil
	}
	switch typed := value.(type) {
	case string:
		return typed, nil
	case []byte:
		return string(typed), nil
	default:
		return "", fmt.Errorf("column %q has unsupported type %T", column, value)
	}
}

// textArray renders identifiers as a PostgreSQL text array literal for a $n::TEXT[] parameter.
func textArray(values []string) string {
	quoted := make([]string, 0, len(values))
	for _, value := range values {
		escaped := strings.ReplaceAll(strings.ReplaceAll(value, `\`, `\\`), `"`, `\"`)
		quoted = append(quoted, `"`+escaped+`"`)
	}
	return "{" + strings.Join(quoted, ",") + "}"
}

// duplicateIDs returns the user IDs of the groups' duplicates.
func duplicateIDs(groups []migrationGroup) []string {
	var ids []string
	for _, group := range groups {
		for _, duplicate := range group.duplicates {
			ids = append(ids, duplicate.userID)
		}
	}
	return ids
}
