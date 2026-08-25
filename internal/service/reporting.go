package service

import (
	"context"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"sort"
)

type Reporting struct {
	Jobs   store.JobStore
	Audits store.AuditStore
}
type Dashboard struct {
	Total    int
	ByStatus map[string]int
	Recent   []domain.AuditEvent
}

func (r Reporting) Dashboard(ctx context.Context, entity string) (Dashboard, error) {
	sum, err := r.Jobs.Summary(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	d := Dashboard{ByStatus: map[string]int{}}
	for _, s := range sum {
		d.Total += s.Count
		d.ByStatus[s.Status] = s.Count
	}
	if entity != "" {
		d.Recent, err = r.Audits.List(ctx, entity)
		if err != nil {
			return Dashboard{}, err
		}
		sort.SliceStable(d.Recent, func(i, j int) bool { return d.Recent[i].CreatedAt.Before(d.Recent[j].CreatedAt) })
	}
	return d, nil
}
func (r Reporting) OwnerCount(ctx context.Context, owner string) (int, error) {
	return r.Jobs.CountByOwner(ctx, owner)
}
