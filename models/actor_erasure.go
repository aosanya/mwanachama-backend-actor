package models

type ActorErasure struct {
	ActorID            string `json:"actor_id"`
	Seats              int    `json:"seats"`
	Assignments        int    `json:"assignments"`
	Removals           int    `json:"removals"`
	JoinRequests       int    `json:"join_requests"`
	JoinDecisions      int    `json:"join_decisions"`
	Invitations        int    `json:"invitations"`
	DelegationsRevoked int    `json:"delegations_revoked"`
}
