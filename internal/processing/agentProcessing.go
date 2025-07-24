package scoring

import (
	"time"
	"net"
	"strings"
)


func GetCIS(cisScore int) float64 {
    if cisScore < 0 {
        cisScore = 0
    } else if cisScore > 100 {
        cisScore = 100
    }

    return float64(100-cisScore) / 10.0
}


func GetAgentMonitoringScore(status string, lastKeepAlive *time.Time) float64 {
	if status == "Active" || lastKeepAlive == nil {
		return 0.0
	}

	days := int(time.Since(*lastKeepAlive).Hours() / 24)

	switch {
	case days <= 2:
		return 2.0
	case days <= 7:
		return 2.0 + float64(days-1)*0.5
	case days <= 30:
		return 5.0 + float64(days-7)*0.15
	default:
		return 10.0
	}
}

func GetHardwareExpiryMultiplier(endOfLife *time.Time) float64 {
	fExpiry := 1.0

	if endOfLife != nil && endOfLife.Before(time.Now()) {
		fExpiry = 1.2
	}

	return fExpiry
}

func GetBusinessImpactMultiplier(impactLevel int) float64 {
	var mBizImpact float64

	switch {
	case impactLevel >= 5:
		mBizImpact = 3.0
	case impactLevel == 4:
		mBizImpact = 2.5
	case impactLevel == 3:
		mBizImpact = 2.0
	case impactLevel == 2:
		mBizImpact = 1.5
	default:
		mBizImpact = 1.0
	}

	return mBizImpact
}




func GetMNetEx(ipAddress, assetTypeName string) float64 {
	if isPublicIP(ipAddress) {
		return 3.0 //Internet exposed
	}

	//Normalize the assetTypeName 
	assetType := strings.ToLower(assetTypeName)

	if assetType == "laptop" || assetType == "desktop" {
		return 1.5 //Internal user endpoints
	}

	if assetType == "server" || assetType == "virtual machine" ||
		assetType == "web application" || assetType == "networking device" {
		return 2.5 //Critical internal services
	}

	return 1.0 //Default for other internal assets
}



func isPublicIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false 
	}

	//Private IP ranges
	privateBlocks := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
	}

	for _, cidr := range privateBlocks {
		_, block, _ := net.ParseCIDR(cidr)
		if block.Contains(ip) {
			return false
		}
	}

	return true //Not in private range: public
}










