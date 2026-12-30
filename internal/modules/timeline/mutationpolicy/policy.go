package mutationpolicy

import (
	"slices"

	"github.com/JochiRaider/cartulary/internal/gen/stringcontracts"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

const (
	MaxPatchChanges      = 32
	MaxCollectionActions = 64
	MaxOwnerBatchTargets = 500
	MaxClearFields       = 10
)

var directWritableFieldKeys = []string{
	"timeline.activity_local_text",
	"timeline.activity_synopsis_text",
	"timeline.activity_utc_text",
	"timeline.analyst_text",
	"timeline.data_source_text",
	"timeline.date_entered_text",
	"timeline.device_object_text",
	"timeline.ip_address_text",
	"timeline.mitre_stage_text",
	"timeline.raw_activity_text",
}

func DirectWritableFieldKeys() []string {
	return slices.Clone(directWritableFieldKeys)
}

func IsDirectWritableField(fieldKey string) bool {
	_, found := slices.BinarySearch(directWritableFieldKeys, fieldKey)
	return found
}

func ValidClearFields(fieldKeys []string) bool {
	if len(fieldKeys) == 0 || len(fieldKeys) > MaxClearFields {
		return false
	}
	seen := make(map[string]bool, len(fieldKeys))
	for _, fieldKey := range fieldKeys {
		field, ok := viewschema.LookupField("cartulary.view.timeline.v2", fieldKey)
		if seen[fieldKey] || !IsDirectWritableField(fieldKey) || !ok || !field.Writable || !field.GridEditable || !field.Clearable {
			return false
		}
		seen[fieldKey] = true
	}
	return true
}

// IsValidVisibleText reports whether value is text a visible Timeline field may
// hold (timeline_visible_text_v1): the contract admits it unchanged, the empty
// string included.
func IsValidVisibleText(value string) bool {
	_, outcome := fieldnorm.NormalizeContractText(stringcontracts.TimelineVisibleTextV1, value)
	return outcome == fieldnorm.TextValue
}
