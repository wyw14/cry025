package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry025/internal/domain"
)

type VisitService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateVisitInput struct {
	EnterpriseID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.VisitVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewVisitService(repo Repository, clock Clock, ids IDGenerator) *VisitService {
	return &VisitService{repo: repo, clock: clock, ids: ids}
}

func (s *VisitService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateVisitInput, meta RequestMeta) (domain.Visit, error) {
	member, err := s.repo.Membership(ctx, in.EnterpriseID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.Visit{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.Visit{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.EnterpriseID, actorID, "visit.create", idempotencyKey)
	visitID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		visit := domain.Visit{ID: s.ids.New(), EnterpriseID: in.EnterpriseID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.VisitDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateVisit(ctx, visit); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), EnterpriseID: in.EnterpriseID, ActorID: actorID, VisitID: visit.ID, Kind: "visit.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, EnterpriseID: in.EnterpriseID, Action: "visit.create", TargetType: "visit", TargetID: visit.ID, RequestID: meta.RequestID, CreatedAt: now})
		return visit.ID, nil
	})
	if err != nil {
		return domain.Visit{}, err
	}
	return s.repo.VisitByID(ctx, visitID)
}

func (s *VisitService) Transition(ctx context.Context, actorID, visitID string, to domain.VisitStatus, meta RequestMeta) (domain.Visit, error) {
	visit, err := s.repo.VisitByID(ctx, visitID)
	if err != nil {
		return domain.Visit{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Visit{}, err
	}
	member, _ := s.repo.Membership(ctx, visit.EnterpriseID, actorID)
	if !domain.CanEditVisit(actor, visit, &member) || !visit.CanTransition(to) {
		return domain.Visit{}, domain.ErrForbidden
	}
	visit.Status = to
	visit.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateVisit(ctx, visit); err != nil {
		return domain.Visit{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), EnterpriseID: visit.EnterpriseID, ActorID: actorID, VisitID: visit.ID, Kind: "visit." + string(to), CreatedAt: visit.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, EnterpriseID: visit.EnterpriseID, Action: "visit.transition", TargetType: "visit", TargetID: visit.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: visit.UpdatedAt})
	return visit, nil
}
