package mwanachamaactor_test

import (
	"context"
	"errors"
	"testing"

	mwanachamaactor "github.com/aosanya/mwanachama-backend-actor"
	"github.com/aosanya/mwanachama-backend-actor/models"
)

type linkWorld struct {
	mgr    mwanachamaactor.UserManager
	group  mwanachamaactor.Group
	first  mwanachamaactor.Actor
	second mwanachamaactor.Actor
}

func newLinkWorld(t *testing.T) linkWorld {
	t.Helper()
	mgr := newTestManager(t)
	ctx := context.Background()
	w := linkWorld{
		mgr:    mgr,
		group:  mustGroup(t, mgr, "Shared group"),
		first:  mustActor(t, mgr, "First person"),
		second: mustActor(t, mgr, "Second person"),
	}
	for _, a := range []mwanachamaactor.Actor{w.first, w.second} {
		if _, err := mgr.AssignGroup(ctx, mwanachamaactor.ActorGroupAssignment{ActorID: a.ID, GroupID: w.group.ID}); err != nil {
			t.Fatalf("AssignGroup: %v", err)
		}
	}
	return w
}

func (w linkWorld) link(t *testing.T, kind string) models.Link {
	t.Helper()
	l, err := w.mgr.LinkPeople(context.Background(), "caller", models.LinkRequest{PersonID: w.first.ID, LinkedID: w.second.ID, Kind: kind})
	if err != nil {
		t.Fatalf("LinkPeople: %v", err)
	}
	return l
}

func TestALinkReadsBothWaysAndNamesItsKind(t *testing.T) {
	w := newLinkWorld(t)
	ctx := context.Background()
	l := w.link(t, "tutor")
	if l.Kind != "tutor" || l.CreatedBy != "caller" || l.CreatedAt == "" || l.EndedAt != "" {
		t.Fatalf("link = %+v", l)
	}
	from, err := w.mgr.ListLinksFrom(ctx, w.first.ID, "")
	if err != nil || len(from) != 1 || from[0].LinkedID != w.second.ID {
		t.Fatalf("ListLinksFrom = %+v %v", from, err)
	}
	to, err := w.mgr.ListLinksTo(ctx, w.second.ID, "")
	if err != nil || len(to) != 1 || to[0].PersonID != w.first.ID {
		t.Fatalf("ListLinksTo = %+v %v", to, err)
	}
	if got, _ := w.mgr.ListLinksFrom(ctx, w.second.ID, ""); len(got) != 0 {
		t.Errorf("a link runs one way, the other end lists %+v", got)
	}
}

func TestLinkingTheSameKindTwiceKeepsOneLink(t *testing.T) {
	w := newLinkWorld(t)
	first := w.link(t, "tutor")
	again := w.link(t, "tutor")
	if again.ID != first.ID {
		t.Errorf("second link = %s, want the first %s", again.ID, first.ID)
	}
	w.link(t, "guardian")
	from, _ := w.mgr.ListLinksFrom(context.Background(), w.first.ID, "")
	if len(from) != 2 {
		t.Errorf("two kinds between the same people = %d links, want 2", len(from))
	}
	only, _ := w.mgr.ListLinksFrom(context.Background(), w.first.ID, "guardian")
	if len(only) != 1 || only[0].Kind != "guardian" {
		t.Errorf("one kind = %+v", only)
	}
}

func TestOnePersonHasManyLinksBothWays(t *testing.T) {
	w := newLinkWorld(t)
	ctx := context.Background()
	third := mustActor(t, w.mgr, "Third person")
	if _, err := w.mgr.AssignGroup(ctx, mwanachamaactor.ActorGroupAssignment{ActorID: third.ID, GroupID: w.group.ID}); err != nil {
		t.Fatal(err)
	}
	w.link(t, "tutor")
	if _, err := w.mgr.LinkPeople(ctx, "caller", models.LinkRequest{PersonID: w.first.ID, LinkedID: third.ID, Kind: "tutor"}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.mgr.LinkPeople(ctx, "caller", models.LinkRequest{PersonID: third.ID, LinkedID: w.second.ID, Kind: "tutor"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := w.mgr.ListLinksFrom(ctx, w.first.ID, ""); len(got) != 2 {
		t.Errorf("one person to many = %d, want 2", len(got))
	}
	if got, _ := w.mgr.ListLinksTo(ctx, w.second.ID, ""); len(got) != 2 {
		t.Errorf("many to one person = %d, want 2", len(got))
	}
}

func TestPeopleSharingNoGroupCannotBeLinked(t *testing.T) {
	w := newLinkWorld(t)
	stranger := mustActor(t, w.mgr, "Stranger")
	_, err := w.mgr.LinkPeople(context.Background(), "caller", models.LinkRequest{PersonID: w.first.ID, LinkedID: stranger.ID, Kind: "tutor"})
	if !errors.Is(err, mwanachamaactor.ErrNoSharedGroup) {
		t.Fatalf("link without a shared group = %v, want ErrNoSharedGroup", err)
	}
}

func TestASeatInTheGroupCountsAsSharingIt(t *testing.T) {
	w := newLinkWorld(t)
	ctx := context.Background()
	seated := mustActor(t, w.mgr, "Seated person")
	kind, err := w.mgr.CreateRoleKind(ctx, mwanachamaactor.RoleKind{Name: "Helper"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.mgr.GrantRole(ctx, mwanachamaactor.ActorRoleAssignment{ActorID: seated.ID, GroupID: w.group.ID, KindID: kind.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.mgr.LinkPeople(ctx, "caller", models.LinkRequest{PersonID: seated.ID, LinkedID: w.second.ID, Kind: "tutor"}); err != nil {
		t.Fatalf("link through a seat = %v", err)
	}
}

func TestALinkIsRefusedForBadInput(t *testing.T) {
	w := newLinkWorld(t)
	ctx := context.Background()
	cases := map[string]struct {
		by  string
		req models.LinkRequest
		err error
	}{
		"no kind":     {"caller", models.LinkRequest{PersonID: w.first.ID, LinkedID: w.second.ID}, mwanachamaactor.ErrInvalidLink},
		"kind slash":  {"caller", models.LinkRequest{PersonID: w.first.ID, LinkedID: w.second.ID, Kind: "a/b"}, mwanachamaactor.ErrInvalidLink},
		"oneself":     {"caller", models.LinkRequest{PersonID: w.first.ID, LinkedID: w.first.ID, Kind: "tutor"}, mwanachamaactor.ErrInvalidLink},
		"no creator":  {"", models.LinkRequest{PersonID: w.first.ID, LinkedID: w.second.ID, Kind: "tutor"}, mwanachamaactor.ErrInvalidLink},
		"unknown one": {"caller", models.LinkRequest{PersonID: "nobody", LinkedID: w.second.ID, Kind: "tutor"}, mwanachamaactor.ErrActorNotFound},
	}
	for name, c := range cases {
		if _, err := w.mgr.LinkPeople(ctx, c.by, c.req); !errors.Is(err, c.err) {
			t.Errorf("%s = %v, want %v", name, err, c.err)
		}
	}
}

func TestUnlinkingEndsTheLinkAndKeepsItAsHistory(t *testing.T) {
	w := newLinkWorld(t)
	ctx := context.Background()
	l := w.link(t, "tutor")
	ended, err := w.mgr.UnlinkPeople(ctx, l.ID, "remover")
	if err != nil || ended.EndedAt == "" || ended.EndedBy != "remover" || ended.EndedReason != models.LinkEndedByUnlink {
		t.Fatalf("UnlinkPeople = %+v %v", ended, err)
	}
	if got, _ := w.mgr.ListLinksFrom(ctx, w.first.ID, ""); len(got) != 0 {
		t.Errorf("an ended link still reads: %+v", got)
	}
	if got, _ := w.mgr.ListLinksTo(ctx, w.second.ID, ""); len(got) != 0 {
		t.Errorf("an ended link still reads: %+v", got)
	}
	if _, err := w.mgr.UnlinkPeople(ctx, l.ID, "remover"); !errors.Is(err, mwanachamaactor.ErrLinkEnded) {
		t.Errorf("second unlink = %v, want ErrLinkEnded", err)
	}
	if _, err := w.mgr.UnlinkPeople(ctx, "nope", "remover"); !errors.Is(err, mwanachamaactor.ErrLinkNotFound) {
		t.Errorf("unknown unlink = %v, want ErrLinkNotFound", err)
	}
	if again := w.link(t, "tutor"); again.ID == l.ID {
		t.Error("linking again after an unlink must start a new link, not reopen the ended one")
	}
}

func TestALinkEndsWhenTheLinkedPersonLeavesTheGroup(t *testing.T) {
	w := newLinkWorld(t)
	ctx := context.Background()
	w.link(t, "tutor")
	if _, _, err := w.mgr.Deregister(ctx, w.second.ID, w.group.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := w.mgr.ListLinksFrom(ctx, w.first.ID, ""); len(got) != 0 {
		t.Errorf("link survived the learner leaving: %+v", got)
	}
}

func TestALinkSurvivesLeavingOneGroupWhileAnotherIsShared(t *testing.T) {
	w := newLinkWorld(t)
	ctx := context.Background()
	other := mustGroup(t, w.mgr, "Other group")
	for _, a := range []mwanachamaactor.Actor{w.first, w.second} {
		if _, err := w.mgr.AssignGroup(ctx, mwanachamaactor.ActorGroupAssignment{ActorID: a.ID, GroupID: other.ID}); err != nil {
			t.Fatal(err)
		}
	}
	w.link(t, "tutor")
	if _, _, err := w.mgr.Deregister(ctx, w.second.ID, w.group.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := w.mgr.ListLinksFrom(ctx, w.first.ID, ""); len(got) != 1 {
		t.Errorf("link ended though a group is still shared: %+v", got)
	}
}

func TestALinkEndsWhenTheSeatEnds(t *testing.T) {
	w := newLinkWorld(t)
	ctx := context.Background()
	seated := mustActor(t, w.mgr, "Seated person")
	kind, _ := w.mgr.CreateRoleKind(ctx, mwanachamaactor.RoleKind{Name: "Helper"})
	seat, err := w.mgr.GrantRole(ctx, mwanachamaactor.ActorRoleAssignment{ActorID: seated.ID, GroupID: w.group.ID, KindID: kind.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.mgr.LinkPeople(ctx, "caller", models.LinkRequest{PersonID: seated.ID, LinkedID: w.second.ID, Kind: "tutor"}); err != nil {
		t.Fatal(err)
	}
	if err := w.mgr.EndRoleOnDeparture(ctx, seat.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := w.mgr.ListLinksFrom(ctx, seated.ID, ""); len(got) != 0 {
		t.Errorf("link survived the seat ending: %+v", got)
	}
}

func TestEndLinksOnDepartureEndsOnlyLinksWithNoSharedGroup(t *testing.T) {
	w := newLinkWorld(t)
	ctx := context.Background()
	l := w.link(t, "tutor")
	ended, err := w.mgr.EndLinksOnDeparture(ctx, w.second.ID)
	if err != nil || len(ended) != 0 {
		t.Fatalf("EndLinksOnDeparture while sharing = %+v %v, want none", ended, err)
	}
	if err := w.mgr.LeaveAllGroups(ctx, w.second.ID); err != nil {
		t.Fatal(err)
	}
	history, err := w.mgr.ListLinkHistory(ctx, w.first.ID)
	if err != nil || len(history) != 1 || history[0].ID != l.ID || history[0].EndedReason != models.LinkEndedByDeparture {
		t.Fatalf("history = %+v %v", history, err)
	}
	if _, err := w.mgr.EndLinksOnDeparture(ctx, ""); !errors.Is(err, mwanachamaactor.ErrInvalidLink) {
		t.Errorf("no person = %v, want ErrInvalidLink", err)
	}
}
