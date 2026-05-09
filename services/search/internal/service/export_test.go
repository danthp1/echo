//go:build !production

package service

// Exported wrappers for testing unexported query builder functions.
var BuildPostsQueryExported = buildPostsQuery
var BuildCommunitiesQueryExported = buildCommunitiesQuery
var BuildAutocompleteQueryExported = buildAutocompleteQuery
var GetStringExported = getString
