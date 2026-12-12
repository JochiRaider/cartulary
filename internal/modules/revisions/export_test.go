package revisions

// Errors that this package's external tests match and no other package uses.
var (
	ErrHistoryOrderMissing    = errHistoryOrderMissing
	ErrInvalidRecordSnapshot  = errInvalidRecordSnapshot
	ErrMissingTargetSemantics = errMissingTargetSemantics
)
