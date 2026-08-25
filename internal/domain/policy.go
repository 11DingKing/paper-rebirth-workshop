package domain

import "time"

type DueWindow struct{ Start, End time.Time }

func (w DueWindow) Valid() bool { return !w.Start.IsZero() && !w.End.IsZero() && w.End.After(w.Start) }
func (w DueWindow) Contains(t time.Time) bool {
	return w.Valid() && !t.Before(w.Start) && t.Before(w.End)
}
func NormalizeStatus(status JobStatus) JobStatus {
	switch status {
	case JobReceived, JobSorting, JobRepairing, JobQualityPending, JobReady, JobDelivered:
		return status
	default:
		return JobReceived
	}
}
func Terminal(status JobStatus) bool { return status == JobDelivered }
func Active(status JobStatus) bool   { return status != JobDelivered }
func NextStatuses(from JobStatus) []JobStatus {
	result := []JobStatus{}
	for to, ok := range transitions[from] {
		if ok {
			result = append(result, to)
		}
	}
	return result
}
func ValidateProjectTitle(title string) bool {
	for _, r := range title {
		if r != ' ' && r != '\n' && r != '\t' {
			return true
		}
	}
	return false
}
func ValidateRecipient(value string) bool { return len(value) >= 2 && len(value) <= 200 }
