package socapi

import (
	"encoding/json"
	"fmt"
	"io"
	
	"net/http"
	"os"
	"time"
	"crypto/tls"
)


type Alert struct {
	AssetID   string    `json:"assetId"`
	Severity  int       `json:"severity"`
	Timestamp time.Time `json:"timestamp"`
}


type AlertResponse struct {
	Events []Alert `json:"events"`
}


func FetchAlertsForAsset(assetID string) ([]Alert, error) {
	baseURL := os.Getenv("ALERT_API_BASE_URL") 
	cookie := os.Getenv("SOC_SESSION_COOKIE")


	if baseURL == "" || cookie == "" {
		return nil, fmt.Errorf("missing ALERT_API_BASE_URL or SOC_SESSION_COOKIE")
	}

	endpoint := fmt.Sprintf("%s/api/alerts", baseURL)

	now := time.Now().UTC()
	start := now.AddDate(0, 0, -7)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	//Query parameters
	q := req.URL.Query()
	q.Add("userId", "All")
	q.Add("tab", "2")
	q.Add("searchText", assetID)
	q.Add("startDate", start.Format(time.RFC3339))
	q.Add("endDate", now.Format(time.RFC3339))
	req.URL.RawQuery = q.Encode()

	 
	req.Header.Set("Accept", "application/json")
		req.Header.Set("Cookie", cookie)

	//HTTP client with TLS skip
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("non-200 response (%d): %s", resp.StatusCode, string(body))
	}

	var parsed AlertResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}

	return parsed.Events, nil
}

