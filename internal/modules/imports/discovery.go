package imports

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// uploadedSource is the file part of one import-session upload. Its leading
// bytes select CSV or XLSX (REQ-01-473) and ByteSize counts the uploaded
// bytes, exactly up to twice that kind's ceiling (errSourceOverrun). Staged
// reads the exact source from private scratch space, and is set
// only when ByteSize is within that kind's ceiling: an oversized source is
// counted but never kept. The receiver's caller closes it.
type uploadedSource struct {
	Kind     string
	ByteSize int64
	Staged   io.ReadCloser
}

func (source *uploadedSource) Close() error {
	if source.Staged == nil {
		return nil
	}
	err := source.Staged.Close()
	source.Staged = nil
	return err
}

// errSourceStaging marks a failure to spool an upload into scratch space. It
// is a server fault, unlike a failed read of the request body.
var errSourceStaging = errors.New("imports: source staging failed")

// errSourceOverrun marks a file part still arriving at twice its kind's
// ceiling. The receiver stops reading it, so the envelope cannot be parsed and
// the size rejection comes before the role check; ByteSize is then a lower
// bound.
var errSourceOverrun = errors.New("imports: source exceeds twice its ceiling")

// receiveUploadedSource consumes the file part for the upload-envelope parser.
// It spools at most the selected kind's ceiling into private scratch space,
// hashing as it writes, so one upload holds no source in memory. Bytes past
// the ceiling are only counted, up to the ceiling again. It returns the digest
// of the exact bytes only for a source within that ceiling.
func (s *service) receiveUploadedSource(ctx context.Context, part io.Reader, source *uploadedSource) (string, error) {
	reader := bufio.NewReader(part)
	lead, err := reader.Peek(4)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	source.Kind = sourceFileKindCSV
	ceiling := s.limits.MaxCSVSourceBytes
	if looksLikeXLSX(lead) {
		source.Kind = sourceFileKindXLSX
		ceiling = s.limits.MaxXLSXSourceBytes
	}
	digest := sha256.New()
	body := &uploadPartReader{reader: io.LimitReader(reader, ceiling)}
	var staged int64
	stage, err := s.sourceStaging.StageSource(ctx, ceiling, func(w io.Writer) error {
		var copyErr error
		staged, copyErr = io.Copy(io.MultiWriter(w, digest), body)
		return copyErr
	})
	if body.err != nil {
		return "", body.err
	}
	if err != nil {
		if ctx.Err() != nil {
			// The request ended mid-upload, which is the client's failure.
			return "", err
		}
		return "", errors.Join(errSourceStaging, err)
	}
	overrun := max(0, min(ceiling, math.MaxInt64-ceiling-1))
	discarded, err := io.Copy(io.Discard, io.LimitReader(reader, overrun+1))
	source.ByteSize = staged + discarded
	if err == nil && discarded > overrun {
		err = errSourceOverrun
	}
	if err != nil || discarded > 0 {
		return "", errors.Join(err, stage.Close())
	}
	source.Staged = stage
	return hex.EncodeToString(digest.Sum(nil)), nil
}

// uploadPartReader records a failed read of the request body, so the receiver
// can tell the client's fault from a staging fault.
type uploadPartReader struct {
	reader io.Reader
	err    error
}

func (r *uploadPartReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		r.err = err
	}
	return n, err
}

// admitUploadedSourceSize applies the byte ceiling of the detected kind before
// a session or job exists (REQ-01-473). Every other source limit is applied
// by the discovery job.
func (s *service) admitUploadedSourceSize(source uploadedSource) *httpapi.APIError {
	if source.Kind == sourceFileKindXLSX {
		if source.ByteSize > s.limits.MaxXLSXSourceBytes {
			return importSourceRejected("xlsx_source_too_large", source.ByteSize, s.limits.MaxXLSXSourceBytes)
		}
		return nil
	}
	if source.ByteSize > s.limits.MaxCSVSourceBytes {
		return importSourceRejected("csv_source_too_large", source.ByteSize, s.limits.MaxCSVSourceBytes)
	}
	return nil
}

// discoveryRejection is a closed Imports source error that ends discovery.
// The job reports it as its failure; any other error leaves the job to retry.
type discoveryRejection struct {
	apiErr *httpapi.APIError
}

func (r *discoveryRejection) Error() string {
	return "import discovery rejected the source: " + r.apiErr.Code
}

// discoverImportUnits indexes a stored source once and passes each unit to
// emit as soon as it is decoded, so discovery holds the rows of one unit at a
// time.
func (s *service) discoverImportUnits(ctx context.Context, kind string, source []byte, emit func(discoveredUnit) error) error {
	switch kind {
	case sourceFileKindCSV:
		return emit(discoveredUnit{LocatorKind: "csv_file", Locator: "file", WarningCodes: []string{}, BlockingColumns: []int{}})
	case sourceFileKindXLSX:
		workbook, apiErr := indexXLSXWorkbook(source, s.limits, s.archiveLimits)
		if apiErr != nil {
			return &discoveryRejection{apiErr: apiErr}
		}
		if apiErr := admitDiscoveryOutput(workbook.ranges, s.limits); apiErr != nil {
			return &discoveryRejection{apiErr: apiErr}
		}
		for _, located := range workbook.ranges {
			if err := ctx.Err(); err != nil {
				return err
			}
			decoded, decodeErr := workbook.decodeRectangle(located.sheet, located.rect, s.limits)
			if decodeErr != nil {
				return &discoveryRejection{apiErr: decodeErr}
			}
			locator := map[string]any{
				"sheet_name": located.sheet.name,
				"rect_a1":    sourceRectangleA1(located.rect),
			}
			if located.tableName != "" {
				locator["table_name"] = located.tableName
			}
			if located.definedName != "" {
				locator["defined_name"] = located.definedName
			}
			locatorBytes, err := json.Marshal(locator)
			if err != nil {
				return err
			}
			unit, unitErr := s.discoveredImportUnitAt(
				decoded.rows,
				located.kind,
				string(locatorBytes),
				located.rect,
				decoded.warningCodes,
				decoded.blockingColumnOrdinals,
			)
			if unitErr != nil {
				return &discoveryRejection{apiErr: unitErr}
			}
			if err := emit(unit); err != nil {
				return err
			}
		}
		return nil
	default:
		return &discoveryRejection{apiErr: importSourceUnsupported("encrypted_or_unparseable_workbook")}
	}
}

// admitDiscoveryOutput applies the session ceilings of REQ-04-175 to the
// units that indexing located, in discovery order, before any is decoded. It
// stops at the first unit that would exceed a ceiling and reports the running
// total at that unit. Indexing has already bounded each unit by the per-unit
// ceilings, so a unit's cells cannot overflow. A CSV source is one unit whose
// cells discovery does not count, so neither ceiling can reject it.
func admitDiscoveryOutput(ranges []xlsxLocatedRange, limits Limits) *httpapi.APIError {
	var cells int64
	for index, located := range ranges {
		units := int64(index) + 1
		if units > limits.MaxUnitsPerSession {
			return importSourceRejected("import_units_exceeded", units, limits.MaxUnitsPerSession)
		}
		dataRows, width := rectangleDataShape(located.rect)
		unitCells := dataRows * width
		if unitCells > limits.MaxDiscoveredCellsPerSession-cells {
			requested := int64(math.MaxInt64)
			if unitCells <= math.MaxInt64-cells {
				requested = cells + unitCells
			}
			return importSourceRejected("import_discovered_cells_exceeded", requested, limits.MaxDiscoveredCellsPerSession)
		}
		cells += unitCells
	}
	return nil
}

func (s *service) discoveredImportUnitAt(
	rows [][]tabularCell,
	locatorKind string,
	locator string,
	rect sourceRectangle,
	warningCodes []string,
	blockingColumnOrdinals []int,
) (discoveredUnit, *httpapi.APIError) {
	if warningCodes == nil {
		warningCodes = []string{}
	}
	if blockingColumnOrdinals == nil {
		blockingColumnOrdinals = []int{}
	}
	maxCols := rect.right - rect.left + 1
	dataRows := len(rows) - 1
	if dataRows < 0 {
		dataRows = 0
	}
	if int64(dataRows) > s.limits.MaxRows {
		return discoveredUnit{}, importSourceRejected("import_rows_exceeded", int64(dataRows), s.limits.MaxRows)
	}
	if int64(dataRows)*int64(maxCols) > s.limits.MaxCells {
		return discoveredUnit{}, importSourceRejected("import_cells_exceeded", int64(dataRows*maxCols), s.limits.MaxCells)
	}
	columns := make([]map[string]any, 0, maxCols)
	if len(rows) > 0 {
		for index := 0; index < maxCols; index++ {
			var header any
			if index < len(rows[0]) && rows[0][index].DisplayText != "" {
				header = rows[0][index].DisplayText
			}
			columns = append(columns, map[string]any{
				"source_column_ordinal": index + 1,
				"source_header_text":    header,
			})
		}
	}
	previewRows := make([]map[string]any, 0)
	sourceRows := make([]map[string]any, 0)
	for rowIndex := 1; rowIndex < len(rows) && len(previewRows) < 50; rowIndex++ {
		sourceRowRef := rect.top + rowIndex
		cells := make([]map[string]any, 0, maxCols)
		for columnIndex := 0; columnIndex < maxCols; columnIndex++ {
			cell := tabularCell{CellKind: "blank"}
			if columnIndex < len(rows[rowIndex]) {
				cell = rows[rowIndex][columnIndex]
			}
			cells = append(cells, map[string]any{
				"source_column_ordinal": columnIndex + 1,
				"display_text":          cell.DisplayText,
				"cell_kind":             cell.CellKind,
			})
		}
		previewRows = append(previewRows, map[string]any{
			"source_row_ref": sourceRowRef,
			"cells":          cells,
		})
	}
	for rowIndex := 1; rowIndex < len(rows); rowIndex++ {
		sourceRowRef := rect.top + rowIndex
		cells := make([]map[string]any, 0, maxCols)
		for columnIndex := 0; columnIndex < maxCols; columnIndex++ {
			cell := tabularCell{CellKind: "blank"}
			if columnIndex < len(rows[rowIndex]) {
				cell = rows[rowIndex][columnIndex]
			}
			cells = append(cells, map[string]any{
				"source_column_ordinal": columnIndex + 1,
				"display_text":          cell.DisplayText,
				"cell_kind":             cell.CellKind,
			})
		}
		sourceRows = append(sourceRows, map[string]any{
			"source_row_ref": sourceRowRef,
			"cells":          cells,
		})
	}
	return discoveredUnit{
		LocatorKind:         locatorKind,
		Locator:             locator,
		SourceRectA1:        sourceRectangleA1(rect),
		HeaderRowRef:        rect.top,
		DataStartRowRef:     rect.top + 1,
		InferredRowCount:    dataRows,
		InferredColumnCount: maxCols,
		WarningCodes:        warningCodes,
		BlockingColumns:     blockingColumnOrdinals,
		Columns:             columns,
		SourceRows:          sourceRows,
		PreviewRows:         previewRows,
	}, nil
}

func looksLikeXLSX(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	return (data[0] == 'P' && data[1] == 'K' && data[2] == 0x03 && data[3] == 0x04) ||
		(data[0] == 'P' && data[1] == 'K' && data[2] == 0x05 && data[3] == 0x06) ||
		(data[0] == 'P' && data[1] == 'K' && data[2] == 0x07 && data[3] == 0x08)
}
