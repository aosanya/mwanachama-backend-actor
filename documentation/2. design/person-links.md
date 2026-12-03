# Person links: one person linked to another with a kind (ACT77)

A link joins one person to another and names what it is with a text kind such
as `tutor` or `guardian`. The module knows no kinds: the caller supplies the
word, 1 to 64 characters with no slash, and the same relation serves every
kind. It is many to many, and two people may hold several kinds between them.

## Why it is not a delegation

[delegations.md](delegations.md) already has a kind and an accepted state, but
a delegation is authority: `ActsFor` answers true for any live delegation
whatever its kind, so a link of one kind stored as a delegation would let the
linked person act for the other. A delegation also needs no shared group and
does not end when someone leaves one. A link is a relation without authority,
so it is its own role, `person_link`, and the two do not share a record.

## The record

`person_link`: `person_id` (where the link starts), `linked_id` (where it
points), `kind`, `created_by`, `created_at`, then `ended_by`, `ended_at` and
`ended_reason` (`unlinked` or `departed`), all three empty while it stands.

- **The creator and the ender come from the caller**, as with delegations. A
  body that names either is refused.
- **Both people must exist, differ, and share a group.** Sharing means each
  is registered at, or holds an active seat in, at least one common group.
  Otherwise `ErrNoSharedGroup` (409). A missing kind, a kind with a slash or
  over 64 characters, a missing creator or a link to oneself fails with
  `ErrInvalidLink` (400).
- **Linking the same pair and kind again returns the standing link.** After
  the link has ended, linking again makes a new record; the ended one stays.
- **Unlinking stamps the record and never deletes it.** Ending one twice fails
  with `ErrLinkEnded` (409); an unknown id with `ErrLinkNotFound` (404). The
  guard is in the UPDATE's WHERE clause, so two concurrent ends cannot both
  succeed.

## Operations

| Action | Call | Address |
|---|---|---|
| `actor.link.create` | `LinkPeople` | `POST /links` |
| `actor.link.end` | `UnlinkPeople` | `POST /links/{link_id}/unlink` |
| `actor.link.list_from` | `ListLinksFrom` | `GET /actors/{actor_id}/links?kind=` |
| `actor.link.list_to` | `ListLinksTo` | `GET /actors/{actor_id}/linked-by?kind=` |
| `actor.link.history` | `ListLinkHistory` | `GET /actors/{actor_id}/links/history` |
| `actor.link.end_on_departure` | `EndLinksOnDeparture` | `POST /actors/{actor_id}/links/end-on-departure` |

Both reads list standing links only, oldest first, and take an optional
`kind`. The history read lists standing and ended links on either end.

## Ending on departure

`EndLinksOnDeparture(person)` ends every standing link of that person whose
two ends no longer share a group, with reason `departed`. It runs by itself
after `Deregister` and after any seat ends (`StepDownRole`, `RevokeRole`,
`EndRoleOnEviction`, `EndRoleOnDeparture`), so `LeaveAllGroups` and every
removal reach it. A link survives while any group is still shared, whether
by registration or by seat.

## Who may link: the host's concern

The module adds no role rule. Each address has its own action, so the host's
gate on `actor.link.create` and `actor.link.end` decides who may link and
unlink. Whether a link narrows what the linked person sees is also the host's
decision; this module only stores and reads the relation.
