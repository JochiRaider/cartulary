package parties

import (
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/historycontract"
)

// partyHistoryColumns lists the registry's source columns, the history units
// of a Party record.
var partyHistoryColumns = strings.Join(policy.SourceColumns(), " ")

func projectRecordHistory(facts historycontract.Facts) ([]historycontract.Unit, error) {
	return historycontract.Row(facts, historycontract.Fields("party", "text", partyHistoryColumns))
}
