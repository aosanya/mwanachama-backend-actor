package models

type DelegationState string

const (
	DelegationPending  DelegationState = "pending"
	DelegationAccepted DelegationState = "accepted"
	DelegationRevoked  DelegationState = "revoked"
	DelegationLapsed   DelegationState = "lapsed"
)

type Delegation struct {
	ID         string `json:"id"`
	DelegateID string `json:"delegate_id"`
	SubjectID  string `json:"subject_id"`
	Kind       string `json:"kind"`
	GrantedBy  string `json:"granted_by"`
	GrantedAt  string `json:"granted_at"`
	AcceptedAt string `json:"accepted_at"`
	EndsAt     string `json:"ends_at"`
	RevokedBy  string `json:"revoked_by"`
	RevokedAt  string `json:"revoked_at"`
}

type DelegationGrant struct {
	DelegateID string `json:"delegate_id"`
	SubjectID  string `json:"subject_id"`
	Kind       string `json:"kind"`
	EndsAt     string `json:"ends_at"`
}

func (d Delegation) LiveAt(now string) bool {
	return d.RevokedAt == "" && (d.EndsAt == "" || now < d.EndsAt)
}

func (d Delegation) StateAt(now string) DelegationState {
	switch {
	case d.RevokedAt != "":
		return DelegationRevoked
	case d.EndsAt != "" && now >= d.EndsAt:
		return DelegationLapsed
	case d.AcceptedAt == "":
		return DelegationPending
	default:
		return DelegationAccepted
	}
}
