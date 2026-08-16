package domain

import "time"

type Activity struct {
	ID          string         `json:"id"`
	EnterpriseID string         `json:"enterprise_id"`
	ActorID     string         `json:"actor_id"`
	VisitID      string         `json:"visit_id,omitempty"`
	Kind        string         `json:"kind"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type AuditEvent struct {
	ID          string         `json:"id"`
	ActorID     string         `json:"actor_id"`
	EnterpriseID string         `json:"enterprise_id,omitempty"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Stats struct {
	Users         int            `json:"users"`
	Enterprises    int            `json:"active_enterprises"`
	Published     int            `json:"published_visits"`
	Comments      int            `json:"comments"`
	Recent30Days  map[string]int `json:"recent_30_days"`
	VisibleVisits  int            `json:"visible_visits"`
	PrivateHidden int            `json:"-"`
}
