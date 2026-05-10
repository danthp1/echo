package ogp_test

import "testing"

// TestOGPConsumer_SkipsNonLinkPosts verifies that the OGP consumer does not
// scrape posts that are not of type "link". Non-link posts have no URL to
// fetch metadata from.
func TestOGPConsumer_SkipsNonLinkPosts(t *testing.T) {
	t.Fatal("not implemented — waiting for ogp consumer implementation")
}

// TestOGPConsumer_ScrapesLinkPost verifies that the OGP consumer processes
// a link post event, fetches OGP metadata from the URL, and persists
// og_title and og_image via the post repository's UpdateOGP method.
func TestOGPConsumer_ScrapesLinkPost(t *testing.T) {
	t.Fatal("not implemented — waiting for ogp consumer implementation")
}

// TestOGPScraper_BlocksPrivateIPs verifies that the OGP scraper rejects
// URLs resolving to RFC-1918 private IP ranges (SSRF protection).
// This prevents the scraper from being used to reach internal services.
func TestOGPScraper_BlocksPrivateIPs(t *testing.T) {
	t.Fatal("not implemented — waiting for ogp scraper implementation")
}

// TestOGPScraper_ExtractsMetaTags verifies that the OGP scraper correctly
// extracts og:title and og:image from an HTML page's <meta> tags.
func TestOGPScraper_ExtractsMetaTags(t *testing.T) {
	t.Fatal("not implemented — waiting for ogp scraper implementation")
}
