# Delegation kind, accepted state and erase of an actor (ISS-306, D-88, D-89)

Builds on [delegations.md](delegations.md). A delegation says one actor may
act for another. Two changes follow from a host that records a standing
relation between two actors as a delegation (D-88): the delegation names what
kind of relation it is and it waits for the delegate to accept it. A third
change, the erase of an actor (D-89), lets a host remove a person from the
module for good.

The module names no domain. Every word below that a host chooses, the kind
above all, comes from the host's agency JSON. Examples here use `keeper`.

## The record gains two fields

| Field | Type | Meaning |
|---|---|---|
| `kind` | string | Free text the agency names, such as `keeper`. Empty when the delegation has no kind. |
| `accepted_at` | timestamp | When the delegate accepted. Empty while the delegation is pending. |

- **The kind is trimmed, at most 64 characters, and may not contain `/`.**
  Anything else fails with `ErrInvalidDelegation` (400). The module keeps no
  list of kinds and attaches no meaning to one. Two kinds are the same kind
  when they are equal after trimming; case counts, so the agency JSON must
  spell the kind the way its callers will.
- **`DelegationGrant` gains `kind`**, an optional field beside the delegate,
  the subject and the end. A grant that names none makes a delegation with no
  kind, as before.
- **A new delegation is pending.** `accepted_at` is stamped only by the accept
  route below. There is no field for who accepted, because only the delegate
  can: the accepter is `delegate_id`.
- **Both fields are in the blueprint and in the Go `Delegation` type**, edited
  together. `accepted_at` is store-owned, so a grant body cannot set it.

## The accept route

`POST /delegations/{delegation_id}/accept`, action `actor.delegation.accept`,
tool `actor_accept_delegation`. The accepting actor is `from: caller`, bound
the way `actor_correct_my_attributes` binds its actor, so a body naming one is
refused. The Go method is `AcceptDelegation(ctx, delegationID, actorID)` and
it returns the delegation with `accepted_at` set.

The caller must be the delegate. The host's `Caller` must therefore return the
actor's id, as it already must for the "my" routes. The checks run in this
order and the first that fails wins:

| Order | Condition | Error | Status |
|---|---|---|---|
| 1 | no such delegation | `ErrDelegationNotFound` | 404 |
| 2 | the caller is not `delegate_id` | `ErrNotTheDelegate` (new) | 403 |
| 3 | it is revoked | `ErrDelegationRevoked` | 409 |
| 4 | it is already accepted | `ErrDelegationAccepted` (new) | 409 |
| 5 | `ends_at` has passed | `ErrDelegationLapsed` (new) | 409 |

The stamp is guarded in the UPDATE's WHERE clause (`accepted_at` empty and
`revoked_at` empty), as the revoke is, so two concurrent accepts cannot both
succeed and an accept cannot land after a revoke.

## Who may create, accept and revoke

- **Create.** The host's gate on `actor.delegation.create` decides who grants.
  `granted_by` is the caller. The module adds no rule. The two actors must
  exist and must differ, as before.
- **Accept.** Only the delegate, enforced by the module (check 2). Nobody can
  accept on someone's behalf, a granter or a staff role included. The host's
  gate on `actor.delegation.accept` may narrow it further but cannot widen it.
- **Revoke.** Unchanged: the host's gate on `actor.delegation.revoke` decides,
  and `revoked_by` is the caller. A pending delegation can be revoked, which
  is how a grant is withdrawn before it is accepted, and the delegate can
  revoke their own, which is how one declines. The record stays either way,
  stamped with who and when. A revoked delegation cannot be accepted.

## The list filtered by kind

`GET /actors/{actor_id}/delegations/kind/{kind}`, action
`actor.delegation.list_of_kind`, tool `actor_list_delegations_of_kind`; Go
method `ListDelegationsOfKind(ctx, actorID, kind)`. It returns what
`ListDelegations` returns, restricted to delegations whose kind equals `kind`:
every one naming the actor as delegate or subject, pending, accepted, revoked
and lapsed ones included, oldest first. A blank kind fails with
`ErrInvalidDelegation`. The unfiltered list is unchanged and still returns
delegations of every kind and of none. It is a separate address, not a query
parameter on the old one, so the Go method `ListDelegations(ctx, actorID)` and
everything calling it stay as they are.

## How a delegation reads

`Delegation.StateAt(now)` is a Go helper that returns one word. The first line
that matches wins:

| State | When |
|---|---|
| `revoked` | `revoked_at` is set, whatever else is true |
| `lapsed` | `ends_at` is set and has passed, accepted or not |
| `pending` | `accepted_at` is empty |
| `accepted` | `accepted_at` is set, and it is not revoked or lapsed |

A host asks "does this actor stand in this relation to that one" as: list the
actor's delegations of the kind, keep those with the actor on the right side
(`delegate_id` or `subject_id`) and the other actor on the other, and look for
one whose state is `accepted`. Revoked and lapsed ones read as no, and so
does a pending one. The revoked record stays in the list, so the host can
show who ended the relation and when.

`ActsFor` is not changed. It stays true for an unrevoked, unlapsed delegation
and reads neither the kind nor `accepted_at`, so everything that called it
before behaves as before. A delegation made before this change has no
`accepted_at` and reads `pending` for ever; nothing is back-filled, because
`ActsFor` does not look at it. A host that wants the accepted state asks
through `StateAt`, not through `ActsFor`.

## Two relations for one subject, one delegate for several subjects

Delegations are independent records and the module counts nothing.

- **Two delegates of one kind for one subject.** Two delegations, same subject
  and kind, different delegates. Each is accepted or revoked on its own. The
  subject has the relation while at least one of them reads `accepted`;
  revoking one leaves the other standing.
- **One delegate of one kind for several subjects.** Several delegations,
  same delegate and kind, different subjects. The delegate's list of that kind
  has one row per subject, and accepting one does not accept the others.
- **The same delegate, subject and kind twice.** Allowed, as before, and
  each record reads on its own. The relation holds while any one is accepted.
  A host that wants one record per relation checks before it creates.

## What a delegation grants

Nothing, in every gate found. The module's own checks are `ActsFor`, which is
a Go method with no address, and the host's gates on the actions
`actor.delegation.*`. A delegation changes none of them.

Checked on 2026-12-02:

- **Auth backend** (`mwanachama-backend-auth`): searched every `.go`, `.json`
  and `.md` file for `delegat`. No match. The auth backend does not read a
  delegation, so a delegation grants nothing there.
- **The hub** (`projects/hub-steward/code/wakala-api`): searched `.go` and
  `.json` files for `delegat` and `ActsFor`. Three files match and none is a
  gate. `internal/apikeys/apikeys.go` has one prose remark about delegated
  per-user authorisation of the API key. `task_due_dates_test.go` and
  `concurrent_create_test.go` post to the actor delegation routes to check
  that they never answer 500 and create under concurrency. No route reads a
  delegation to allow or refuse anything.
- **Other repos in the container** (`.go` and `.json`): no caller of
  `ActsFor`, `CreateDelegation`, `ListDelegations` or the delegation tools
  outside this repo, apart from the agency repo's copy of this repo's
  operations file.

So adding a kind and an accepted state changes no gate. Whoever reads the
accepted state to allow something (the hub's read rule for a person's records,
its export and its withdrawal) does so in its own code, and that code, not the
delegation, is what grants.

## Erase of an actor (D-89)

`POST /actors/{actor_id}/erase`, action `actor.actor.erase`, tool
`actor_erase_actor`; Go method `EraseActor(ctx, actorID, erasedBy)`, with
`erased_by` bound `from: caller`. It removes a person from the module so that
no name, attribute or seat of theirs remains. It returns an `ActorErasure`
with the count removed from each table.

The module has no delete of an actor today, and `unassign_group` ends seats as
an eviction and records a removal against the actor, which keeps the person's
id and a trail of their seats. Erase is the opposite: it keeps no record that
names the actor as the person the record is about.

### What happens in each table

| Table | Rows that name the actor | What erase does |
|---|---|---|
| `actor` | the actor's own row | Deleted for good: name, first and last name, attributes, who set each attribute, code and public code. Their unique attributes, display name and codes are free again. |
| `actor_group_assignment` | `actor_id` | Deleted. |
| `actor_role_assignment` | `actor_id`, active or ended | Deleted, so the seats are gone and not ended. |
| `group_removal` | `actor_id` | Deleted, so no eviction record survives that names them. |
| `group_join_request` | `actor_id` | Deleted, pending ones included. |
| `join_decision` | `actor_id` | Deleted. |
| `group_invitation` | `actor_id` | Deleted. |
| `delegation` | `subject_id` | Left as it is. It holds only ids and is the record the host revokes afterwards as its withdrawal note (D-85). |
| `delegation` | `delegate_id`, live | Revoked, stamped `revoked_by` the caller and the time, so an actor that no longer exists is not left acting for anyone. A record already revoked or lapsed is left as it is. |
| `group` and the rest | none | Untouched: groups, hierarchies, levels, group types, role kinds, translations, populations, code figures. |
| other actors' rows | none | Untouched. |

Columns where the erased actor is the *author* of someone else's record
(`granted_by`, `decided_by`, `removed_by`, `invited_by`, `recorded_by`,
`reviewed_by`, `retired_by`, and `granted_by` on a delegation) are left. Those
rows are about another person or a group, and once the actor's row is gone the
stored id is a bare reference with no name beside it. Listings that join a name
to such an id already show none for an actor that cannot be found.

What lives outside this module is not reached. A host that keeps records
about the actor elsewhere (a catalog, a sign-in secret, files) removes those
before it calls erase, because after erase the actor can no longer be found.
D-89 sets the hub's order: records and files, then the sign-in secret, then the
actor, then the delegation revoked last as the withdrawal note.

### What refuses it

Nothing is changed when it refuses.

| Condition | Error | Status |
|---|---|---|
| the actor id is blank | `ErrInvalidActor` | 400 |
| the actor does not exist, or was already erased | `ErrActorNotFound` | 404 |
| the actor holds an active seat of a kind that leads a group, and no other actor does | `ErrSoleGroupLeader` (new) | 409 |
| `erased_by` is blank | `ErrRemoverRequired` | 400 |

The sole-leader check uses the same rule as `IsGroupLeader`: an active seat
whose role kind leads a group and is not retired. An actor who shares the
leadership of a group with another actor may be erased; the other keeps it.
The refusal leaves it to the host to name a new leader, or to remove the seat
a way the host chooses, before it tries again. A group left with no member
besides the erased actor is not refused; it simply has no members.

Erasing an actor who was already erased answers `ErrActorNotFound`, so a
caller that retries after a lost reply can read 404 as done.

### The order inside the call

One transaction, so a failure leaves everything as it was and there is no
half-erased actor:

1. Find the actor. Not found ends the call.
2. Check the sole-leader rule. A refusal ends the call.
3. Delete the actor's rows in `actor_role_assignment`, `actor_group_assignment`,
   `group_removal`, `group_join_request`, `join_decision` and
   `group_invitation`.
4. Revoke the live delegations naming the actor as delegate.
5. Delete the actor's row last, so nothing is ever left pointing at a person
   who is still there while their rows are half removed.

## Not decided here

- How long a host keeps the withdrawal note, and whether the note lives on the
  delegation or in the custody module (D-85 leaves both to the host).
- Whether `ActsFor` should one day require acceptance for a delegation that
  has a kind. Today it does not, so that nothing that already calls it
  changes.
