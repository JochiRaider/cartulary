package links

// RecordReferenceWindowStatementForTest returns the statement and arguments
// that ListRecordReferencesTx runs for w, so the plan test reads the plan of
// the production statement.
func RecordReferenceWindowStatementForTest(w RecordReferenceWindow) (string, []any) {
	return recordReferenceWindowSQL, recordReferenceWindowArgs(w)
}
