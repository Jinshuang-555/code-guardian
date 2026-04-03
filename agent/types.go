package agent

// ReviewJob is the input to the Code Guardian agent.
// In Java terms, think of this as a data class.
type ReviewJob struct {
	JobID      string
	PRNumber   int
	Repository string
	Diff       string // the raw git diff
	Author     string
}

// RiskLevel is an enum-like type — Go's way of doing enums
type RiskLevel string

const (
	RiskLow    RiskLevel = "low"
	RiskMedium RiskLevel = "medium"
	RiskHigh   RiskLevel = "high"
)

// Finding is a single issue the agent identified
type Finding struct {
	Severity    RiskLevel
	Category    string // e.g. "sql-injection", "secrets-exposure"
	Description string
	LineNumber  int
	Suggestion  string
}

// ReviewResult is the agent's output
type ReviewResult struct {
	JobID       string
	OverallRisk RiskLevel
	Findings    []Finding // slice — like a Java List<Finding>
	Summary     string
	Confidence  float64 // 0.0 - 1.0
}
