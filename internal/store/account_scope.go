package store

import (
	"context"
	"database/sql"
	"sort"

	"github.com/pkg/errors"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

type writeParents struct {
	RobotID     *string
	RunIDs      []string
	PositionIDs []string
}

func validateAccountID(accountID string) error {
	return types.ValidateAccountID(accountID)
}

func validateEntityAccount(accountID, entityAccount string) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	if entityAccount != "" && entityAccount != accountID {
		return &types.OwnerMismatchError{Entity: "account"}
	}
	return nil
}

func lockRobotScope(ctx context.Context, db dbQuerier, accountID, robotID string) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	var persistedAccount string
	err := db.QueryRowContext(ctx, `SELECT account_id FROM robots WHERE id = $1 FOR UPDATE`, robotID).Scan(&persistedAccount)
	if err == sql.ErrNoRows {
		return errors.Wrapf(types.ErrNotFound, "robot %s", robotID)
	}
	if err != nil {
		return errors.Wrapf(err, "failed to lock robot %s scope", robotID)
	}
	if persistedAccount != accountID {
		return &types.OwnerMismatchError{Entity: "robot"}
	}
	return nil
}

// lockRobotScopeShared stabilizes owner fields without serializing independent position writes.
func lockRobotScopeShared(ctx context.Context, db dbQuerier, accountID, robotID string) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	var persistedAccount string
	err := db.QueryRowContext(ctx, `SELECT account_id FROM robots WHERE id = $1 FOR SHARE`, robotID).Scan(&persistedAccount)
	if err == sql.ErrNoRows {
		return errors.Wrapf(types.ErrNotFound, "robot %s", robotID)
	}
	if err != nil {
		return errors.Wrapf(err, "failed to shared-lock robot %s scope", robotID)
	}
	if persistedAccount != accountID {
		return &types.OwnerMismatchError{Entity: "robot"}
	}
	return nil
}

func lockWriteParents(ctx context.Context, db dbQuerier, accountID string, parents writeParents) error {
	runIDs, positionIDs := sortedUnique(parents.RunIDs), sortedUnique(parents.PositionIDs)
	runOwners := make(map[string]string, len(runIDs))
	positionOwners := make(map[string]string, len(positionIDs))
	robotIDs := make([]string, 0, len(runIDs)+len(positionIDs)+1)
	if parents.RobotID != nil {
		robotIDs = append(robotIDs, *parents.RobotID)
	}
	for _, runID := range runIDs {
		var owner string
		err := db.QueryRowContext(ctx, `SELECT robot_id::text FROM robot_runs WHERE id=$1`, runID).Scan(&owner)
		if err == sql.ErrNoRows {
			return errors.Wrapf(types.ErrNotFound, "run %s", runID)
		}
		if err != nil {
			return errors.Wrap(err, "inspect run scope")
		}
		runOwners[runID] = owner
		robotIDs = append(robotIDs, owner)
	}
	for _, positionID := range positionIDs {
		var owner string
		err := db.QueryRowContext(ctx, `SELECT robot_id::text FROM finam_positions WHERE id=$1`, positionID).Scan(&owner)
		if err == sql.ErrNoRows {
			return errors.Wrapf(types.ErrNotFound, "position %s", positionID)
		}
		if err != nil {
			return errors.Wrap(err, "inspect position scope")
		}
		positionOwners[positionID] = owner
		robotIDs = append(robotIDs, owner)
	}
	robotIDs = sortedUnique(robotIDs)
	for _, robotID := range robotIDs {
		if err := lockRobotScopeShared(ctx, db, accountID, robotID); err != nil {
			return err
		}
	}
	expectedRobot := ""
	if parents.RobotID != nil {
		expectedRobot = *parents.RobotID
	} else if len(robotIDs) == 1 {
		expectedRobot = robotIDs[0]
	} else if len(robotIDs) > 1 {
		return &types.OwnerMismatchError{Entity: "parent robot"}
	}
	for _, runID := range runIDs {
		var owner string
		err := db.QueryRowContext(ctx, `SELECT robot_id::text FROM robot_runs WHERE id=$1 FOR SHARE`, runID).Scan(&owner)
		if err == sql.ErrNoRows {
			return errors.Wrapf(types.ErrNotFound, "run %s", runID)
		}
		if err != nil {
			return errors.Wrap(err, "failed to lock run scope")
		}
		if owner != runOwners[runID] || (expectedRobot != "" && owner != expectedRobot) {
			return &types.OwnerMismatchError{Entity: "run"}
		}
	}
	for _, positionID := range positionIDs {
		var account, owner string
		err := db.QueryRowContext(ctx, `SELECT account_id,robot_id::text FROM finam_positions WHERE id=$1 FOR UPDATE`, positionID).Scan(&account, &owner)
		if err == sql.ErrNoRows {
			return errors.Wrapf(types.ErrNotFound, "position %s", positionID)
		}
		if err != nil {
			return errors.Wrap(err, "failed to lock position scope")
		}
		if account != accountID || owner != positionOwners[positionID] || (expectedRobot != "" && owner != expectedRobot) {
			return &types.OwnerMismatchError{Entity: "position"}
		}
	}
	return nil
}

func sortedUnique(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func requireAffectedScope(result sql.Result, entity string) error {
	count, err := result.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "failed to inspect scoped write")
	}
	if count == 0 {
		return &types.OwnerMismatchError{Entity: entity}
	}
	return nil
}
