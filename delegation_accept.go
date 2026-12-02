package mwanachamaactor

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/aosanya/mwanachama-backend-shared/specstore"

	"github.com/aosanya/mwanachama-backend-actor/models"
)

const maxDelegationKindLength = 64

func cleanDelegationKind(kind string) (string, error) {
	kind = strings.TrimSpace(kind)
	if utf8.RuneCountInString(kind) > maxDelegationKindLength || strings.Contains(kind, "/") {
		return "", fmt.Errorf("%w: a kind has at most %d characters and no slash", ErrInvalidDelegation, maxDelegationKindLength)
	}
	return kind, nil
}

func (m *userManager) AcceptDelegation(ctx context.Context, delegationID, actorID string) (models.Delegation, error) {
	d, err := m.getDelegation(ctx, delegationID)
	if err != nil {
		return models.Delegation{}, err
	}
	if strings.TrimSpace(actorID) == "" || d.DelegateID != actorID {
		return models.Delegation{}, ErrNotTheDelegate
	}
	now := NowRFC3339()
	switch {
	case d.RevokedAt != "":
		return models.Delegation{}, ErrDelegationRevoked
	case d.AcceptedAt != "":
		return models.Delegation{}, ErrDelegationAccepted
	case d.StateAt(now) == models.DelegationLapsed:
		return models.Delegation{}, ErrDelegationLapsed
	}
	res := m.store.Query(ctx, roleDelegation).
		Where("id = ? AND (accepted_at IS NULL OR accepted_at = '') AND (revoked_at IS NULL OR revoked_at = '')", d.ID).
		Updates(map[string]any{"accepted_at": now})
	if res.Error != nil {
		return models.Delegation{}, fmt.Errorf("AcceptDelegation: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return models.Delegation{}, m.refusalAfterLostAccept(ctx, d.ID)
	}
	d.AcceptedAt = now
	return d, nil
}

func (m *userManager) refusalAfterLostAccept(ctx context.Context, id string) error {
	current, err := m.getDelegation(ctx, id)
	if err != nil {
		return err
	}
	if current.RevokedAt != "" {
		return ErrDelegationRevoked
	}
	return ErrDelegationAccepted
}

func (m *userManager) ListDelegationsOfKind(ctx context.Context, actorID, kind string) ([]models.Delegation, error) {
	kind, err := cleanDelegationKind(kind)
	if err != nil {
		return nil, err
	}
	if kind == "" {
		return nil, fmt.Errorf("%w: a list of one kind needs the kind", ErrInvalidDelegation)
	}
	q := m.store.Query(ctx, roleDelegation).
		Where("(delegate_id = ? OR subject_id = ?) AND kind = ?", actorID, actorID, kind)
	out, err := specstore.List[models.Delegation](m.store, q, roleDelegation)
	if err != nil {
		return nil, fmt.Errorf("ListDelegationsOfKind: %w", err)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].GrantedAt < out[j].GrantedAt })
	return out, nil
}
