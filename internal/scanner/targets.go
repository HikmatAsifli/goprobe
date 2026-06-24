package scanner

import (
	"fmt"
	"net"
	"strings"
)

const maxHosts = 65536 // Maximum number of hosts to scan

// parseTargets - Parse target string: IP, domain, or CIDR
func parseTargets(target string) ([]string, error) {
	target = strings.TrimSpace(target)

	// Check CIDR: 192.168.1.0/24
	if strings.Contains(target, "/") {
		return parseCIDR(target)
	}

	// Try to resolve domain to IP
	ips, err := net.LookupIP(target)
	if err == nil && len(ips) > 0 {
		// Only use IPv4
		for _, ip := range ips {
			if ip.To4() != nil {
				return []string{ip.String()}, nil
			}
		}
	}

	// Check if direct IP
	if net.ParseIP(target) != nil {
		return []string{target}, nil
	}

	// Return as domain (will resolve during scan)
	return []string{target}, nil
}

// parseCIDR - Convert CIDR notation to IP list
func parseCIDR(cidr string) ([]string, error) {
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("invalid CIDR: %w", err)
	}

	var ips []string
	for ip := ip.Mask(ipnet.Mask); ipnet.Contains(ip); incrementIP(ip) {
		ips = append(ips, ip.String())
	}

	// Check host limit
	if len(ips) > maxHosts {
		return nil, fmt.Errorf("CIDR range too large: %d hosts (max %d)", len(ips), maxHosts)
	}

	// Remove network and broadcast addresses
	if len(ips) > 2 {
		return ips[1 : len(ips)-1], nil
	}
	return ips, nil
}

func incrementIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}
