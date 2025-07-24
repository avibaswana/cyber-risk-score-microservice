package scoring

import "fmt"

//CalculateRISBase computes the intrinsic base risk score using provided component scores
func GetRISBase(sVuln, sConig, sAgent, sAlerts float64) float64 {
	
	const (
		wVuln   = 0.4
		wConig  = 0.3
		wAgent  = 0.2
		wAlerts = 0.1
	)

	
	risBase := (wVuln * sVuln) + (wConig * sConig) + (wAgent * sAgent) + (wAlerts * sAlerts)

	return risBase
}


func GetFinalRiskScore(
	risBase, mBizImpact, mNetEx, fExpiry float64,
) (ars float64, arsNormalized float64) {
	//Coefficients
	const (
		alpha = 0.5
		beta  = 0.4
		gamma = 0.1
		maxARS = 28.2 //Max possible value for normalization
	)

	
	multiplier := 1 + alpha*(mBizImpact-1) + beta*(mNetEx-1) + gamma*(fExpiry-1)
	ars = risBase * multiplier

	
	arsNormalized = (ars / maxARS) * 100

	return ars, arsNormalized
}


func GetRiskTier(arsNormalized float64) string {
	switch {
	case arsNormalized <= 30:
		return fmt.Sprintf("🟢 Low")
	case arsNormalized <= 60:
		return fmt.Sprintf("🟡 Medium")
	case arsNormalized <= 80:
		return fmt.Sprintf("🟠 High")
	case arsNormalized <= 100:
		return fmt.Sprintf("🔴 Critical")
	default:
		return fmt.Sprintf("⚪️ Unknown")
	}
}
