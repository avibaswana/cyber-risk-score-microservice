package models

type AgentVulnerabilityResponse struct {
	Agent                string             `json:"agent"`
	Stats                Stats              `json:"stats"`
	VulnerabilitiesScore map[string]float64 `json:"vulnerabilities_score"`
}

type Stats struct {
	AverageBaseScore       float64 `json:"average_base_score"`
	OverallVulnerabilities int     `json:"overall_vulnerabilities"`
	UniqueVulnerabilities  int     `json:"unique_vulnerabilities"`
}
