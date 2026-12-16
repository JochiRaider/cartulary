package reporting

import "github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"

// validReportingIdentifier is the shared identifier grammar.
func validReportingIdentifier(value string) bool {
	return textcontract.ValidIdentifier(value)
}
