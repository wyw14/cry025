package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry025/internal/domain"
)

type EnterpriseService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewEnterpriseService(repo Repository, clock Clock, ids IDGenerator) *EnterpriseService {
	return &EnterpriseService{repo: repo, clock: clock, ids: ids}
}

func (s *EnterpriseService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.Enterprise, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Enterprise{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.Enterprise{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateEnterprise(ctx, ws); err != nil {
		return domain.Enterprise{}, err
	}
	if err := s.repo.UpsertMembership(ctx, domain.Membership{EnterpriseID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: now}); err != nil {
		return domain.Enterprise{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, EnterpriseID: ws.ID, Action: "enterprise.create", TargetType: "enterprise", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *EnterpriseService) Invite(ctx context.Context, actorID, enterpriseID, email string, role domain.EnterpriseRole, meta RequestMeta) (domain.Invitation, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Invitation{}, err
	}
	member, memberErr := s.repo.Membership(ctx, enterpriseID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	if !domain.CanManageEnterprise(actor, &member) || role == domain.RoleOwner {
		return domain.Invitation{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	invite := domain.Invitation{ID: s.ids.New(), EnterpriseID: enterpriseID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, InvitedBy: actorID, Status: domain.InvitationPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateInvitation(ctx, invite); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, EnterpriseID: enterpriseID, Action: "member.invite", TargetType: "invitation", TargetID: invite.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.Invitation{}, err
	}
	return invite, nil
}

func (s *EnterpriseService) AcceptInvitation(ctx context.Context, actorID, invitationID string) error {
	invite, err := s.repo.InvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}
	user, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if invite.Status != domain.InvitationPending || !now.Before(invite.ExpiresAt) || !strings.EqualFold(invite.Email, user.Email) {
		return domain.ErrInvalidTransition
	}
	invite.Status = domain.InvitationAccepted
	if err := s.repo.UpdateInvitation(ctx, invite); err != nil {
		return err
	}
	return s.repo.UpsertMembership(ctx, domain.Membership{EnterpriseID: invite.EnterpriseID, UserID: actorID, Role: invite.Role, Status: domain.MembershipActive, JoinedAt: now})
}

func (s *EnterpriseService) TransferOwnership(ctx context.Context, actorID, enterpriseID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.Membership(ctx, enterpriseID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.Membership(ctx, enterpriseID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	enterprise, err := s.repo.EnterpriseByID(ctx, enterpriseID)
	if err != nil {
		return err
	}
	enterprise.OwnerID = targetID
	enterprise.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateEnterprise(ctx, enterprise); err != nil {
		return err
	}
	owner.Role = domain.RoleAdmin
	if err := s.repo.UpsertMembership(ctx, owner); err != nil {
		return err
	}
	target.Role = domain.RoleOwner
	if err := s.repo.UpsertMembership(ctx, target); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, EnterpriseID: enterpriseID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}
