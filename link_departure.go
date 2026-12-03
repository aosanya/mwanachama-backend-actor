package mwanachamaactor

import (
	"context"
	"fmt"
	"strings"

	"github.com/aosanya/mwanachama-backend-actor/models"
)

func (m *userManager) groupsOf(ctx context.Context, actorID string) (map[string]bool, error) {
	registrations, err := m.ListGroupsForActor(ctx, actorID)
	if err != nil {
		return nil, err
	}
	seats, err := m.ListRoleAssignmentsForActor(ctx, actorID, true)
	if err != nil {
		return nil, err
	}
	groups := map[string]bool{}
	for _, r := range registrations {
		groups[r.GroupID] = true
	}
	for _, s := range seats {
		groups[s.GroupID] = true
	}
	return groups, nil
}

func (m *userManager) shareAGroup(ctx context.Context, first, second string) (bool, error) {
	a, err := m.groupsOf(ctx, first)
	if err != nil {
		return false, err
	}
	b, err := m.groupsOf(ctx, second)
	if err != nil {
		return false, err
	}
	for id := range a {
		if b[id] {
			return true, nil
		}
	}
	return false, nil
}

func (m *userManager) EndLinksOnDeparture(ctx context.Context, personID string) ([]models.Link, error) {
	if strings.TrimSpace(personID) == "" {
		return nil, ErrInvalidLink
	}
	live, err := m.liveLinks(ctx, "person_id = ? OR linked_id = ?", personID, personID)
	if err != nil {
		return nil, fmt.Errorf("EndLinksOnDeparture: %w", err)
	}
	ended := []models.Link{}
	for _, l := range live {
		shared, err := m.shareAGroup(ctx, l.PersonID, l.LinkedID)
		if err != nil {
			return nil, fmt.Errorf("EndLinksOnDeparture: %w", err)
		}
		if shared {
			continue
		}
		done, err := m.endLink(ctx, l, personID, models.LinkEndedByDeparture)
		if err != nil {
			return nil, err
		}
		if done {
			ended = append(ended, l)
		}
	}
	return ended, nil
}
