package ogp

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// blockedCIDRs are RFC1918 + localhost + link-local ranges that must not be fetched (T-7-04 SSRF mitigation).
var blockedCIDRs = []string{
	"127.0.0.0/8",
	"10.0.0.0/8",
	"172.16.0.0/12",
	"192.168.0.0/16",
	"169.254.0.0/16", // link-local — AWS/GCP/Azure instance metadata
	"100.64.0.0/10",  // CGNAT shared address space (RFC 6598)
	"::1/128",
	"fc00::/7",
	"fe80::/10", // IPv6 link-local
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

// isBlockedIP returns true if the IP falls within a private/localhost/link-local range.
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
// T-7-04: blocks private IP ranges. The IP validation and TCP dial are a single
// atomic operation via a custom DialContext — eliminates DNS rebinding attacks
// where a second DNS lookup inside http.Transport could resolve to a different IP.
func Scrape(ctx context.Context, rawURL string) OGPResult {
	// Validate URL scheme
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return OGPResult{}
	}

	// Custom DialContext: resolve DNS, validate IPs, then dial the first resolved
	// IP directly — no further OS DNS resolution inside http.Transport (CR-01 fix).
	dialContext := func(dialCtx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		ips, err := net.DefaultResolver.LookupIPAddr(dialCtx, host)
		if err != nil || len(ips) == 0 {
			return nil, fmt.Errorf("dns lookup failed for %s", host)
		}
		for _, ip := range ips {
			if isBlockedIP(ip.IP) {
				return nil, fmt.Errorf("SSRF: blocked IP %s for host %s", ip.IP, host)
			}
		}
		// Dial the first resolved IP directly — no further DNS resolution.
		return (&net.Dialer{}).DialContext(dialCtx, network, net.JoinHostPort(ips[0].IP.String(), port))
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			DialContext: dialContext,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > 5 {
				return http.ErrUseLastResponse
			}
			// DialContext already validates each TCP dial target — no extra check needed here.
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
