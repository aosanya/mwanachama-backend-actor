package routes_test

import (
	"context"
	"net/http"
	"testing"

	mwanachamaactor "github.com/aosanya/mwanachama-backend-actor"
	"github.com/aosanya/mwanachama-backend-actor/routes"
)

func TestAnAcceptBindsTheDelegateFromTheCallerAndAListFiltersByKind(t *testing.T) {
	mgr := newManager(t)
	ctx := context.Background()
	delegate, _ := mgr.CreateActor(ctx, mwanachamaactor.Actor{DisplayName: "Delegate"})
	subject, _ := mgr.CreateActor(ctx, mwanachamaactor.Actor{DisplayName: "Subject"})

	granter := newServer(t, routes.RoutesFor(mgr, routes.Mount{Caller: func(context.Context) string { return "granter" }}))
	status, body := do(t, granter, http.MethodPost, "/delegations", map[string]any{
		"delegate_id": delegate.ID, "subject_id": subject.ID, "kind": "keeper",
	})
	if status != http.StatusOK || body["kind"] != "keeper" || body["accepted_at"] != "" {
		t.Fatalf("grant = %d %v, want a pending delegation of kind keeper", status, body)
	}
	id, _ := body["id"].(string)

	if status, _ := do(t, granter, http.MethodPost, "/delegations/"+id+"/accept", nil); status != http.StatusForbidden {
		t.Fatalf("accept by someone else = %d, want 403", status)
	}

	asDelegate := newServer(t, routes.RoutesFor(mgr, routes.Mount{Caller: func(context.Context) string { return delegate.ID }}))
	status, body = do(t, asDelegate, http.MethodPost, "/delegations/"+id+"/accept", map[string]any{"actor_id": subject.ID})
	if status != http.StatusOK || body["accepted_at"] == "" {
		t.Fatalf("accept = %d %v", status, body)
	}
	if status, _ := do(t, asDelegate, http.MethodPost, "/delegations/"+id+"/accept", nil); status != http.StatusConflict {
		t.Fatalf("second accept = %d, want 409", status)
	}
	if status, _ := do(t, asDelegate, http.MethodPost, "/delegations/nope/accept", nil); status != http.StatusNotFound {
		t.Fatalf("unknown accept = %d, want 404", status)
	}

	status, _, kept := getList(t, asDelegate, "/actors/"+subject.ID+"/delegations/kind/keeper", nil)
	if status != http.StatusOK || len(kept) != 1 || kept[0]["id"] != id {
		t.Fatalf("list of kind keeper = %d %v", status, kept)
	}
	status, _, none := getList(t, asDelegate, "/actors/"+subject.ID+"/delegations/kind/mentor", nil)
	if status != http.StatusOK || len(none) != 0 {
		t.Fatalf("list of an unused kind = %d %v", status, none)
	}
}
