package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
)

type Delivery struct {
	DB         *store.DB
	Jobs       store.JobStore
	Checks     store.QualityStore
	Deliveries store.DeliveryStore
	Audits     store.AuditStore
}

func (s Delivery) Confirm(ctx context.Context, actor domain.User, jobID, recipient, request string) (domain.Delivery, error) {
	if err := domain.RequireRole(actor.Role, domain.RoleCurator); err != nil {
		return domain.Delivery{}, err
	}
	j, err := s.Jobs.ByID(ctx, jobID)
	if err != nil {
		return domain.Delivery{}, err
	}
	if j.Status != domain.JobReady {
		return domain.Delivery{}, fmt.Errorf("delivery: %w", domain.ErrInvalidState)
	}
	q, err := s.Checks.Latest(ctx, jobID)
	if err != nil || !q.Passed {
		return domain.Delivery{}, domain.ErrInvalidState
	}
	var d domain.Delivery
	err = s.DB.WithTx(ctx, func(tx *sql.Tx) error {
		var e error
		d, e = s.Deliveries.CreateTx(ctx, tx, jobID, recipient, actor.ID)
		if e != nil {
			return e
		}
		if e = s.Jobs.TransitionTx(ctx, tx, jobID, j.Status, domain.JobDelivered, j.Version); e != nil {
			return e
		}
		return s.Audits.AppendTx(ctx, tx, actor.ID, "delivery", d.ID, "confirm", "ok", request)
	})
	return d, err
}
