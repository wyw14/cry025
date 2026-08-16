package domain

import "time"

type VisitVisibility string

const (
	VisibilityPublic    VisitVisibility = "public"
	VisibilityEnterprise VisitVisibility = "enterprise"
	VisibilityPrivate   VisitVisibility = "private"
)

type VisitStatus string

const (
	VisitDraft     VisitStatus = "draft"
	VisitPublished VisitStatus = "published"
	VisitArchived  VisitStatus = "archived"
)

type Visit struct {
	ID          string         `json:"id"`
	EnterpriseID string         `json:"enterprise_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  VisitVisibility `json:"visibility"`
	Status      VisitStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	VisitID    string    `json:"visit_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c Visit) CanTransition(to VisitStatus) bool {
	switch c.Status {
	case VisitDraft:
		return to == VisitPublished || to == VisitArchived
	case VisitPublished:
		return to == VisitArchived || to == VisitDraft
	case VisitArchived:
		return to == VisitDraft
	default:
		return false
	}
}

func CanViewVisit(actor User, visit Visit, member *Membership) bool {
	if actor.Status != UserActive || visit.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if visit.CreatorID == actor.ID || visit.AssigneeID == actor.ID {
		return true
	}
	switch visit.Visibility {
	case VisibilityPublic:
		return visit.Status == VisitPublished
	case VisibilityEnterprise:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		return member != nil && member.Status == MembershipActive
	default:
		return false
	}
}

func CanEditVisit(actor User, visit Visit, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == visit.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
