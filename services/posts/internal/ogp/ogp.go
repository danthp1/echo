// Package ogp provides Open Graph Protocol scraping for link posts.
// The consumer reads post-created events from Kafka and fetches OGP
// metadata for link-type posts, then persists the results via the
// post repository's UpdateOGP method.
package ogp
