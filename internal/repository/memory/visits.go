package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry025/internal/domain"
)

func (s *Store) CreateVisit(ctx context.Context, visit domain.Visit) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.visits[visit.ID]; exists {
		return domain.ErrConflict
	}
	s.visits[visit.ID] = cloneVisit(visit)
	return nil
}

func (s *Store) UpdateVisit(ctx context.Context, visit domain.Visit) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.visits[visit.ID]; !exists {
		return domain.ErrNotFound
	}
	s.visits[visit.ID] = cloneVisit(visit)
	return nil
}

func (s *Store) VisitByID(ctx context.Context, id string) (domain.Visit, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Visit{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	visit, ok := s.visits[id]
	if !ok {
		return domain.Visit{}, domain.ErrNotFound
	}
	return cloneVisit(visit), nil
}

func (s *Store) ListVisits(ctx context.Context, enterpriseID string) ([]domain.Visit, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Visit, 0, len(s.visits))
	for _, visit := range s.visits {
		if visit.EnterpriseID == enterpriseID && visit.DeletedAt == nil {
			items = append(items, cloneVisit(visit))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.visits[comment.VisitID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.VisitID] = append(s.comments[comment.VisitID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, visitID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[visitID]...)
	for i := range items {
		items[i].Mentions = append([]string(nil), items[i].Mentions...)
	}
	return items, nil
}

func (s *Store) AppendActivity(ctx context.Context, activity domain.Activity) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities[activity.EnterpriseID] = append(s.activities[activity.EnterpriseID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, enterpriseID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[enterpriseID]...), nil
}

func (s *Store) AppendAudit(ctx context.Context, audit domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, audit)
	return nil
}

func (s *Store) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits...), nil
}
