package models

import "time"

type RiskScore struct {
	AssetID              string    `bson:"asset_id"`
	TopVulnScore         float64   `bson:"top_vuln_score"`
	AvgTopVulnScore      float64   `bson:"avg_top_vuln_score"`
	NumVulnerabilities   int       `bson:"num_vulnerabilities"`
	SVuln                float64   `bson:"s_vuln"`
	SConfig              float64   `bson:"s_config"`
	SAgent               float64   `bson:"s_agent"`
	SAlerts              float64   `bson:"s_alerts"`
	RISBase              float64   `bson:"ris_base"`
	BusinessImpactMult   float64   `bson:"business_impact_mult"`
	NetworkExposureMult  float64   `bson:"network_exposure_mult"`
	HardwareExpiryMult   float64   `bson:"hardware_expiry_mult"`
	FinalARS             float64   `bson:"final_ars"`
	NormalizedARS        float64   `bson:"normalized_ars"`
	RiskTier             string    `bson:"risk_tier"`
	Timestamp            time.Time `bson:"timestamp"`
}


