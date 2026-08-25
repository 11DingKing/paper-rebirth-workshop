package domain

import "time"

type Role string

const (
	RoleArtisan Role = "artisan"
	RoleCurator Role = "curator"
)

type User struct {
	ID, Email, PasswordHash string
	Role                    Role
	Active                  bool
	CreatedAt               time.Time
}
type Session struct {
	ID, UserID, TokenHash string
	ExpiresAt             time.Time
	RevokedAt             *time.Time
}
type Project struct {
	ID, Title, Description, OwnerID string
	Status                          string
	CreatedAt, UpdatedAt            time.Time
	Version                         int64
}
type Material struct {
	ID, Name            string
	Available, Reserved int
	CreatedAt           time.Time
	Version             int64
}
type RepairJob struct {
	ID, ProjectID, MaterialID, AssigneeID string
	Status                                JobStatus
	DueAt                                 time.Time
	Version                               int64
	CreatedAt, UpdatedAt                  time.Time
}
type QualityCheck struct {
	ID, JobID, InspectorID string
	Passed                 bool
	Notes                  string
	CreatedAt              time.Time
}
type Delivery struct {
	ID, JobID, Recipient string
	DeliveredAt          time.Time
	ConfirmedBy          string
}
type AuditEvent struct {
	ID, ActorID, EntityType, EntityID, Action, Result, RequestID string
	CreatedAt                                                    time.Time
}
type IdempotencyRecord struct {
	Key, UserID, RequestHash, Response string
	CreatedAt                          time.Time
}

type JobStatus string

const (
	JobReceived       JobStatus = "received"
	JobSorting        JobStatus = "sorting"
	JobRepairing      JobStatus = "repairing"
	JobQualityPending JobStatus = "quality_pending"
	JobReady          JobStatus = "ready"
	JobDelivered      JobStatus = "delivered"
)
