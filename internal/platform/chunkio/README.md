# Stored file streams

The owning module selects and authorizes a file in a short transaction. It
captures the immutable file identity, size and SHA-256 together, then ends
the transaction before session renewal or streaming to HTTP. Deck exports, release outputs,
retained artifacts and committed import sources supply their own SQL through
`ChunkSource`. A paused client holds no pool connection between chunk reads.

- On write, `NewRows` feeds COPY in 64 KiB chunks. Check the COPY result and
  source error before sealing the size and digest. Only EOF ends a file.
- On read, `Open` checks each length, the absence of a trailing chunk and
  the final digest. The lookup must detect a later ordinal even across a gap.
  Seek the first row at or above the requested ordinal in primary key order,
  limit the result to one row and pass it to `ScanChunk`. A later ordinal
  is an integrity error, even when the declared length and digest match.
  Read through EOF to establish integrity.
- For HTTP, pass ownership to [WriteAttachment](../httpapi/attachment.go).
  It bounds each 32 KiB write to 30 seconds and withholds the last piece
  until verification succeeds. Corruption or concurrent deletion interrupts
  the response. A caller that abandons a body before writing must close it.
- Internal consumers that require a stable snapshot, including transfer and
  Recovery, bind the same reader to their transaction for its lifetime.
