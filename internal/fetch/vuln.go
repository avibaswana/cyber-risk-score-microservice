package socapi

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
	"risk/internal/models"
	"strings"
	"log"
)

func FetchAgentVulnerabilities(agentID string) (map[string]float64, error) {
	tryIDs := []string{strings.ToUpper(agentID), strings.ToLower(agentID)}
	var lastErr error

	for _, id := range tryIDs {
		vulns, err := fetchVulnsInternal(id)
		if err == nil {
			// Always return, even if empty map
			return vulns, nil
		}
		lastErr = err
	}

	return map[string]float64{}, fmt.Errorf("all casing variants failed: %v", lastErr)
}

// internal helper function to avoid repeating logic
func fetchVulnsInternal(agentID string) (map[string]float64, error) {
	
	baseURL := os.Getenv("AGENT_API_BASE_URL")
	cookieVal := os.Getenv("SOC_SESSION_COOKIE")

	if baseURL == "" || cookieVal == "" {
		return nil, fmt.Errorf("AGENT_API_BASE_URL or SOC_SESSION_COOKIE not set")
	}

	url := fmt.Sprintf("%sapi/v1/agentvulnerability/%s", baseURL, agentID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	refererURL := os.Getenv("SOC_REFERER_URL")
	if refererURL == "" {
		refererURL = "https://example.com/"
	}
	
	req.Header.Set("Cookie", cookieVal)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Referer", refererURL)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36")


	client := &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("non-200 response (%d): %s", resp.StatusCode, string(body))
	}

	var parsed models.AgentVulnerabilityResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	// Debug log to see what's coming in
	log.Printf("Vulnerabilities fetched for %s: %d scores, overall vulns: %d, avg score: %.2f",
		agentID, len(parsed.VulnerabilitiesScore), parsed.Stats.OverallVulnerabilities, parsed.Stats.AverageBaseScore)

	// Fallback if vulnerability scores map is empty but stats say vulns exist
	if len(parsed.VulnerabilitiesScore) == 0 && parsed.Stats.OverallVulnerabilities > 0 {
		log.Printf("⚠️ Fallback: Using average_base_score for %s due to empty vulnerabilities_score map", agentID)
		return map[string]float64{
			"fallback_avg_score": parsed.Stats.AverageBaseScore,
		}, nil
	}

	return parsed.VulnerabilitiesScore, nil
}
