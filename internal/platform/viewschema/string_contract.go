package viewschema

import "github.com/JochiRaider/cartulary/internal/gen/stringcontracts"

// StringContract returns the string contract that field declares, and whether
// it declares one. Contract generation refuses a view schema that names an
// unregistered contract; were one to appear, the zero Contract returned here
// admits no text.
func StringContract(field Field) (stringcontracts.Contract, bool) {
	if field.StringContractID == nil {
		return stringcontracts.Contract{}, false
	}
	contract, _ := stringcontracts.LookupContract(*field.StringContractID)
	return contract, true
}
