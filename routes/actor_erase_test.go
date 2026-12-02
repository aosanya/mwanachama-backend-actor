package routes_test

import (
	"context"
	"net/http"
	"testing"

	mwanachamaactor "github.com/aosanya/mwanachama-backend-actor"
	"github.com/aosanya/mwanachama-backend-actor/models"
	"github.com/aosanya/mwanachama-backend-actor/routes"
)

func TestAnEraseBindsTheEraserFromTheCallerAndReadsTheRefusals(t *testing.T) {
	mgr := newManager(t)
	ctx := context.Background()
	victim, _ := mgr.CreateActor(ctx, mwanachamaactor.Actor{DisplayName: "Erased Person"})
	subject, _ := mgr.CreateActor(ctx, mwanachamaactor.Actor{DisplayName: "Subject"})
	group, _ := mgr.CreateGroup(ctx, mwanachamaactor.Group{Name: "Ward A"})
	kind, _ := mgr.CreateRoleKind(ctx, mwanachamaactor.RoleKind{Name: "Chair", LeadsGroup: true})
	seat, err := mgr.GrantRole(ctx, mwanachamaactor.ActorRoleAssignment{ActorID: victim.ID, GroupID: group.ID, KindID: kind.ID})
	if err != nil {
		t.Fatal(err)
	}
	d, err := mgr.CreateDelegation(ctx, "owner", models.DelegationGrant{DelegateID: victim.ID, SubjectID: subject.ID})
	if err != nil {
		t.Fatal(err)
	}
	srv := newServer(t, routes.RoutesFor(mgr, routes.Mount{Caller: func(context.Context) string { return "operator" }}))

	if status, _ := do(t, srv, http.MethodPost, "/actors/"+victim.ID+"/erase", nil); status != http.StatusConflict {
		t.Fatalf("erase of the only leader = %d, want 409", status)
	}
	if err := mgr.StepDownRole(ctx, seat.ID); err != nil {
		t.Fatal(err)
	}
	status, body := do(t, srv, http.MethodPost, "/actors/"+victim.ID+"/erase", map[string]any{"erased_by": "someone-else"})
	if status != http.StatusOK || body["actor_id"] != victim.ID || body["delegations_revoked"] != float64(1) {
		t.Fatalf("erase = %d %v", status, body)
	}
	held, _ := mgr.ListDelegations(ctx, subject.ID)
	if len(held) != 1 || held[0].ID != d.ID || held[0].RevokedBy != "operator" {
		t.Errorf("the revoker = %+v, want the caller and not the body", held)
	}
	if status, _ := do(t, srv, http.MethodPost, "/actors/"+victim.ID+"/erase", nil); status != http.StatusNotFound {
		t.Fatalf("second erase = %d, want 404", status)
	}
}
