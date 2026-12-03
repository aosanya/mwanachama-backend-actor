package routes_test

import (
	"context"
	"net/http"
	"testing"

	mwanachamaactor "github.com/aosanya/mwanachama-backend-actor"
	"github.com/aosanya/mwanachama-backend-actor/routes"
)

func TestALinkIsMadeReadBothWaysAndEnded(t *testing.T) {
	mgr := newManager(t)
	ctx := context.Background()
	g, _ := mgr.CreateGroup(ctx, mwanachamaactor.Group{Name: "Shared"})
	a, _ := mgr.CreateActor(ctx, mwanachamaactor.Actor{DisplayName: "First"})
	b, _ := mgr.CreateActor(ctx, mwanachamaactor.Actor{DisplayName: "Second"})
	c, _ := mgr.CreateActor(ctx, mwanachamaactor.Actor{DisplayName: "Third"})
	for _, x := range []mwanachamaactor.Actor{a, b} {
		if _, err := mgr.AssignGroup(ctx, mwanachamaactor.ActorGroupAssignment{ActorID: x.ID, GroupID: g.ID}); err != nil {
			t.Fatal(err)
		}
	}
	srv := newServer(t, routes.RoutesFor(mgr, routes.Mount{
		Caller: func(context.Context) string { return "creator" },
	}))

	if status, _ := do(t, srv, http.MethodPost, "/links", map[string]any{
		"person_id": a.ID, "linked_id": c.ID, "kind": "tutor",
	}); status != http.StatusConflict {
		t.Fatalf("link without a shared group = %d, want 409", status)
	}
	status, body := do(t, srv, http.MethodPost, "/links", map[string]any{
		"person_id": a.ID, "linked_id": b.ID, "kind": "tutor",
	})
	if status != http.StatusOK || body["created_by"] != "creator" || body["kind"] != "tutor" {
		t.Fatalf("link = %d %v", status, body)
	}
	id, _ := body["id"].(string)
	if status, _ := do(t, srv, http.MethodGet, "/actors/"+a.ID+"/links?kind=tutor", nil); status != http.StatusOK {
		t.Fatalf("list from = %d", status)
	}
	if status, _ := do(t, srv, http.MethodGet, "/actors/"+b.ID+"/linked-by", nil); status != http.StatusOK {
		t.Fatalf("list to = %d", status)
	}
	if status, body := do(t, srv, http.MethodPost, "/links/"+id+"/unlink", nil); status != http.StatusOK || body["ended_by"] != "creator" {
		t.Fatalf("unlink = %d %v", status, body)
	}
	if status, _ := do(t, srv, http.MethodPost, "/links/"+id+"/unlink", nil); status != http.StatusConflict {
		t.Fatalf("second unlink = %d, want 409", status)
	}
}
