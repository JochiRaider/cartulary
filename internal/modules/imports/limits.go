package imports

import "github.com/JochiRaider/cartulary/internal/platform/archivepolicy"

// Limits contains the import-owned deployment ceilings used while decoding
// source material. MaxRows, MaxColumns and MaxCells bound each discovered
// unit; MaxUnitsPerSession and MaxDiscoveredCellsPerSession bound what
// discovery of one source creates (REQ-04-175).
type Limits struct {
	MaxCSVSourceBytes            int64
	MaxXLSXSourceBytes           int64
	MaxRows                      int64
	MaxColumns                   int64
	MaxCells                     int64
	MaxUnitsPerSession           int64
	MaxDiscoveredCellsPerSession int64
}

type ArchiveLimits = archivepolicy.Limits
