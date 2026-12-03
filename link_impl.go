package mwanachamaactor

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/aosanya/mwanachama-backend-shared/specstore"
	"gorm.io/gorm"

	"github.com/aosanya/mwanachama-backend-actor/models"
)

const maxLinkKindLength = 64

const liveLinkClause = "(ended_at IS NULL OR ended_at = '')"

func cleanLinkKind(kind string) (string, error) {
	kind = strings.TrimSpace(kind)
	if kind == "" || utf8.RuneCountInString(kind) > maxLinkKindLength || strings.Contains(kind, "/") {
		return "", fmt.Errorf("%w: a kind is 1 to %d characters with no slash", ErrInvalidLink, maxLinkKindLength)
	}
	return kind, nil
}

func (m *userManager) LinkPeople(ctx context.Context, createdBy string, req models.LinkRequest) (models.Link, error) {
	person, linked := strings.TrimSpace(req.PersonID), strings.TrimSpace(req.LinkedID)
	if strings.TrimSpace(createdBy) == "" || person == "" || linked == "" || person == linked {
		return models.Link{}, ErrInvalidLink
	}
	kind, err := cleanLinkKind(req.Kind)
	if err != nil {
		return models.Link{}, err
	}
	for _, id := range []string{person, linked} {
		if _, err := m.GetActor(ctx, id); err != nil {
			return models.Link{}, err
		}
	}
	shared, err := m.shareAGroup(ctx, person, linked)
	if err != nil {
		return models.Link{}, fmt.Errorf("LinkPeople: %w", err)
	}
	if !shared {
		return models.Link{}, ErrNoSharedGroup
	}
	held, err := m.liveLinks(ctx, "person_id = ? AND linked_id = ? AND kind = ?", person, linked, kind)
	if err != nil {
		return models.Link{}, fmt.Errorf("LinkPeople: %w", err)
	}
	if len(held) > 0 {
		return held[0], nil
	}
	l := models.Link{ID: newSpecID(), PersonID: person, LinkedID: linked, Kind: kind, CreatedBy: createdBy, CreatedAt: NowRFC3339()}
	if err := m.store.Insert(ctx, roleLink, l); err != nil {
		return models.Link{}, fmt.Errorf("LinkPeople: %w", err)
	}
	return l, nil
}

func (m *userManager) getLink(ctx context.Context, id string) (models.Link, error) {
	var out models.Link
	q := m.store.Query(ctx, roleLink).Where("id = ?", id)
	if err := m.store.Take(q, roleLink, &out, ErrLinkNotFound); err != nil {
		if errors.Is(err, ErrLinkNotFound) {
			return models.Link{}, ErrLinkNotFound
		}
		return models.Link{}, fmt.Errorf("getLink: %w", err)
	}
	return out, nil
}

func (m *userManager) UnlinkPeople(ctx context.Context, linkID, endedBy string) (models.Link, error) {
	if strings.TrimSpace(endedBy) == "" {
		return models.Link{}, ErrInvalidLink
	}
	l, err := m.getLink(ctx, linkID)
	if err != nil {
		return models.Link{}, err
	}
	if !l.Live() {
		return models.Link{}, ErrLinkEnded
	}
	ended, err := m.endLink(ctx, l, endedBy, models.LinkEndedByUnlink)
	if err != nil {
		return models.Link{}, err
	}
	if !ended {
		return models.Link{}, ErrLinkEnded
	}
	return m.getLink(ctx, linkID)
}

func (m *userManager) endLink(ctx context.Context, l models.Link, endedBy string, reason models.LinkEndReason) (bool, error) {
	res := m.store.Query(ctx, roleLink).
		Where("id = ? AND "+liveLinkClause, l.ID).
		Updates(map[string]any{"ended_by": endedBy, "ended_at": NowRFC3339(), "ended_reason": string(reason)})
	if res.Error != nil {
		return false, fmt.Errorf("endLink: %w", res.Error)
	}
	return res.RowsAffected > 0, nil
}

func (m *userManager) liveLinks(ctx context.Context, where string, args ...any) ([]models.Link, error) {
	q := m.store.Query(ctx, roleLink).Where(where+" AND "+liveLinkClause, args...)
	return m.sortedLinks(q)
}

func (m *userManager) sortedLinks(q *gorm.DB) ([]models.Link, error) {
	out, err := specstore.List[models.Link](m.store, q, roleLink)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt < out[j].CreatedAt })
	return out, nil
}

func (m *userManager) ListLinksFrom(ctx context.Context, personID, kind string) ([]models.Link, error) {
	return m.listLinksOfKind(ctx, "person_id", personID, kind)
}

func (m *userManager) ListLinksTo(ctx context.Context, personID, kind string) ([]models.Link, error) {
	return m.listLinksOfKind(ctx, "linked_id", personID, kind)
}

func (m *userManager) listLinksOfKind(ctx context.Context, column, personID, kind string) ([]models.Link, error) {
	where, args := column+" = ?", []any{personID}
	if strings.TrimSpace(kind) != "" {
		where, args = where+" AND kind = ?", append(args, strings.TrimSpace(kind))
	}
	out, err := m.liveLinks(ctx, where, args...)
	if err != nil {
		return nil, fmt.Errorf("list links: %w", err)
	}
	return out, nil
}

func (m *userManager) ListLinkHistory(ctx context.Context, personID string) ([]models.Link, error) {
	q := m.store.Query(ctx, roleLink).Where("person_id = ? OR linked_id = ?", personID, personID)
	out, err := m.sortedLinks(q)
	if err != nil {
		return nil, fmt.Errorf("ListLinkHistory: %w", err)
	}
	return out, nil
}
