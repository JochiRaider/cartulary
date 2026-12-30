package viewschema

import "strings"

// FoldsFilterOperands identifies scalar and set operands whose wire
// spelling represents a Unicode comparison key (REQ-01-042). A user value is
// scalar identifier text here (REQ-01-725).
func FoldsFilterOperands(key, readKind string) bool {
	return readKind == "text" || readKind == ReadKindUser || (readKind == "collection" && strings.HasSuffix(key, ".tags"))
}

type Filter struct {
	FieldKey string         `json:"field_key"`
	Op       string         `json:"op"`
	Arg      map[string]any `json:"arg"`
}

type QueryMeta struct {
	Filters []Filter    `json:"filters"`
	Sort    []SortEntry `json:"sort"`
	GroupBy *string     `json:"group_by,omitempty"`
}

func (s Schema) DefaultQueryMeta() QueryMeta {
	return QueryMeta{
		Filters: []Filter{},
		Sort:    s.DefaultSort(),
	}
}
