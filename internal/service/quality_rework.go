package service

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/paper-rebirth-workshop/internal/domain"
)

func (s Quality) InspectWithOutcome(ctx context.Context, actor domain.User, jobID string, passed bool, notes string) (domain.QualityCheck, error) {
	if err := domain.RequireRole(actor.Role, domain.RoleCurator); err != nil { return domain.QualityCheck{}, err }
	job, err := s.Jobs.ByID(ctx, jobID)
	if err != nil { return domain.QualityCheck{}, err }
	if job.Status != domain.JobQualityPending { return domain.QualityCheck{}, fmt.Errorf("quality precondition: %w", domain.ErrInvalidState) }
	var check domain.QualityCheck
	err = s.DB.WithTx(ctx, func(tx *sql.Tx) error {
		check, err = s.Checks.CreateTx(ctx, tx, jobID, actor.ID, passed, notes)
		if err != nil { return err }
		return s.Jobs.SetQualityResult(ctx, tx, jobID, passed, job.Version)
	})
	return check, err
}
