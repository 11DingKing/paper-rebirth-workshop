package service

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
	"github.com/11DingKing/paper-rebirth-workshop/internal/store"
	"time"
)

type Jobs struct {
	DB          *store.DB
	Jobs        store.JobStore
	Projects    store.ProjectStore
	Materials   store.MaterialStore
	Audits      store.AuditStore
	Idempotency store.IdempotencyStore
}
type CreateJobInput struct {
	ProjectID, MaterialID, IdempotencyKey, RequestID string
	DueAt                                            time.Time
}

func (s Jobs) Create(ctx context.Context, actor domain.User, in CreateJobInput) (domain.RepairJob, error) {
	if err := domain.RequireRole(actor.Role, domain.RoleArtisan, domain.RoleCurator); err != nil {
		return domain.RepairJob{}, err
	}
	if in.IdempotencyKey != "" {
		if old, err := s.Idempotency.Get(ctx, in.IdempotencyKey, actor.ID); err == nil {
			var j domain.RepairJob
			if json.Unmarshal([]byte(old.Response), &j) == nil {
				return j, nil
			}
		}
	}
	p, err := s.Projects.ByID(ctx, in.ProjectID)
	if err != nil {
		return domain.RepairJob{}, err
	}
	if p.OwnerID != actor.ID && actor.Role != domain.RoleCurator {
		return domain.RepairJob{}, domain.ErrForbidden
	}
	var out domain.RepairJob
	err = s.DB.WithTx(ctx, func(tx *sql.Tx) error {
		if err := s.Materials.ReserveTx(ctx, tx, in.MaterialID, 1); err != nil {
			return err
		}
		j, e := s.Jobs.CreateTx(ctx, tx, in.ProjectID, in.MaterialID, in.DueAt)
		if e != nil {
			return e
		}
		if e = s.Audits.AppendTx(ctx, tx, actor.ID, "repair_job", j.ID, "create", "ok", in.RequestID); e != nil {
			return e
		}
		out = j
		if in.IdempotencyKey != "" {
			b, _ := json.Marshal(j)
			h := sha256.Sum256(b)
			if e = s.Idempotency.PutTx(ctx, tx, in.IdempotencyKey, actor.ID, hex.EncodeToString(h[:]), string(b)); e != nil {
				return e
			}
		}
		return nil
	})
	return out, err
}
func (s Jobs) Transition(ctx context.Context, actor domain.User, id string, to domain.JobStatus, version int64, request string) error {
	j, err := s.Jobs.ByID(ctx, id)
	if err != nil {
		return err
	}
	if actor.Role != domain.RoleCurator && j.AssigneeID != actor.ID {
		return domain.ErrForbidden
	}
	if !domain.CanTransition(j.Status, to) {
		return fmt.Errorf("%s to %s: %w", j.Status, to, domain.ErrInvalidState)
	}
	if err = s.Jobs.Transition(ctx, id, j.Status, to, version); err != nil {
		return err
	}
	return s.DB.WithTx(ctx, func(tx *sql.Tx) error {
		return s.Audits.AppendTx(ctx, tx, actor.ID, "repair_job", id, "transition", "ok", request)
	})
}
func (s Jobs) Get(ctx context.Context, id string) (domain.RepairJob, error) {
	return s.Jobs.ByID(ctx, id)
}
func (s Jobs) List(ctx context.Context, status string, limit, offset int) ([]domain.RepairJob, error) {
	return s.Jobs.List(ctx, status, limit, offset)
}
