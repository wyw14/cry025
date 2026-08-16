package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry025/internal/domain"
)

type DiscoveryService struct {
	repo Repository
}

func NewDiscoveryService(repo Repository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Search(ctx context.Context, actorID, enterpriseID string, filter SearchFilter) ([]domain.Visit, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, enterpriseID, actorID)
	visits, err := s.repo.ListVisits(ctx, enterpriseID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	visible := make([]domain.Visit, 0, len(visits))
	for _, visit := range visits {
		if !domain.CanViewVisit(actor, visit, &member) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(visit.Title+" "+visit.Body), query) {
			continue
		}
		if filter.AuthorID != "" && visit.CreatorID != filter.AuthorID {
			continue
		}
		if filter.Status != "" && visit.Status != filter.Status {
			continue
		}
		if filter.From != nil && visit.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && visit.CreatedAt.After(*filter.To) {
			continue
		}
		if len(filter.Tags) > 0 && !containsAll(visit.Tags, filter.Tags) {
			continue
		}
		visible = append(visible, visit)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if filter.Sort == "priority" {
			return visible[i].Priority > visible[j].Priority
		}
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(visible) {
		return []domain.Visit{}, nil
	}
	end := start + size
	if end > len(visible) {
		end = len(visible)
	}
	return visible[start:end], nil
}

func (s *DiscoveryService) RecentActivity(ctx context.Context, actorID, enterpriseID string) ([]domain.Activity, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, enterpriseID, actorID)
	items, err := s.repo.ListActivities(ctx, enterpriseID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Activity, 0, len(items))
	for _, item := range items {
		if item.VisitID == "" {
			visible = append(visible, item)
			continue
		}
		visit, err := s.repo.VisitByID(ctx, item.VisitID)
		if err == nil && domain.CanViewVisit(actor, visit, &member) {
			visible = append(visible, item)
		}
	}
	return visible, nil
}

func (s *DiscoveryService) EnterpriseStats(ctx context.Context, actorID, enterpriseID string, now time.Time) (domain.Stats, error) {
	visits, err := s.Search(ctx, actorID, enterpriseID, SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Recent30Days: map[string]int{}, VisibleVisits: len(visits)}
	for _, visit := range visits {
		if visit.Status == domain.VisitPublished {
			stats.Published++
		}
		if visit.CreatedAt.After(now.AddDate(0, 0, -30)) {
			stats.Recent30Days[visit.CreatedAt.Format("2006-01-02")]++
		}
		comments, err := s.repo.ListComments(ctx, visit.ID)
		if err == nil {
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, item := range have {
		set[strings.ToLower(item)] = struct{}{}
	}
	for _, item := range want {
		if _, ok := set[strings.ToLower(item)]; !ok {
			return false
		}
	}
	return true
}
