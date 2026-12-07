package reference_data

// This file is the one statement of the availability rule: whether the
// recorded condition of a version lets its retained bytes be read.
//
// A removed version is never readable. A verified version is. A version whose
// last verification failed only because its metadata expired keeps the bytes
// that an earlier verification proved, so a pin still serves it; no other
// failure, and no staged or missing version, is readable.
//
// The rule has a Go form for the sites that hold the candidate row and a SQL
// form for the sites that filter rows. The availability truth table runs both
// over every candidate condition, so the two forms cannot drift apart.
//
// The sites add what the rule does not cover: the read gate requires a
// complete index for the exact content, readiness requires that index and
// holds the current set to a stricter rule, and the scan and readiness
// consider only the versions that a current or pinned set holds.

// versionReadable applies the rule to one candidate row. pinned reports
// whether a pin retains the version for the read; a site that must cover
// everything a pinned read can serve passes true.
func versionReadable(health string, failure *string, removed, pinned bool) bool {
	switch {
	case removed:
		return false
	case health == "verified_available":
		return true
	}
	return pinned && health == "failed" && failure != nil && *failure == "metadata_expired"
}

// readableCandidateSQL applies the rule, for a pinned read, to a
// reference_pack_candidates row aliased c. It also requires the envelope of a
// successful verification, without which no retained bytes were ever proven.
// The expression is never NULL, so a site may negate it.
const readableCandidateSQL = `(NOT c.removed AND c.current_envelope_id IS NOT NULL AND (c.health='verified_available' OR (c.health='failed' AND c.last_failure_code IS NOT DISTINCT FROM 'metadata_expired')))`
