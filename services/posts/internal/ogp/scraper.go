package ogp

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// blockedCIDRs are RFC1918 + localhost ranges that must not be fetched (T-7-04 SSRF mitigation).
var blockedCIDRs = []string{
	"127.0.0.0/8",
	"10.0.0.0/8",
	"172.16.0.0/12",
	"192.168.0.0/16",
	"::1/128",
	"fc00::/7",
}

var blockedNets []*net.IPNet

func init() {
	for _, cidr := range blockedCIDRs {
		_, network, err := net.ParseCIDR(cidr)
		if err == nil {
			blockedNets = append(blockedNets, network)
		}
	}
}

// isBlockedIP returns true if the IP falls within a private/localhost range.
func isBlockedIP(ip net.IP) bool {
	for _, network := range blockedNets {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

// OGPResult holds extracted Open Graph metadata.
type OGPResult struct {
	Title string
	Image string
}

// Scrape fetches the given URL, extracts og:title and og:image meta tags.
// Returns empty strings on failure (timeout, blocked, missing tags).
// T-7-04: blocks private IP ranges before HTTP fetch.
func Scrape(ctx context.Context, rawURL string) OGPResult {
	// Validate and resolve URL
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return OGPResult{}
	}

	// Resolve hostname to IP and check against blocklist (T-7-04)
	host := parsed.Hostname()
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		return OGPResult{}
	}
	for _, ip := range ips {
		if isBlockedIP(ip.IP) {
			return OGPResult{} // SSRF blocked
		}
	}

	// HTTP request with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// Check redirect target against blocklist too
			redirectHost := req.URL.Hostname()
			redirectIPs, err := net.DefaultResolver.LookupIPAddr(ctx, redirectHost)
			if err != nil {
				return http.ErrUseLastResponse
			}
			for _, ip := range redirectIPs {
				if isBlockedIP(ip.IP) {
					return http.ErrUseLastResponse // block redirect to private IP
				}
			}
			if len(via) > 5 {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return OGPResult{}
	}
	req.Header.Set("User-Agent", "reddit-clone-ogp-scraper/1.0")

	resp, err := client.Do(req)
	if err != nil || resp.StatusCode >= 400 {
		return OGPResult{}
	}
	defer resp.Body.Close()

	// Limit body read to 512 KB
	limited := io.LimitReader(resp.Body, 512*1024)
	return parseOGTags(limited)
}

// parseOGTags extracts og:title and og:image from HTML meta tags.
func parseOGTags(r io.Reader) OGPResult {
	var result OGPResult
	z := html.NewTokenizer(r)
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			return result
		}
		if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
			continue
		}
		t := z.Token()
		if t.Data != "meta" {
			continue
		}
		var prop, content string
		for _, a := range t.Attr {
			switch strings.ToLower(a.Key) {
			case "property":
				prop = a.Val
			case "content":
				content = a.Val
			}
		}
		switch prop {
		case "og:title":
			result.Title = content
		case "og:image":
			result.Image = content
		}
		if result.Title != "" && result.Image != "" {
			return result
		}
	}
}
