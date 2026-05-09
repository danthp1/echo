package service_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dthoesen/reddit-clone/services/search/internal/service"
)

// TestBuildPostsQueryNoFilter verifies the query has multi_match without filter when community_id is empty.
func TestBuildPostsQueryNoFilter(t *testing.T) {
	b := service.BuildPostsQueryExported("golang tutorial", "", 0, 10)
	var q map[string]any
	require.NoError(t, json.Unmarshal(b, &q))

	// Must have bool.must.multi_match
	boolQ := q["query"].(map[string]any)["bool"].(map[string]any)
	must := boolQ["must"].(map[string]any)
	mm := must["multi_match"].(map[string]any)
	assert.Equal(t, "golang tutorial", mm["query"])

	fields := mm["fields"].([]any)
	fieldStrs := make([]string, len(fields))
	for i, f := range fields {
		fieldStrs[i] = f.(string)
	}
	assert.Contains(t, fieldStrs, "title")
	assert.Contains(t, fieldStrs, "body")

	// No filter when community_id is empty
	_, hasFilter := boolQ["filter"]
	assert.False(t, hasFilter)

	assert.Equal(t, float64(0), q["from"])
	assert.Equal(t, float64(10), q["size"])
}

// TestBuildPostsQueryWithCommunityFilter verifies the query includes a term filter for community_id.
func TestBuildPostsQueryWithCommunityFilter(t *testing.T) {
	b := service.BuildPostsQueryExported("test", "comm-123", 10, 20)
	var q map[string]any
	require.NoError(t, json.Unmarshal(b, &q))

	boolQ := q["query"].(map[string]any)["bool"].(map[string]any)
	filter := boolQ["filter"].(map[string]any)
	term := filter["term"].(map[string]any)
	assert.Equal(t, "comm-123", term["community_id"])

	assert.Equal(t, float64(10), q["from"])
	assert.Equal(t, float64(20), q["size"])
}

// TestBuildCommunitiesQuery verifies the communities query uses multi_match on name and description.
func TestBuildCommunitiesQuery(t *testing.T) {
	b := service.BuildCommunitiesQueryExported("tech", 0, 10)
	var q map[string]any
	require.NoError(t, json.Unmarshal(b, &q))

	mm := q["query"].(map[string]any)["multi_match"].(map[string]any)
	assert.Equal(t, "tech", mm["query"])

	fields := mm["fields"].([]any)
	fieldStrs := make([]string, len(fields))
	for i, f := range fields {
		fieldStrs[i] = f.(string)
	}
	assert.Contains(t, fieldStrs, "name")
	assert.Contains(t, fieldStrs, "description")
}

// TestBuildAutocompleteQuery verifies the autocomplete query uses bool_prefix with ngram fields.
func TestBuildAutocompleteQuery(t *testing.T) {
	b := service.BuildAutocompleteQueryExported("gol")
	var q map[string]any
	require.NoError(t, json.Unmarshal(b, &q))

	mm := q["query"].(map[string]any)["multi_match"].(map[string]any)
	assert.Equal(t, "gol", mm["query"])
	assert.Equal(t, "bool_prefix", mm["type"])

	fields := mm["fields"].([]any)
	fieldStrs := make([]string, len(fields))
	for i, f := range fields {
		fieldStrs[i] = f.(string)
	}
	assert.Contains(t, fieldStrs, "name")
	assert.Contains(t, fieldStrs, "name._2gram")
	assert.Contains(t, fieldStrs, "name._3gram")
	assert.Equal(t, float64(10), q["size"])
}

// TestGetString verifies getString extracts string values and returns empty for missing or non-string keys.
func TestGetString(t *testing.T) {
	m := map[string]any{
		"key": "value",
		"num": 42,
	}
	assert.Equal(t, "value", service.GetStringExported(m, "key"))
	assert.Equal(t, "", service.GetStringExported(m, "num"))
	assert.Equal(t, "", service.GetStringExported(m, "missing"))
}

// TestBuildPostsQueryFromPagination verifies from is calculated correctly from page/size params.
func TestBuildPostsQueryFromPagination(t *testing.T) {
	b := service.BuildPostsQueryExported("query", "", 20, 5)
	var q map[string]any
	require.NoError(t, json.Unmarshal(b, &q))
	assert.Equal(t, float64(20), q["from"])
	assert.Equal(t, float64(5), q["size"])
}
