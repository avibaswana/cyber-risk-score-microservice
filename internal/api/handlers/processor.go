package handlers

import (
	"risk/internal/models"
	db "risk/internal/storage"
	"risk/internal/processing"
	"risk/internal/fetch"
	"log"
	"strconv"
	"sync"
	"time"
)

const workerCount = 10

// processAsset processes a single asset and stores its risk score
func processAsset(assetID string, wg *sync.WaitGroup) {
	defer wg.Done()

	meta, err := socapi.FetchAssetMetadata(assetID)
	if err != nil {
		log.Printf("Failed to fetch metadata for %s: %v", assetID, err)
		return
	}

	vulnScores, err := socapi.FetchAgentVulnerabilities(assetID)
	if err != nil {
		log.Printf("⚠️  No vulnerabilities found for %s. Defaulting sVuln = 0. Error: %v", assetID, err)
		vulnScores = map[string]float64{} //Treat as no vulns
	}

	alerts, err := socapi.FetchAlertsForAsset(assetID)
	if err != nil {
		log.Printf("Failed to fetch alerts for %s: %v", assetID, err)
		return
	}

	cisInt, err := strconv.Atoi(meta.CISScore)
	if err != nil {
		log.Printf("Invalid CISScore %q for asset %s: %v", meta.CISScore, assetID, err)
		cisInt = 0
	}
	sConfig := scoring.GetCIS(cisInt)

	scoringAlerts := make([]scoring.Alert, len(alerts))
	for i, a := range alerts {
		scoringAlerts[i] = scoring.Alert{
			Timestamp: a.Timestamp,
			Severity:  scoring.MapSeverityIntToString(a.Severity),
		}
	}
	sAlerts := scoring.GetSAlerts(scoringAlerts, time.Now())

	mostCritical, avgTop10 := scoring.GetTopVulnScores(vulnScores)
	sVuln := scoring.GetSVuln(mostCritical, avgTop10)

	sAgent := scoring.GetAgentMonitoringScore(meta.AgentStatus, meta.LastKeepAlive)
	risBase := scoring.GetRISBase(sVuln, sConfig, sAgent, sAlerts)

	bizImpactMult := scoring.GetBusinessImpactMultiplier(meta.BusinessImpact)
	netExMult := scoring.GetMNetEx(meta.IPAddress, meta.AssetTypeName)
	hwExpiryMult := scoring.GetHardwareExpiryMultiplier(meta.EndOfLife)

	finalARS, normalizedARS := scoring.GetFinalRiskScore(risBase, bizImpactMult, netExMult, hwExpiryMult)
	riskTier := scoring.GetRiskTier(normalizedARS)

	log.Printf("Asset: %s | Final ARS: %.2f | Normalized: %.2f | Tier: %s\n",
		assetID, finalARS, normalizedARS, riskTier)

	risk := models.RiskScore{
		AssetID:             assetID,
		TopVulnScore:        mostCritical,
		AvgTopVulnScore:     avgTop10,
		NumVulnerabilities:  len(vulnScores),
		SVuln:               sVuln,
		SConfig:             sConfig,
		SAgent:              sAgent,
		SAlerts:             sAlerts,
		RISBase:             risBase,
		BusinessImpactMult:  bizImpactMult,
		NetworkExposureMult: netExMult,
		HardwareExpiryMult:  hwExpiryMult,
		FinalARS:            finalARS,
		NormalizedARS:       normalizedARS,
		RiskTier:            riskTier,
		Timestamp:           time.Now(),
	}

	err = db.StoreRiskScore(risk)
	if err != nil {
		log.Printf("Failed to store risk score for asset %s: %v", assetID, err)
	}
}

// RunRiskScoreRefresh deletes old scores, fetches assets, processes them concurrently and stores new scores
func RunRiskScoreRefresh() {
	log.Println("Starting risk score refresh...")

	err := db.ClearAllRiskScores()
	if err != nil {
		log.Printf("Failed to delete old risk scores: %v", err)
		return
	}

	assetIDs, err := socapi.FetchAllAssetIDs()
	if err != nil {
		log.Printf("Failed to fetch asset IDs: %v", err)
		return
	}

	log.Printf("Processing %d assets concurrently...\n", len(assetIDs))

	jobs := make(chan string, len(assetIDs))
	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		go func() {
			for assetID := range jobs {
				processAsset(assetID, &wg)
			}
		}()
	}

	for _, assetID := range assetIDs {
		wg.Add(1)
		jobs <- assetID
	}
	close(jobs)

	wg.Wait()

	log.Println("Risk score refresh completed.")
}
