package memory

import (
	"context"
	"errors"

	"github.com/wyw14/cry025/internal/domain"
)

func (s *Store) CreateEnterprise(ctx context.Context, ws domain.Enterprise) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.enterprises[ws.ID]; exists {
		return domain.ErrConflict
	}
	s.enterprises[ws.ID] = ws
	return nil
}

func (s *Store) UpdateEnterprise(ctx context.Context, ws domain.Enterprise) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.enterprises[ws.ID]; !exists {
		return domain.ErrNotFound
	}
	s.enterprises[ws.ID] = ws
	return nil
}

func (s *Store) EnterpriseByID(ctx context.Context, id string) (domain.Enterprise, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Enterprise{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ws, ok := s.enterprises[id]
	if !ok {
		return domain.Enterprise{}, domain.ErrNotFound
	}
	return ws, nil
}

func (s *Store) ListEnterprises(ctx context.Context) ([]domain.Enterprise, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Enterprise, 0, len(s.enterprises))
	for _, ws := range s.enterprises {
		items = append(items, ws)
	}
	return items, nil
}

func (s *Store) UpsertMembership(ctx context.Context, member domain.Membership) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	if fail && member.Role == domain.RoleOwner {
		return errors.New("simulated membership update failure")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.members[member.EnterpriseID] == nil {
		s.members[member.EnterpriseID] = map[string]domain.Membership{}
	}
	s.members[member.EnterpriseID][member.UserID] = member
	return nil
}

func (s *Store) Membership(ctx context.Context, enterpriseID, userID string) (domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Membership{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	member, ok := s.members[enterpriseID][userID]
	if !ok {
		return domain.Membership{}, domain.ErrNotFound
	}
	return member, nil
}

func (s *Store) ListMemberships(ctx context.Context, enterpriseID string) ([]domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Membership, 0, len(s.members[enterpriseID]))
	for _, member := range s.members[enterpriseID] {
		items = append(items, member)
	}
	return items, nil
}

func (s *Store) TransferOwnership(ctx context.Context, enterpriseID, fromID, toID string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	ws, ok := s.enterprises[enterpriseID]
	if !ok {
		return domain.ErrNotFound
	}
	from, fromOK := s.members[enterpriseID][fromID]
	to, toOK := s.members[enterpriseID][toID]
	if !fromOK || !toOK || ws.OwnerID != fromID {
		return domain.ErrInvalidTransition
	}
	ws.OwnerID = toID
	s.enterprises[enterpriseID] = ws
	if fail {
		return errors.New("simulated transaction failure")
	}
	from.Role = domain.RoleAdmin
	to.Role = domain.RoleOwner
	s.members[enterpriseID][fromID] = from
	s.members[enterpriseID][toID] = to
	return nil
}

func (s *Store) CreateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := s.wait(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; exists {
		return domain.ErrConflict
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) InvitationByID(ctx context.Context, id string) (domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Invitation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	invite, ok := s.invites[id]
	if !ok {
		return domain.Invitation{}, domain.ErrNotFound
	}
	return invite, nil
}

func (s *Store) UpdateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; !exists {
		return domain.ErrNotFound
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) ListInvitations(ctx context.Context, enterpriseID string) ([]domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.Invitation{}
	for _, invite := range s.invites {
		if invite.EnterpriseID == enterpriseID {
			items = append(items, invite)
		}
	}
	return items, nil
}
