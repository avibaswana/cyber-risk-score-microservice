
#  Base Risk Scoring Service

This Go-based service calculates and stores risk scores for IT assets in a Security Operations Center (SOC) environment. The score quantifies each asset’s cybersecurity risk by evaluating its vulnerabilities, configuration, alert activity, monitoring status, and business impact.

---

##  Features

-  Computes detailed **multi-dimensional asset risk scores**
-  Scheduled refresh via **cron job** every 15 minutes
-  **REST API** to fetch latest asset risk scores
-  Persists computed risk scores in **MongoDB**
-  Handles missing vulnerability data gracefully (sets defaults)
-  Uses **concurrent workers** for efficient processing

---

##  Risk Score Composition

Each asset’s risk score is calculated using:

| Component        | Description |
|------------------|-------------|
| `sVuln`          | Vulnerability risk (critical and top 10 average) |
| `sConfig`        | CIS-based configuration hardening |
| `sAgent`         | Monitoring status and last keepalive timestamp |
| `sAlerts`        | Recent security alerts (volume & severity) |
| `RISBase`        | Intrinsic risk score (from above factors) |
| `BusinessImpact` | Criticality of asset to business |
| `NetExposure`    | Network exposure based on IP range & asset type |
| `HWExpiry`       | Hardware end-of-life multiplier |
| `FinalARS`       | Final asset risk score |
| `NormalizedARS`  | Risk score normalized to [0, 100] scale |
| `RiskTier`       | Risk categorization (Low / Medium / High / Critical) |

---

##  Directory Structure

```
risk/
│
├── cmd/
│   └── main.go                            # Entry point: initializes MongoDB, and API server and calls cron.go
│
├── internal/
│   ├── api/
│   │   ├── handlers/
│   │       ├── risk.go                    # Handles /api/v1/risk-scores 
│   │       └── processor.go               # Manages concurrent asset processing and score refresh
│   │
│   ├── fetch/
│   │   ├── assets.go                      # Fetch asset metadata (hostname, IP, business impact)
│   │   ├── vulnerabilities.go             # Get vulnerabilities and scores for agents
│   │   ├── alerts.go                      # Fetch alert count and severity for asset
│   │   
│   │
│   ├── models/
│   │   ├── asset.go                       # Data model for asset metadata
│   │   ├── agent_vuln.go                  # Vulnerability structure
│   │   ├── riskScore.go                   # Risk score model to be stored in MongoDB
│   │   
│   │
│   ├── processing/
│   │   ├── agentprocessing.go             # Agent-specific scoring logic
│   │   ├── vulnerabilityProcessing.go     # Top 10 and most severe vuln calculations
│   │   ├── alertprocessing.go             # Alert normalization, scoring
│   │   └── riskProcessing.go              # Final ARS computation, normalization, tier mapping
│   │
│   ├── scheduler/
│   │   └── cron.go                        # Cron job setup to run scoring every 15 minutes, calls processor.go
│   │
│   └── storage/
│       └── mongo.go                       # MongoDB insert/update logic
│
├── .env                                   # Stores API base URLs, cookie, Mongo URI, DB info
├── go.mod / go.sum / Dockerfile / docker-compose.yml                # Dependencies

```

---

##  Environment Configuration

Create a `.env` file at the root with the following variables:

```dotenv
ASSET_API_BASE_URL=https://...
AGENT_API_BASE_URL=https://...
ALERT_API_BASE_URL=https://...
SOC_SESSION_COOKIE=your-cookie-value

MONGO_URI=mongodb://localhost:27017
DB_NAME=soc
COLLECTION_NAME=risk_scores
```

---

##  How It Works

### 1. Risk Refresh
- Automatically runs every 15 minutes(adjust accordingly) via a cron scheduler.
- Deletes all old risk scores from MongoDB.
- Fetches asset list from SOC asset API.
- Concurrently processes each asset:
  - Pulls metadata, vulnerabilities, alerts.
  - Computes all risk components.
  - Stores final risk score and metadata in MongoDB.

### 2. REST API

| Method | Endpoint                    | Description                        |
|--------|-----------------------------|------------------------------------|
| `GET`  | `/api/v1/risk-scores`       | Fetch all latest computed scores   |

Example response:
```json
[
  {
    "AssetID": "DHEA01018",
    "TopVulnScore": 9.1,
    "AvgTopVulnScore": 8.8,
    "NumVulnerabilities": 67,
    "SVuln": 9.01,
    "SConfig": 3.5,
    "SAgent": 2,
    "SAlerts": 0,
    "RISBase": 5.054,
    "BusinessImpactMult": 1,
    "NetworkExposureMult": 1.5,
    "HardwareExpiryMult": 1,
    "FinalARS": 6.0648,
    "NormalizedARS": 21.5063829787234,
    "RiskTier": "🟢 Low",
    "Timestamp": "2025-07-21T09:15:59.42Z"
  }
]
```

---

##  Developer Notes

- If no vulnerabilities are found or an API fails temporarily, the system logs a warning and uses default values (e.g., `sVuln = 0`).
- A single cron job runs `RunRiskScoreRefresh()` which uses goroutines and a `WaitGroup` to process assets concurrently.
- Uses MongoDB for persistence. Ensure your database is accessible via the configured URI.

---

##  Testing

To test the API server:
```bash
curl http://localhost:8082/api/v1/risk-scores
```

---

##  Error Handling & Logging

- All API failures (e.g., agent vulnerability fetch errors) are logged.
- If casing variants for an asset fail (e.g., `lhe1103`, `LHE1103`, etc.), fallback is applied.
- All risk calculations continue despite partial data gaps.

---

##  Future Improvements

- Use backend service for fetching asset metadata
- Improve vulnerability fetch efficacy
- Extend asset inventory
- Add functionality for provision of remediations to control and reduce risk

---


