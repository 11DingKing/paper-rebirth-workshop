package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
)

type Quality struct {
	DB     *store.DB
	Jobs   store.JobStore
	Checks store.QualityStore
	Audits store.AuditStore
}

func (s Quality) Inspect(ctx context.Context, actor domain.User, jobID string, passed bool, notes, request string) (domain.QualityCheck, error) {
	if err := domain.RequireRole(actor.Role, domain.RoleCurator); err != nil {
		return domain.QualityCheck{}, err
	}
	j, err := s.Jobs.ByID(ctx, jobID)
	if err != nil {
		return domain.QualityCheck{}, err
	}
	if j.Status != domain.JobQualityPending {
		return domain.QualityCheck{}, fmt.Errorf("quality: %w", domain.ErrInvalidState)
	}
	var q domain.QualityCheck
	err = s.DB.WithTx(ctx, func(tx *sql.Tx) error {
		var e error
		q, e = s.Checks.CreateTx(ctx, tx, jobID, actor.ID, passed, notes)
		if e != nil {
			return e
		}
		next := domain.JobQualityPending
		if passed {
			next = domain.JobReady
		}
		if e = s.Jobs.TransitionTx(ctx, tx, jobID, j.Status, next, j.Version); e != nil {
			return e
		}
		return s.Audits.AppendTx(ctx, tx, actor.ID, "quality_check", q.ID, "inspect", "ok", request)
	})
	return q, err
}
