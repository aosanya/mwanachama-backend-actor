package mwanachamaactor

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/aosanya/mwanachama-backend-actor/models"
)

func (m *userManager) EraseActor(ctx context.Context, actorID, erasedBy string) (models.ActorErasure, error) {
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return models.ActorErasure{}, ErrInvalidActor
	}
	if strings.TrimSpace(erasedBy) == "" {
		return models.ActorErasure{}, ErrRemoverRequired
	}
	erasure := models.ActorErasure{ActorID: actorID}
	err := m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := m.requireActorRow(tx, actorID); err != nil {
			return err
		}
		if err := m.refuseWhileSoleLeader(tx, actorID); err != nil {
			return err
		}
		return m.eraseRows(tx, &erasure, erasedBy)
	})
	if err != nil {
		return models.ActorErasure{}, fmt.Errorf("EraseActor: %w", err)
	}
	return erasure, nil
}

func (m *userManager) requireActorRow(tx *gorm.DB, actorID string) error {
	var rows int64
	if err := m.from(tx, roleActor).Where("id = ?", actorID).Count(&rows).Error; err != nil {
		return err
	}
	if rows == 0 {
		return ErrActorNotFound
	}
	return nil
}

func (m *userManager) refuseWhileSoleLeader(tx *gorm.DB, actorID string) error {
	var led []string
	if err := m.leadingSeats(tx, actorID).Distinct().Pluck("group_id", &led).Error; err != nil {
		return err
	}
	for _, groupID := range led {
		var others int64
		err := m.from(tx, roleActorRoleAssignment).
			Where("group_id = ? AND active AND actor_id <> ?", groupID, actorID).
			Where("kind_id IN (?)", m.leadingKindIDs(tx)).
			Count(&others).Error
		if err != nil {
			return err
		}
		if others == 0 {
			return ErrSoleGroupLeader
		}
	}
	return nil
}

func (m *userManager) eraseRows(tx *gorm.DB, erasure *models.ActorErasure, erasedBy string) error {
	actorID := erasure.ActorID
	owned := []struct {
		role  string
		count *int
	}{
		{roleActorRoleAssignment, &erasure.Seats},
		{roleActorGroupAssignment, &erasure.Assignments},
		{roleGroupRemoval, &erasure.Removals},
		{roleGroupJoinRequest, &erasure.JoinRequests},
		{roleJoinDecision, &erasure.JoinDecisions},
		{roleGroupInvitation, &erasure.Invitations},
	}
	for _, table := range owned {
		res := m.from(tx, table.role).Where("actor_id = ?", actorID).Delete(map[string]any{})
		if res.Error != nil {
			return res.Error
		}
		*table.count = int(res.RowsAffected)
	}
	now := NowRFC3339()
	revoked := m.from(tx, roleDelegation).
		Where("delegate_id = ? AND (revoked_at IS NULL OR revoked_at = '')", actorID).
		Where("(ends_at IS NULL OR ends_at = '' OR ends_at > ?)", now).
		Updates(map[string]any{"revoked_by": erasedBy, "revoked_at": now})
	if revoked.Error != nil {
		return revoked.Error
	}
	erasure.DelegationsRevoked = int(revoked.RowsAffected)
	return m.from(tx, roleActor).Where("id = ?", actorID).Delete(map[string]any{}).Error
}
