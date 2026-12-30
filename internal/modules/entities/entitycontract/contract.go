// Package entitycontract holds what every Entities package needs to know of
// the Hosts and Identities view contracts: their identifiers and the text
// rule of their scalar fields, for a value a request supplies and for a value
// a stored row holds.
package entitycontract

import (
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

const (
	HostsViewSchemaID      = "cartulary.view.hosts.v1"
	IdentitiesViewSchemaID = "cartulary.view.identities.v1"
)

// identifierClasses maps each Host and Identity identifier field to its
// identifier class (Core 02 REQ-02-060).
var identifierClasses = map[string]string{
	"host.aad_device_id":        "aad_device_id",
	"host.fqdn":                 "fqdn",
	"host.hostname":             "hostname",
	"identity.aad_object_id":    "aad_object_id",
	"identity.sid":              "sid",
	"identity.upn":              "upn",
	"identity.email":            "email",
	"identity.sam_account_name": "sam_account_name",
}

// BoundFieldText admits text for a Host or Identity scalar field under the
// string contract the field declares. A nil text with true clears the field:
// text that normalizes to empty clears a clearable field and is refused for any
// other (Core 01 REQ-01-488). An identifier must also pass the claim normalizer
// of its class: a populated identifier holds an active claim (Core 02
// REQ-02-270), so text that cannot form a claim key is not stored. The stored
// text keeps its case; the claim key is derived where claims are compared.
func BoundFieldText(field viewschema.Field, raw string) (*string, bool) {
	contract, bound := viewschema.StringContract(field)
	if !bound {
		return nil, false
	}
	normalized, ok := fieldnorm.BoundText(contract, field.Clearable, raw)
	if !ok || normalized == nil {
		return nil, ok
	}
	if class, identifier := identifierClasses[field.FieldKey]; identifier {
		if _, ok := fieldnorm.NormalizeIdentifier(class, *normalized); !ok {
			return nil, false
		}
	}
	return normalized, true
}

// NormalizeFieldText is BoundFieldText for text that must hold a value.
func NormalizeFieldText(field viewschema.Field, raw string) (string, bool) {
	normalized, ok := BoundFieldText(field, raw)
	if !ok || normalized == nil {
		return "", false
	}
	return *normalized, true
}

// viewSchemaIDs maps a record type to the view contract that declares its
// scalar fields.
var viewSchemaIDs = map[string]string{
	"host":     HostsViewSchemaID,
	"identity": IdentitiesViewSchemaID,
}

// StoredText reports whether text is a value the named source column of a
// Host or Identity row may hold: non-empty text that the string contract of
// the column's field admits and leaves unchanged. Admission stores nothing
// else, so a writer that takes a stored row as it is (an Incident Bundle, a
// retained snapshot, a rollback) holds each text member to this rule and
// repairs nothing. A column's field is the one whose key is the record type
// and the column name. Whether a column may hold no value is the caller's to
// decide; no column holds empty text.
func StoredText(recordType string, column string, text string) bool {
	viewSchemaID, known := viewSchemaIDs[recordType]
	if !known {
		return false
	}
	field, known := viewschema.LookupField(viewSchemaID, recordType+"."+column)
	if !known {
		return false
	}
	normalized, ok := NormalizeFieldText(field, text)
	return ok && normalized == text
}
