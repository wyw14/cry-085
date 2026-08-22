package report

import "time"

type ComplianceReport struct {
	RepositoryID   string
	TemplateID     string
	GeneratedAt    time.Time
	Branches       int
	OpenRequests   int
	BlockedReasons []string
	Exceptions     int
	Score          int
}

func (r ComplianceReport) Healthy() bool { return r.Score >= 80 && len(r.BlockedReasons) == 0 }
