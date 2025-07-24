package scoring

import (
	"math"
	"time"
)


var severityWeights = map[string]float64{
	"CRITICAL": 5.0,
	"HIGH":     3.0,
	"MEDIUM":   1.0,
	"LOW":      0.5,
	"INFO":     0.0,
}


type Alert struct {
	Timestamp time.Time 
	Severity  string    
}


func GetSAlerts(alerts []Alert, now time.Time) float64 {
	const (
		lambda = 0.0495 
		k      = 2.0    
	)

	totalWeighted := 0.0

	for _, alert := range alerts {
		ageDays := now.Sub(alert.Timestamp).Hours() / 24.0
		decay := math.Exp(-lambda * ageDays)

		weight, ok := severityWeights[alert.Severity]
		if !ok {
			weight = 0.0 
		}

		totalWeighted += weight * decay
	}

	sAlerts := math.Log2(1 + totalWeighted) * k
	if sAlerts > 10.0 {
		sAlerts = 10.0
	}

	return sAlerts
	
}

func MapSeverityIntToString(sev int) string {
	switch sev {
	case 4:
		return "CRITICAL"
	case 3:
		return "HIGH"
	case 2:
		return "MEDIUM"
	case 1:
		return "LOW"
	default:
		return "INFO"
	}
}


