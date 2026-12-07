// Package packformat coordinates application policy around the independent format library.
package packformat

import "github.com/JochiRaider/cartulary/referencepacks/format/envelope"

// Failure is the format library's content failure. A rule that runs in this
// package reports the same type, so callers classify one failure.
type Failure = envelope.Failure

func fail(code string) error { return &Failure{Code: code} }

var errStorage = envelope.ErrStorage

type ArchiveLimits = envelope.ArchiveLimits
type Destination = envelope.Destination
type Member = envelope.Member
type Inventory = envelope.Inventory
