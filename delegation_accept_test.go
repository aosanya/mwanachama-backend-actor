package mwanachamaactor_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	actor "github.com/aosanya/mwanachama-backend-actor"
	"github.com/aosanya/mwanachama-backend-actor/models"
)

func grantKept(t *testing.T, um actor.UserManager, delegate, subject, kind string) models.Delegation {
	t.Helper()
	d, err := um.CreateDelegation(context.Background(), "owner", models.DelegationGrant{DelegateID: delegate, SubjectID: subject, Kind: kind})
	if err != nil {
		t.Fatalf("CreateDelegation: %v", err)
	}
	return d
}

func TestANewDelegationCarriesItsKindAndIsPending(t *testing.T) {
	um := newTestManager(t)
	delegate, subject := twoActors(t, um)
	d := grantKept(t, um, delegate, subject, "  keeper ")
	if d.Kind != "keeper" {
		t.Errorf("kind = %q, want it trimmed to keeper", d.Kind)
	}
	if d.AcceptedAt != "" {
		t.Errorf("accepted_at = %q, a new delegation is pending", d.AcceptedAt)
	}
	if got := d.StateAt(actor.NowRFC3339()); got != models.DelegationPending {
		t.Errorf("state = %q, want pending", got)
	}
	if ok, _ := um.ActsFor(context.Background(), delegate, subject); !ok {
		t.Error("ActsFor reads neither kind nor acceptance, so a pending delegation still answers as before")
	}
}

func TestAKindThatIsTooLongOrHasASlashIsRefused(t *testing.T) {
	um := newTestManager(t)
	delegate, subject := twoActors(t, um)
	for name, kind := range map[string]string{
		"a slash":  "keep/er",
		"too long": strings.Repeat("k", 65),
	} {
		_, err := um.CreateDelegation(context.Background(), "owner", models.DelegationGrant{DelegateID: delegate, SubjectID: subject, Kind: kind})
		if !errors.Is(err, actor.ErrInvalidDelegation) {
			t.Errorf("%s = %v, want ErrInvalidDelegation", name, err)
		}
	}
	if d := grantKept(t, um, delegate, subject, strings.Repeat("k", 64)); len(d.Kind) != 64 {
		t.Errorf("a kind of 64 characters is kept, got %d", len(d.Kind))
	}
}

func TestOnlyTheDelegateAcceptsAndOnlyOnce(t *testing.T) {
	um := newTestManager(t)
	ctx := context.Background()
	delegate, subject := twoActors(t, um)
	d := grantKept(t, um, delegate, subject, "keeper")

	for name, who := range map[string]string{"the subject": subject, "the grantor": "owner", "nobody": ""} {
		if _, err := um.AcceptDelegation(ctx, d.ID, who); !errors.Is(err, actor.ErrNotTheDelegate) {
			t.Errorf("accept by %s = %v, want ErrNotTheDelegate", name, err)
		}
	}
	got, err := um.AcceptDelegation(ctx, d.ID, delegate)
	if err != nil || got.AcceptedAt == "" {
		t.Fatalf("AcceptDelegation = %+v %v", got, err)
	}
	if st := got.StateAt(actor.NowRFC3339()); st != models.DelegationAccepted {
		t.Errorf("state = %q, want accepted", st)
	}
	if _, err := um.AcceptDelegation(ctx, d.ID, delegate); !errors.Is(err, actor.ErrDelegationAccepted) {
		t.Errorf("second accept = %v, want ErrDelegationAccepted", err)
	}
	if _, err := um.AcceptDelegation(ctx, "nope", delegate); !errors.Is(err, actor.ErrDelegationNotFound) {
		t.Errorf("unknown accept = %v, want ErrDelegationNotFound", err)
	}
}

func TestARevokedOrLapsedDelegationCannotBeAccepted(t *testing.T) {
	um := newTestManager(t)
	ctx := context.Background()
	delegate, subject := twoActors(t, um)

	revoked := grantKept(t, um, delegate, subject, "keeper")
	if _, err := um.RevokeDelegation(ctx, revoked.ID, "owner"); err != nil {
		t.Fatalf("RevokeDelegation: %v", err)
	}
	if _, err := um.AcceptDelegation(ctx, revoked.ID, delegate); !errors.Is(err, actor.ErrDelegationRevoked) {
		t.Errorf("accept of a revoked delegation = %v, want ErrDelegationRevoked", err)
	}

	past := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339Nano)
	lapsed, err := um.CreateDelegation(ctx, "owner", models.DelegationGrant{DelegateID: delegate, SubjectID: subject, Kind: "keeper", EndsAt: past})
	if err != nil {
		t.Fatalf("CreateDelegation: %v", err)
	}
	if _, err := um.AcceptDelegation(ctx, lapsed.ID, delegate); !errors.Is(err, actor.ErrDelegationLapsed) {
		t.Errorf("accept of a lapsed delegation = %v, want ErrDelegationLapsed", err)
	}
}

func TestADelegationReadsRevokedThenLapsedThenPendingThenAccepted(t *testing.T) {
	now := "2026-06-01T00:00:00.000000000Z"
	cases := map[string]struct {
		d    models.Delegation
		want models.DelegationState
	}{
		"revoked beats everything":  {models.Delegation{AcceptedAt: "2026-01-01T00:00:00.000000000Z", RevokedAt: "2026-02-01T00:00:00.000000000Z", EndsAt: "2026-03-01T00:00:00.000000000Z"}, models.DelegationRevoked},
		"lapsed though accepted":    {models.Delegation{AcceptedAt: "2026-01-01T00:00:00.000000000Z", EndsAt: "2026-03-01T00:00:00.000000000Z"}, models.DelegationLapsed},
		"lapsed though pending":     {models.Delegation{EndsAt: "2026-03-01T00:00:00.000000000Z"}, models.DelegationLapsed},
		"pending":                   {models.Delegation{}, models.DelegationPending},
		"accepted with a later end": {models.Delegation{AcceptedAt: "2026-01-01T00:00:00.000000000Z", EndsAt: "2026-09-01T00:00:00.000000000Z"}, models.DelegationAccepted},
		"accepted without an end":   {models.Delegation{AcceptedAt: "2026-01-01T00:00:00.000000000Z"}, models.DelegationAccepted},
	}
	for name, c := range cases {
		if got := c.d.StateAt(now); got != c.want {
			t.Errorf("%s: state = %q, want %q", name, got, c.want)
		}
	}
}

func TestTheListOfAKindKeepsOnlyThatKindInBothDirections(t *testing.T) {
	um := newTestManager(t)
	ctx := context.Background()
	delegate, subject := twoActors(t, um)
	other, err := um.CreateActor(ctx, actor.Actor{DisplayName: "Third"})
	if err != nil {
		t.Fatal(err)
	}
	first := grantKept(t, um, delegate, subject, "keeper")
	grantKept(t, um, delegate, subject, "mentor")
	grantKept(t, um, delegate, subject, "")
	second := grantKept(t, um, other.ID, subject, "keeper")
	grantKept(t, um, other.ID, delegate, "mentor")

	forSubject, err := um.ListDelegationsOfKind(ctx, subject, "keeper")
	if err != nil {
		t.Fatalf("ListDelegationsOfKind: %v", err)
	}
	if len(forSubject) != 2 || forSubject[0].ID != first.ID || forSubject[1].ID != second.ID {
		t.Errorf("subject's keepers = %+v, want the two keeper records oldest first", forSubject)
	}
	forDelegate, _ := um.ListDelegationsOfKind(ctx, delegate, "keeper")
	if len(forDelegate) != 1 || forDelegate[0].ID != first.ID {
		t.Errorf("delegate's keeper records = %+v, want only the first", forDelegate)
	}
	if none, _ := um.ListDelegationsOfKind(ctx, subject, "absent"); len(none) != 0 {
		t.Errorf("an unused kind lists %d records", len(none))
	}
	if all, _ := um.ListDelegations(ctx, subject); len(all) != 4 {
		t.Errorf("the unfiltered list has %d, want all four of every kind", len(all))
	}
	if _, err := um.ListDelegationsOfKind(ctx, subject, "  "); !errors.Is(err, actor.ErrInvalidDelegation) {
		t.Errorf("a blank kind = %v, want ErrInvalidDelegation", err)
	}
}

func TestTwoDelegatesOfOneKindAcceptAndLapseOnTheirOwn(t *testing.T) {
	um := newTestManager(t)
	ctx := context.Background()
	first, subject := twoActors(t, um)
	second, err := um.CreateActor(ctx, actor.Actor{DisplayName: "Second"})
	if err != nil {
		t.Fatal(err)
	}
	a := grantKept(t, um, first, subject, "keeper")
	b := grantKept(t, um, second.ID, subject, "keeper")
	if _, err := um.AcceptDelegation(ctx, a.ID, first); err != nil {
		t.Fatal(err)
	}
	if _, err := um.AcceptDelegation(ctx, b.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := um.RevokeDelegation(ctx, a.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	held, _ := um.ListDelegationsOfKind(ctx, subject, "keeper")
	states := map[string]models.DelegationState{}
	for _, d := range held {
		states[d.ID] = d.StateAt(actor.NowRFC3339())
	}
	if states[a.ID] != models.DelegationRevoked || states[b.ID] != models.DelegationAccepted {
		t.Errorf("states = %v, want the first revoked and the second still accepted", states)
	}
}
