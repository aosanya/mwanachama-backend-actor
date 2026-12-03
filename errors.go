package mwanachamaactor

import "errors"

var ErrActorNotFound = errors.New("mwanachamaactor: actor not found")

var ErrGroupNotFound = errors.New("mwanachamaactor: group not found")

var ErrInvalidActor = errors.New("mwanachamaactor: invalid actor")

var ErrInvalidGroup = errors.New("mwanachamaactor: invalid group")

var ErrInvalidHierarchy = errors.New("mwanachamaactor: invalid hierarchy")

var ErrInvalidLevel = errors.New("mwanachamaactor: invalid level")

var ErrInvalidRoleKind = errors.New("mwanachamaactor: invalid role kind")

var ErrDuplicateGroupName = errors.New("mwanachamaactor: a group already has this name")

var ErrDuplicateRoleKindName = errors.New("mwanachamaactor: a role kind already has this name")

var ErrDuplicateHierarchyName = errors.New("mwanachamaactor: a hierarchy already has this name")

var ErrDuplicateGroupTypeName = errors.New("mwanachamaactor: a group type of this hierarchy already has this name")

var ErrDuplicateDisplayName = errors.New("mwanachamaactor: another member or a role already has this name")

var ErrDuplicateAttribute = errors.New("mwanachamaactor: attribute value already in use")

var ErrDuplicateID = errors.New("mwanachamaactor: an actor with this id already exists")

var ErrRootCannotMove = errors.New("mwanachamaactor: the root group has no parent, so it cannot be moved")

var ErrParentIsSelf = errors.New("mwanachamaactor: a group cannot be moved under itself")

var ErrParentInSubtree = errors.New("mwanachamaactor: a group cannot be moved beneath its own subtree")

var ErrParentNotFound = errors.New("mwanachamaactor: parent group not found")

var ErrRoleKindNotFound = errors.New("mwanachamaactor: role kind not found")
var ErrDefinitionRoleIDRequired = errors.New("mwanachamaactor: a definition role id is required")

var ErrAssignmentNotFound = errors.New("mwanachamaactor: role assignment not found")

var ErrSeatAlreadyHeld = errors.New("mwanachamaactor: the actor already holds this kind of seat at this group")

var ErrKindHasLiveAssignments = errors.New("mwanachamaactor: role kind still has live assignments")

var ErrApprovalLimitNegative = errors.New("mwanachamaactor: a seat's approval limit cannot be negative")

var ErrOverApprovalLimit = errors.New("mwanachamaactor: the amount is over what this seat may approve")

var ErrSeatEnded = errors.New("mwanachamaactor: the seat has ended, so its limit cannot be changed")

var ErrKindRetired = errors.New("mwanachamaactor: role kind is retired — un-retire it before granting a seat")

var ErrHierarchyNotFound = errors.New("mwanachamaactor: hierarchy not found")

var ErrLevelNotFound = errors.New("mwanachamaactor: level not found")

var ErrLevelWornByGroups = errors.New("mwanachamaactor: this level still carries groups, so it cannot be removed")

var ErrLevelHasRoleKinds = errors.New("mwanachamaactor: this level still carries role kinds, so it cannot be removed")

var ErrGroupTypeNotFound = errors.New("mwanachamaactor: group type not found")

var ErrInvalidGroupType = errors.New("mwanachamaactor: invalid group type")

var ErrGroupTypeWornByGroups = errors.New("mwanachamaactor: this group type still carries groups, so it cannot be removed")

var ErrDuplicateDefaultAnchor = errors.New("mwanachamaactor: hierarchy already has a default anchor level")

var ErrInvalidJoinMode = errors.New("mwanachamaactor: join mode must be open or confirmed")

var ErrInvalidJoinRequest = errors.New("mwanachamaactor: invalid join request")

var ErrJoinMessageTooLong = errors.New("mwanachamaactor: a join request's message is at most 500 characters")

var ErrJoinRequestNotFound = errors.New("mwanachamaactor: join request not found")

var ErrJoinDecisionNotFound = errors.New("mwanachamaactor: join decision not found")

var ErrJoinRequestDecided = errors.New("mwanachamaactor: join request is not pending, so it cannot be decided")

var ErrDeclineReasonTooLong = errors.New("mwanachamaactor: a decline's reason is at most 500 characters")

var ErrQuietDeclineReason = errors.New("mwanachamaactor: a quiet decline tells the actor nothing, so it carries no reason")

var ErrInvalidInvitation = errors.New("mwanachamaactor: invalid invitation")

var ErrInvitationNotFound = errors.New("mwanachamaactor: invitation not found")

var ErrInvitationAnswered = errors.New("mwanachamaactor: invitation is not pending, so it cannot be answered")

var ErrInvitationLapsed = errors.New("mwanachamaactor: invitation has lapsed")

var ErrOutsiderRole = errors.New("mwanachamaactor: the actor holds an outsider role, so it cannot join or be invited to a group")

var ErrAlreadyInGroup = errors.New("mwanachamaactor: the actor is already registered at this group")

var ErrNotGroupLeader = errors.New("mwanachamaactor: only the group's leaders may do this")

var ErrSoleGroupLeader = errors.New("mwanachamaactor: the actor is the only leader of a group")

var ErrInvalidCodeFormat = errors.New("mwanachamaactor: invalid code format")

var ErrInvalidPriority = errors.New("mwanachamaactor: priority must be very_high, high, normal, low or very_low")

var ErrNotInGroup = errors.New("mwanachamaactor: the actor is not registered at this group")

var ErrRemoverRequired = errors.New("mwanachamaactor: a removal names who removed the actor")

var ErrInvalidLanguage = errors.New("mwanachamaactor: a language is a tag such as \"en\" or \"pt-br\"")

var ErrInvalidTranslation = errors.New("mwanachamaactor: a translated name is required")

var ErrTranslationNotFound = errors.New("mwanachamaactor: translation not found")

var ErrReviewerRequired = errors.New("mwanachamaactor: a translation is reviewed by someone")

var ErrNotAnArea = errors.New("mwanachamaactor: the group's level is not an area")

var ErrInvalidPopulation = errors.New("mwanachamaactor: a population figure is zero or more, dated YYYY-MM-DD and names its source")

var ErrPopulationNotFound = errors.New("mwanachamaactor: no population figure recorded for the group")

var ErrInvalidDelegation = errors.New("mwanachamaactor: a delegation names a grantor and two different actors")

var ErrDelegationNotFound = errors.New("mwanachamaactor: delegation not found")

var ErrDelegationRevoked = errors.New("mwanachamaactor: the delegation is already revoked")

var ErrNotTheDelegate = errors.New("mwanachamaactor: only the delegate may accept a delegation")

var ErrDelegationAccepted = errors.New("mwanachamaactor: the delegation is already accepted")

var ErrDelegationLapsed = errors.New("mwanachamaactor: the delegation has lapsed")

var ErrInvalidLink = errors.New("mwanachamaactor: a link names its creator, two different people and a kind")

var ErrLinkNotFound = errors.New("mwanachamaactor: link not found")

var ErrLinkEnded = errors.New("mwanachamaactor: the link has already ended")

var ErrNoSharedGroup = errors.New("mwanachamaactor: two people can be linked only when they share a group")

var ErrConflict = errors.New("mwanachamaactor: another write got there first, try again")

var ErrBoundaryNotAnArea = errors.New("mwanachamaactor: a group boundary must be a Polygon or MultiPolygon")
