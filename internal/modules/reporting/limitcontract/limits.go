// Package limitcontract owns the hard maxima of Reporting's template limit
// table that another owner applies before render. No template can raise a
// hard maximum, so a document above one would fail at render; an authoring
// owner refuses it when it is written instead.
package limitcontract

const (
	// DiagramsCountHardLimit is the hard maximum of diagrams.count.
	DiagramsCountHardLimit = 100
	// SectionsCountHardLimit is the hard maximum of sections.count.
	SectionsCountHardLimit = 500
)
