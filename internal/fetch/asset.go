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
)

var httpClient = &http.Client{
	Timeout: 30 * time.Second,
	Transport: &http.Transport{
		TLSClientConfig:   &tls.Config{InsecureSkipVerify: true},
		ForceAttemptHTTP2: false,
	},
}

// FetchAssetMetadata fetches detailed asset info by asset ID
func FetchAssetMetadata(assetID string) (*models.AssetMetadata, error) {
	baseURL := os.Getenv("ASSET_API_BASE_URL")
	cookie := os.Getenv("SOC_SESSION_COOKIE")
	if baseURL == "" || cookie == "" {
		return nil, fmt.Errorf("missing ASSET_API_BASE_URL or SOC_SESSION_COOKIE")
	}

	url := fmt.Sprintf("%s/assetDetails/%s", baseURL, assetID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Cookie", cookie)
	req.Header.Set("User-Agent", "curl/8.13.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("non-200 response (%d): %s", resp.StatusCode, string(body))
	}

	var parsed models.AssetAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("error decoding asset metadata: %w", err)
	}

	if len(parsed.Data.Data) == 0 {
		return nil, fmt.Errorf("no asset data found for ID %s", assetID)
	}

	return &parsed.Data.Data[0], nil
}

// FetchAllAssetIDs fetches all asset IDs via agent API
func FetchAllAssetIDs() ([]string, error) {
	baseURL := os.Getenv("AGENT_API_BASE_URL")
	cookie := os.Getenv("SOC_SESSION_COOKIE")
	if baseURL == "" || cookie == "" {
		return nil, fmt.Errorf("missing AGENT_API_BASE_URL or SOC_SESSION_COOKIE")
	}

	var allAssetIDs []string
	page := 1
	pageSize := 50

	for {
		url := fmt.Sprintf("%s/api/v1/agents?page=%d&pageSize=%d", baseURL, page, pageSize)

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Cookie", cookie)
		req.Header.Set("User-Agent", "curl/8.13.0")

		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("request error: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("non-200 response (%d): %s", resp.StatusCode, string(body))
		}

		var parsed struct {
			Agents []struct {
				Name string `json:"name"`
			} `json:"agents"`
			Total int `json:"total"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
			return nil, fmt.Errorf("error decoding agents response: %w", err)
		}

		for _, agent := range parsed.Agents {
			if agent.Name != "" {
				allAssetIDs = append(allAssetIDs, agent.Name)
			}
		}

		if len(allAssetIDs) >= parsed.Total {
			break
		}
		page++
	}

	return allAssetIDs, nil
}

