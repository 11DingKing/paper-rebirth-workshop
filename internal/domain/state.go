package domain

var transitions = map[JobStatus]map[JobStatus]bool{
	JobReceived:       {JobSorting: true},
	JobSorting:        {JobRepairing: true},
	JobRepairing:      {JobQualityPending: true},
	JobQualityPending: {JobReady: true},
	JobReady:          {JobDelivered: true},
}

func CanTransition(from, to JobStatus) bool { return transitions[from][to] }
func ValidateRole(role Role) bool           { return role == RoleArtisan || role == RoleCurator }
func RequireRole(actual Role, allowed ...Role) error {
	for _, role := range allowed {
		if actual == role {
			return nil
		}
	}
	return ErrForbidden
}
