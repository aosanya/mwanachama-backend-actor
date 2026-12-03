package models

type LinkEndReason string

const (
	LinkEndedByUnlink    LinkEndReason = "unlinked"
	LinkEndedByDeparture LinkEndReason = "departed"
)

type Link struct {
	ID          string        `json:"id"`
	PersonID    string        `json:"person_id"`
	LinkedID    string        `json:"linked_id"`
	Kind        string        `json:"kind"`
	CreatedBy   string        `json:"created_by"`
	CreatedAt   string        `json:"created_at"`
	EndedBy     string        `json:"ended_by"`
	EndedAt     string        `json:"ended_at"`
	EndedReason LinkEndReason `json:"ended_reason"`
}

type LinkRequest struct {
	PersonID string `json:"person_id"`
	LinkedID string `json:"linked_id"`
	Kind     string `json:"kind"`
}

func (l Link) Live() bool { return l.EndedAt == "" }
