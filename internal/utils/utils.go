package utils

import (
	"fmt"
	"net"
	"strings"
)

// IsValidIP - Validate IP address
func IsValidIP(ip string) bool {
	return net.ParseIP(ip) != nil
}

// IsValidCIDR - Validate CIDR notation
func IsValidCIDR(cidr string) bool {
	_, _, err := net.ParseCIDR(cidr)
	return err == nil
}

// FormatDuration - Convert seconds to readable format
func FormatDuration(seconds float64) string {
	if seconds < 1 {
		return fmt.Sprintf("%.0fms", seconds*1000)
	}
	if seconds < 60 {
		return fmt.Sprintf("%.2fs", seconds)
	}
	min := int(seconds) / 60
	sec := int(seconds) % 60
	return fmt.Sprintf("%dm %ds", min, sec)
}

// TruncateString - Truncate string to max length
func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// CleanBanner - Clean null bytes and extra whitespace from banner
func CleanBanner(banner string) string {
	banner = strings.ReplaceAll(banner, "\x00", "")
	banner = strings.ReplaceAll(banner, "\r", " ")
	banner = strings.ReplaceAll(banner, "\n", " ")
	banner = strings.TrimSpace(banner)
	return banner
}
