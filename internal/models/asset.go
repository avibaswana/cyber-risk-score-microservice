package models

import "time"

type AssetAPIResponse struct {
    Data       AssetDataWrapper `json:"data"`
    StatusCode int              `json:"statusCode"`
    Message    string           `json:"message"`
}

type AssetDataWrapper struct {
    Data []AssetMetadata `json:"data"`
}

type AssetMetadata struct {
    AssetID        string          `json:"assetId"`
	AgentStatus    string          `json:"agentStatus"`
	AssetTypeName  string          `json:"assetTypeName"`
	BusinessImpact int             `json:"businessImpact"`
    CISScore       string          `json:"cisScore"`
    IPAddress      string          `json:"ipAddress"`
    EndOfLife      *time.Time      `json:"endOfLife"`
    BillOrderDate  *time.Time      `json:"billOrderDate"`
    LastKeepAlive  *time.Time      `json:"lastKeepAlive"`
    Vulnerabilities []Vulnerability `json:"vulnrabilityList"`
	AgentMonitoringStatus string     `json:"agentMonitoringStatus" bson:"agentMonitoringStatus"`
	
}

type Vulnerability struct {
    ID            string  `json:"vulnerability_Id"` 
    Severity      string  `json:"severity"`
}