package parties

import partysource "github.com/JochiRaider/cartulary/internal/modules/parties/internal/source"

// PartyMatchConflictError is the closed, value-free source conflict exposed to
// application adapters.
type PartyMatchConflictError = partysource.MatchConflictError
