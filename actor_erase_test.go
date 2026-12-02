package mwanachamaactor_test

import (
	"context"
	"errors"
	"testing"

	actor "github.com/aosanya/mwanachama-backend-actor"
	"github.com/aosanya/mwanachama-backend-actor/models"
)

type erasureWorld struct {
	mgr        actor.UserManager
	victim     actor.Actor
	bystander  actor.Actor
	ward       actor.Group
	other      actor.Group
	requestID  string
	delegateOf models.Delegation
	subjectOf  models.Delegation
}

func seedErasureWorld(t *testing.T) erasureWorld {
	t.Helper()
	mgr := newTestManager(t)
	ctx := context.Background()
	w := erasureWorld{mgr: mgr}
	var err error
	w.victim, err = mgr.CreateActor(ctx, actor.Actor{DisplayName: "Erased Person", Attributes: map[string]any{"phone": "254700000001"}})
	if err != nil {
		t.Fatal(err)
	}
	w.bystander = mustActor(t, mgr, "Bystander")
	w.ward = mustGroup(t, mgr, "Ward A")
	w.other = mustGroup(t, mgr, "Ward B")
	for _, g := range []string{w.ward.ID, w.other.ID} {
		for _, id := range []string{w.victim.ID, w.bystander.ID} {
			if _, err := mgr.AssignGroup(ctx, actor.ActorGroupAssignment{ActorID: id, GroupID: g}); err != nil {
				t.Fatal(err)
			}
		}
	}
	return w
}

func (w erasureWorld) addRecordsThatNameTheVictim(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	third := mustGroup(t, w.mgr, "Ward C")
	if _, err := w.mgr.AssignGroup(ctx, actor.ActorGroupAssignment{ActorID: w.victim.ID, GroupID: third.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.mgr.RemoveFromGroup(ctx, w.victim.ID, third.ID, "operator"); err != nil {
		t.Fatal(err)
	}
}

func TestErasingAnActorRemovesEveryRowThatNamesThem(t *testing.T) {
	w := seedErasureWorld(t)
	ctx := context.Background()
	w.addRecordsThatNameTheVictim(t)
	seatLeader(t, w.mgr, w.ward.ID, w.bystander.ID)
	seatLeader(t, w.mgr, w.ward.ID, w.victim.ID)
	gated := mustGroupWithMode(t, w.mgr, "Gated", models.JoinConfirmed)
	joined, err := w.mgr.JoinGroup(ctx, gated.ID, w.victim.ID, "please")
	if err != nil || joined.Request == nil {
		t.Fatalf("JoinGroup = %+v %v", joined, err)
	}
	if _, err := w.mgr.OperatorDeclineJoinRequest(ctx, joined.Request.ID, "operator", false, "full"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.mgr.JoinGroup(ctx, gated.ID, w.victim.ID, "again"); err != nil {
		t.Fatal(err)
	}
	inviting := mustGroup(t, w.mgr, "Ward D")
	seatLeader(t, w.mgr, inviting.ID, w.bystander.ID)
	if _, err := w.mgr.InviteToGroup(ctx, inviting.ID, w.victim.ID, "", w.bystander.ID, ""); err != nil {
		t.Fatal(err)
	}

	got, err := w.mgr.EraseActor(ctx, w.victim.ID, "operator")
	if err != nil {
		t.Fatalf("EraseActor: %v", err)
	}
	want := models.ActorErasure{ActorID: w.victim.ID, Seats: 1, Assignments: 2, Removals: 1, JoinRequests: 1, JoinDecisions: 1, Invitations: 1}
	if got != want {
		t.Errorf("erasure = %+v, want %+v", got, want)
	}

	if _, err := w.mgr.GetActor(ctx, w.victim.ID); !errors.Is(err, actor.ErrActorNotFound) {
		t.Errorf("GetActor = %v, want ErrActorNotFound", err)
	}
	if _, err := w.mgr.GetActorByPhone(ctx, "254700000001"); !errors.Is(err, actor.ErrActorNotFound) {
		t.Errorf("GetActorByPhone = %v, want ErrActorNotFound", err)
	}
	if held, _ := w.mgr.ListGroupsForActor(ctx, w.victim.ID); len(held) != 0 {
		t.Errorf("assignments left: %+v", held)
	}
	if seats, _ := w.mgr.ListRoleAssignmentsForActor(ctx, w.victim.ID, false); len(seats) != 0 {
		t.Errorf("seats left: %+v", seats)
	}
	if removals, _ := w.mgr.ListRemovals(ctx, w.victim.ID); len(removals) != 0 {
		t.Errorf("removal records left: %+v", removals)
	}
	if requests, _ := w.mgr.ListJoinRequestsForActor(ctx, w.victim.ID); len(requests) != 0 {
		t.Errorf("join requests left: %+v", requests)
	}
	if decisions, _ := w.mgr.ListJoinDecisions(ctx, joined.Request.ID); len(decisions) != 0 {
		t.Errorf("join decisions left: %+v", decisions)
	}
	if invitations, _ := w.mgr.ListInvitationsForActor(ctx, w.victim.ID); len(invitations) != 0 {
		t.Errorf("invitations left: %+v", invitations)
	}
}

func TestErasingAnActorLeavesOthersAndTheGroupsAlone(t *testing.T) {
	w := seedErasureWorld(t)
	ctx := context.Background()
	seatLeader(t, w.mgr, w.ward.ID, w.bystander.ID)
	seatLeader(t, w.mgr, w.ward.ID, w.victim.ID)
	if _, err := w.mgr.RemoveFromGroup(ctx, w.bystander.ID, w.other.ID, "operator"); err != nil {
		t.Fatal(err)
	}

	if _, err := w.mgr.EraseActor(ctx, w.victim.ID, "operator"); err != nil {
		t.Fatalf("EraseActor: %v", err)
	}

	if _, err := w.mgr.GetActor(ctx, w.bystander.ID); err != nil {
		t.Errorf("the other actor is gone: %v", err)
	}
	if held, _ := w.mgr.ListGroupsForActor(ctx, w.bystander.ID); len(held) != 1 || held[0].GroupID != w.ward.ID {
		t.Errorf("the other actor's assignments = %+v", held)
	}
	if !leads(t, w.mgr, w.ward.ID, w.bystander.ID) {
		t.Error("the other leader lost the seat")
	}
	if removals, _ := w.mgr.ListRemovals(ctx, w.bystander.ID); len(removals) != 1 {
		t.Errorf("the other actor's removal record = %+v", removals)
	}
	for _, id := range []string{w.ward.ID, w.other.ID} {
		if _, err := w.mgr.GetGroup(ctx, id); err != nil {
			t.Errorf("group %s: %v", id, err)
		}
	}
	reused, err := w.mgr.CreateActor(ctx, actor.Actor{DisplayName: "Erased Person", Attributes: map[string]any{"phone": "254700000001"}})
	if err != nil || reused.ID == w.victim.ID {
		t.Errorf("the name and phone are free again: %+v %v", reused, err)
	}
}

func TestAnActorWhoIsTheOnlyLeaderOfAGroupIsNotErased(t *testing.T) {
	w := seedErasureWorld(t)
	ctx := context.Background()
	seatLeader(t, w.mgr, w.ward.ID, w.victim.ID)

	if _, err := w.mgr.EraseActor(ctx, w.victim.ID, "operator"); !errors.Is(err, actor.ErrSoleGroupLeader) {
		t.Fatalf("EraseActor = %v, want ErrSoleGroupLeader", err)
	}
	if _, err := w.mgr.GetActor(ctx, w.victim.ID); err != nil {
		t.Errorf("a refused erase removed the actor: %v", err)
	}
	if held, _ := w.mgr.ListGroupsForActor(ctx, w.victim.ID); len(held) != 2 {
		t.Errorf("a refused erase changed the assignments: %+v", held)
	}
	if !leads(t, w.mgr, w.ward.ID, w.victim.ID) {
		t.Error("a refused erase ended the seat")
	}

	seatLeader(t, w.mgr, w.ward.ID, w.bystander.ID)
	if _, err := w.mgr.EraseActor(ctx, w.victim.ID, "operator"); err != nil {
		t.Errorf("with a second leader the erase = %v, want it to go through", err)
	}
}

func TestAnEndedLeadingSeatDoesNotStopAnErase(t *testing.T) {
	w := seedErasureWorld(t)
	ctx := context.Background()
	seat := seatLeader(t, w.mgr, w.ward.ID, w.victim.ID)
	if err := w.mgr.StepDownRole(ctx, seat.ID); err != nil {
		t.Fatal(err)
	}
	got, err := w.mgr.EraseActor(ctx, w.victim.ID, "operator")
	if err != nil || got.Seats != 1 {
		t.Errorf("EraseActor = %+v %v, want the ended seat removed too", got, err)
	}
}

func TestEraseRefusesWhatCannotBeErased(t *testing.T) {
	w := seedErasureWorld(t)
	ctx := context.Background()
	if _, err := w.mgr.EraseActor(ctx, "no-such-actor", "operator"); !errors.Is(err, actor.ErrActorNotFound) {
		t.Errorf("unknown = %v, want ErrActorNotFound", err)
	}
	if _, err := w.mgr.EraseActor(ctx, "  ", "operator"); !errors.Is(err, actor.ErrInvalidActor) {
		t.Errorf("blank = %v, want ErrInvalidActor", err)
	}
	if _, err := w.mgr.EraseActor(ctx, w.victim.ID, " "); !errors.Is(err, actor.ErrRemoverRequired) {
		t.Errorf("no eraser = %v, want ErrRemoverRequired", err)
	}
	if _, err := w.mgr.GetActor(ctx, w.victim.ID); err != nil {
		t.Errorf("a refused erase removed the actor: %v", err)
	}
	if _, err := w.mgr.EraseActor(ctx, w.victim.ID, "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.mgr.EraseActor(ctx, w.victim.ID, "operator"); !errors.Is(err, actor.ErrActorNotFound) {
		t.Errorf("second erase = %v, want ErrActorNotFound", err)
	}
}

func TestEraseRevokesWhatTheActorHeldAsDelegateAndKeepsWhatNamesThemAsSubject(t *testing.T) {
	w := seedErasureWorld(t)
	ctx := context.Background()
	asDelegate := grantKept(t, w.mgr, w.victim.ID, w.bystander.ID, "keeper")
	asSubject := grantKept(t, w.mgr, w.bystander.ID, w.victim.ID, "keeper")
	already := grantKept(t, w.mgr, w.victim.ID, w.bystander.ID, "mentor")
	if _, err := w.mgr.RevokeDelegation(ctx, already.ID, "earlier"); err != nil {
		t.Fatal(err)
	}

	got, err := w.mgr.EraseActor(ctx, w.victim.ID, "operator")
	if err != nil || got.DelegationsRevoked != 1 {
		t.Fatalf("EraseActor = %+v %v, want one delegation revoked", got, err)
	}

	held, _ := w.mgr.ListDelegations(ctx, w.bystander.ID)
	byID := map[string]models.Delegation{}
	for _, d := range held {
		byID[d.ID] = d
	}
	if d := byID[asDelegate.ID]; d.RevokedBy != "operator" || d.RevokedAt == "" {
		t.Errorf("the delegation the actor held = %+v, want it revoked by the eraser", d)
	}
	if d := byID[asSubject.ID]; d.RevokedAt != "" || d.SubjectID != w.victim.ID {
		t.Errorf("the delegation naming the actor as subject = %+v, want it untouched", d)
	}
	if d := byID[already.ID]; d.RevokedBy != "earlier" {
		t.Errorf("an already revoked delegation = %+v, want it as it was", d)
	}
	if _, err := w.mgr.RevokeDelegation(ctx, asSubject.ID, "guardian"); err != nil {
		t.Errorf("the host can still revoke it as its withdrawal note: %v", err)
	}
}

func mustGroupWithMode(t *testing.T, mgr actor.UserManager, name, mode string) actor.Group {
	t.Helper()
	g, err := mgr.CreateGroup(context.Background(), actor.Group{Name: name, JoinMode: mode})
	if err != nil {
		t.Fatal(err)
	}
	return g
}
