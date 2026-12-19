package reportcomposition

import (
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
)

func (s *routeService) startExport(c *call) (answer, error) {
	request, err := decodeExportRequest(c.body)
	if err != nil {
		return answer{}, err
	}
	c.clientTxnID = request.ClientTxnID
	result, err := s.store.startExport(c.context(), c.incidentID, c.compositionID, c.actor, request, s.routeTime())
	if err == nil && result.jobID != uuid.Nil {
		s.runner.Notify(result.jobID)
	}
	return mutated(result, err)
}

func (s *routeService) listExports(c *call) (answer, error) {
	binding, cursor, err := s.pageRequest(c, routeKeyExportList, map[string]string{
		"incident_id": c.incidentID.String(), "composition_id": c.compositionID.String(),
	})
	if err != nil {
		return answer{}, err
	}
	var after *exportPosition
	if cursor != nil {
		position, ok := exportPositionFromCursor(*cursor)
		if !ok {
			return answer{}, core(invalidPaginationRequest(pagination.ReasonInvalidCursorToken))
		}
		after = &position
	}
	views, positions, err := s.store.listExportPage(c.context(), c.incidentID, c.compositionID, after, binding.Limit+1)
	if err != nil {
		return answer{}, err
	}
	paging, more, err := s.nextPage(binding, len(views), func() map[string]string { return positions[binding.Limit-1].cursorPosition() })
	if more {
		views = views[:binding.Limit]
	}
	return answer{status: http.StatusOK, payload: exportListView{Exports: views}, paging: paging}, err
}

func (s *routeService) getExport(c *call) (answer, error) {
	if err := readQuery(c); err != nil {
		return answer{}, err
	}
	record, _, err := readExport(c.context(), s.store.db, c.incidentID, c.compositionID, c.exportID)
	if err != nil {
		return answer{}, err
	}
	return answer{status: http.StatusOK, payload: newExportView(record)}, nil
}

// downloadExport streams an export's PDF (REQ-RC-136). The export's record
// is read first; then each chunk is read in a statement of its own, so the
// stream holds no database connection while it waits on the client. Chunks
// never change once written and the stream checks the PDF's size and digest,
// so an export deleted meanwhile aborts the response before its last byte.
func (s *routeService) downloadExport(c *call) (answer, error) {
	if err := readQuery(c); err != nil {
		return answer{}, err
	}
	record, title, err := readExport(c.context(), c.readTx, c.incidentID, c.compositionID, c.exportID)
	if err != nil {
		return answer{}, err
	}
	return answer{attachment: &httpapi.Attachment{
		MediaType: "application/pdf", Filename: exportFilename(title), Size: record.ByteSize,
		Body: openExportPDF(c.context(), s.store.db, record),
	}}, nil
}

func (s *routeService) deleteExport(c *call) (answer, error) {
	request, err := decodeExportDeleteRequest(c.body)
	if err != nil {
		return answer{}, err
	}
	c.clientTxnID = request.ClientTxnID
	return mutated(s.store.deleteExport(c.context(), c.incidentID, c.compositionID, c.exportID, c.actor, request, s.routeTime()))
}

// exportFilename is REQ-RC-136's file name: the deck title with every
// character other than a letter, digit, space, '.', '_' or '-' replaced by
// '_', at most 100 characters, "deck" when empty, then ".pdf".
func exportFilename(title string) string {
	var name strings.Builder
	count := 0
	for _, r := range title {
		if count == 100 {
			break
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ' ' && r != '.' && r != '_' && r != '-' {
			r = '_'
		}
		name.WriteRune(r)
		count++
	}
	if name.Len() == 0 {
		return "deck.pdf"
	}
	return name.String() + ".pdf"
}

const (
	cursorLastCreatedAt = "last_created_at"
	cursorLastExportID  = "last_export_id"
)

func (position exportPosition) cursorPosition() map[string]string {
	return map[string]string{
		cursorLastCreatedAt: formatTimestamp(position.CreatedAt),
		cursorLastExportID:  position.ExportID.String(),
	}
}

// exportPositionFromCursor reads an export list cursor's position. A cursor
// of any other mode, or a position with other members or another spelling
// of its values, is not an export position.
func exportPositionFromCursor(cursor pagination.Cursor) (exportPosition, bool) {
	if cursor.Mode != pagination.ModeKeyset || len(cursor.Position) != 2 {
		return exportPosition{}, false
	}
	createdAt, err := time.Parse(timestampLayout, cursor.Position[cursorLastCreatedAt])
	if err != nil || formatTimestamp(createdAt) != cursor.Position[cursorLastCreatedAt] {
		return exportPosition{}, false
	}
	exportID, err := uuid.Parse(cursor.Position[cursorLastExportID])
	if err != nil || exportID.String() != cursor.Position[cursorLastExportID] {
		return exportPosition{}, false
	}
	return exportPosition{CreatedAt: createdAt, ExportID: exportID}, true
}
