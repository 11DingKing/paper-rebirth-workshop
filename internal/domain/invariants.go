package domain

import "time"

func ValidJob(job RepairJob) bool {
	return job.ID != "" && job.ProjectID != "" && job.MaterialID != "" && job.DueAt.After(job.CreatedAt)
}
func ValidSession(s Session, now time.Time) bool {
	return s.ID != "" && s.UserID != "" && s.TokenHash != "" && s.RevokedAt == nil && now.Before(s.ExpiresAt)
}
func ValidMaterial(m Material) bool {
	return m.ID != "" && m.Available >= 0 && m.Reserved >= 0 && m.Available+m.Reserved >= 0
}
func ValidAudit(a AuditEvent) bool {
	return a.ID != "" && a.EntityType != "" && a.EntityID != "" && a.Action != "" && a.RequestID != ""
}
func ValidQuality(q QualityCheck) bool {
	return q.ID != "" && q.JobID != "" && q.InspectorID != "" && q.Notes != ""
}
func ValidDelivery(d Delivery) bool {
	return d.ID != "" && d.JobID != "" && d.Recipient != "" && !d.DeliveredAt.IsZero()
}
func RemainingMaterial(m Material) int {
	if m.Available < 0 {
		return 0
	}
	return m.Available
}
func IsDue(job RepairJob, now time.Time) bool { return !now.Before(job.DueAt) }
func CanEditProject(p Project, actor User) bool {
	return actor.Role == RoleCurator || p.OwnerID == actor.ID
}
