package imports_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	importtest "github.com/JochiRaider/cartulary/internal/modules/imports/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/fixtureartifacts"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// The graph query measurement is informative evidence for one question: what
// a graph query costs over a table at the default accepted-row limit. Its
// source is 400,000 rows as wide as the NF-FIX-029 export whose endpoints give
// exactly the default result caps, 5,000 vertices and 10,000 edges. It imports
// the source through the public path, asks the public graph query route for
// the default graph, observes the statement the server reads the rows with,
// and has PostgreSQL time that statement. It asserts what the route answers
// and no duration.
const networkFlowGraphQueryArtifact = "network-flow-graph-query-measurement.json"

const (
	graphMeasurementServers  = 50
	graphMeasurementVertices = 5000
	graphMeasurementEdges    = 10000
	// A read of at least this many rows is one of the graph's own.
	graphMeasurementRowRead = 1000
)

// graphMeasurementEdge is edge p of the measured graph. Every client reaches
// two servers and every server the next two, so a few vertices are busy and
// most are not, as in a flow export.
func graphMeasurementEdge(p int) (from, to int) {
	clientEdges := 2 * (graphMeasurementVertices - graphMeasurementServers)
	if p < clientEdges {
		client := p / 2
		server := client % graphMeasurementServers
		if p%2 == 1 {
			server = (server + 1 + (client/graphMeasurementServers)%(graphMeasurementServers-1)) % graphMeasurementServers
		}
		return graphMeasurementServers + client, server
	}
	q := p - clientEdges
	server := q % graphMeasurementServers
	return server, (server + 1 + q/graphMeasurementServers) % graphMeasurementServers
}

// graphMeasurementAddress is vertex v's address. Every address is eleven
// bytes, the mean of the export row's two, so a row keeps the export's length.
func graphMeasurementAddress(v int) string {
	return "10.1." + strconv.Itoa(100+v/90) + "." + strconv.Itoa(10+v%90)
}

// graphMeasurementSource is the export-width source with one change to each
// row: row i is a flow of edge i modulo the edge count that starts i seconds
// after the first, so every edge has the same number of rows and the rows are
// in time order, as an export's are.
type graphMeasurementSource struct {
	header, before, after string
	rows                  int
	size                  int64
	analytical            analyticalTestSource
}

func newGraphMeasurementSource(t *testing.T, rows int) graphMeasurementSource {
	t.Helper()
	export := newExportWidthSource(rows)
	cells := strings.SplitN(export.row, ",", 3)
	const times = "2026-07-10T12:00:00Z,2026-07-10T12:00:05Z"
	before, after, found := strings.Cut(cells[len(cells)-1], times)
	if len(cells) != 3 || !found {
		t.Fatal("the export-width row no longer begins with two addresses and holds its two times")
	}
	source := graphMeasurementSource{header: export.header, before: before, after: after, rows: rows}
	digest := sha256.New()
	source.size, _ = io.Copy(digest, source.reader())
	if source.size != export.size {
		t.Fatalf("the measured source is %d bytes; the export-width source is %d", source.size, export.size)
	}
	source.analytical = analyticalTestSource{headers: export.analytical.headers, sha256: hex.EncodeToString(digest.Sum(nil))}
	return source
}

func (s graphMeasurementSource) reader() io.Reader {
	return io.MultiReader(strings.NewReader(s.header), &graphMeasurementRows{source: s})
}

// graphMeasurementRows writes one row at a time without holding the source.
type graphMeasurementRows struct {
	source  graphMeasurementSource
	next    int
	row     []byte
	pending []byte
}

var graphMeasurementFirstStart = time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)

func (r *graphMeasurementRows) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		if len(r.pending) == 0 {
			if r.next == r.source.rows {
				break
			}
			from, to := graphMeasurementEdge(r.next % graphMeasurementEdges)
			start := graphMeasurementFirstStart.Add(time.Duration(r.next) * time.Second)
			r.row = append(r.row[:0], graphMeasurementAddress(from)...)
			r.row = append(r.row, ',')
			r.row = append(r.row, graphMeasurementAddress(to)...)
			r.row = append(r.row, ',')
			r.row = append(r.row, r.source.before...)
			r.row = start.AppendFormat(r.row, "2006-01-02T15:04:05Z")
			r.row = append(r.row, ',')
			r.row = start.Add(5*time.Second).AppendFormat(r.row, "2006-01-02T15:04:05Z")
			r.row = append(r.row, r.source.after...)
			r.pending = r.row
			r.next++
		}
		copied := copy(p[n:], r.pending)
		n += copied
		r.pending = r.pending[copied:]
	}
	if n == 0 {
		return 0, io.EOF
	}
	return n, nil
}

// graphReadCapture observes the statements the server runs that return rows
// while a window is open: each one's text and arguments, how many rows the
// server read of it and how long the read took.
type graphReadCapture struct {
	mu    sync.Mutex
	db    dbport.DB
	open  bool
	reads []*graphRead
}

type graphRead struct {
	sql              string
	args             []any
	started          time.Time
	firstRow, closed time.Duration
	rows             int
}

func (c *graphReadCapture) wrap(db dbport.DB) dbport.DB {
	c.db = db
	return graphReadDB{DB: db, capture: c}
}

// during returns the statements that began while run was under way.
func (c *graphReadCapture) during(run func()) []graphRead {
	c.mu.Lock()
	c.open, c.reads = true, nil
	c.mu.Unlock()
	run()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.open = false
	reads := make([]graphRead, len(c.reads))
	for i, read := range c.reads {
		reads[i] = *read
	}
	return reads
}

func (c *graphReadCapture) query(ctx context.Context, query func(context.Context, string, ...any) (pgx.Rows, error), sql string, args []any) (pgx.Rows, error) {
	started := time.Now()
	rows, err := query(ctx, sql, args...)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil || !c.open {
		return rows, err
	}
	read := &graphRead{sql: sql, args: args, started: started}
	c.reads = append(c.reads, read)
	return &graphReadRows{Rows: rows, capture: c, read: read}, nil
}

type graphReadDB struct {
	dbport.DB
	capture *graphReadCapture
}

func (d graphReadDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return d.capture.query(ctx, d.DB.Query, sql, args)
}

func (d graphReadDB) BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error) {
	tx, err := d.DB.BeginTx(ctx, options)
	if err != nil {
		return tx, err
	}
	return graphReadTx{Tx: tx, capture: d.capture}, nil
}

type graphReadTx struct {
	pgx.Tx
	capture *graphReadCapture
}

func (tx graphReadTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return tx.capture.query(ctx, tx.Tx.Query, sql, args)
}

type graphReadRows struct {
	pgx.Rows
	capture *graphReadCapture
	read    *graphRead
}

func (r *graphReadRows) Next() bool {
	more := r.Rows.Next()
	r.capture.mu.Lock()
	defer r.capture.mu.Unlock()
	if more {
		if r.read.rows == 0 {
			r.read.firstRow = time.Since(r.read.started)
		}
		r.read.rows++
	}
	return more
}

func (r *graphReadRows) Close() {
	r.Rows.Close()
	r.capture.mu.Lock()
	defer r.capture.mu.Unlock()
	if r.read.closed == 0 {
		r.read.closed = time.Since(r.read.started)
	}
}

// graphRowReadObservation is one statement of at least graphMeasurementRowRead
// rows as the server ran it. ReadMS runs from the statement's start to the
// close of its rows, so it holds PostgreSQL's work, the transfer, and the
// server's own work on each row before it asks for the next.
type graphRowReadObservation struct {
	Rows       int     `json:"rows"`
	FirstRowMS float64 `json:"first_row_ms"`
	ReadMS     float64 `json:"read_ms"`
}

type graphQueryObservation struct {
	Query              string  `json:"query"`
	IncludeExampleRefs bool    `json:"include_example_row_refs"`
	HeadersMS          float64 `json:"response_headers_ms"`
	BodyMS             float64 `json:"response_body_ms"`
	ResponseBytes      int     `json:"response_bytes"`
	// The answer as it crossed the wire: in gzip form for the request that
	// accepts one (Core 01 REQ-01-727), and as itself for the others.
	ContentCoding     string                    `json:"content_coding"`
	WireBytes         int                       `json:"wire_bytes"`
	Vertices          int                       `json:"vertices"`
	Edges             int                       `json:"edges"`
	ExampleRowRefs    int                       `json:"example_row_refs"`
	RowReads          []graphRowReadObservation `json:"row_reads"`
	SmallerStatements int                       `json:"statements_of_fewer_rows"`
	// The process holds the server and this test's client. The peak is the
	// greatest since the request began where PeakIsOfRequest is true, and
	// the greatest since the process began where it is not.
	ProcessRSSBefore uint64 `json:"process_resident_before_bytes"`
	ProcessPeakRSS   uint64 `json:"process_peak_resident_bytes"`
	PeakIsOfRequest  bool   `json:"peak_is_of_request"`
	// Processor time of the same process from the request to its last byte.
	ProcessCPUMS float64 `json:"process_cpu_ms"`
}

// graphRowReadPlan is PostgreSQL's own account of one statement: the time to
// run it and to put its rows in the form they are sent in, how much it sends,
// and how it sorts.
type graphRowReadPlan struct {
	Statement       string   `json:"statement"`
	Rows            int      `json:"rows"`
	ExecutionMS     float64  `json:"execution_ms"`
	SerializationMS float64  `json:"serialization_ms"`
	OutputKB        float64  `json:"output_kilobytes"`
	NodeTypes       []string `json:"node_types"`
	IndexNames      []string `json:"index_names,omitempty"`
	PresortedKey    []string `json:"presorted_key,omitempty"`
	SortMethods     []string `json:"sort_methods,omitempty"`
	SortPeakMemory  float64  `json:"sort_peak_memory_kilobytes,omitempty"`
	SortPeakDisk    float64  `json:"sort_peak_disk_kilobytes,omitempty"`
	TempWrittenKB   float64  `json:"temp_written_kilobytes"`
}

type graphQueryEvidence struct {
	ArtifactKind  string  `json:"artifact_kind"`
	ClaimPosture  string  `json:"claim_posture"`
	ObservedAt    string  `json:"observed_at"`
	GoMaxProcs    int     `json:"gomaxprocs"`
	NumCPU        int     `json:"num_cpu"`
	SourceRows    int     `json:"source_rows"`
	SourceBytes   int64   `json:"source_bytes"`
	SourceColumns int     `json:"source_columns"`
	ImportMS      float64 `json:"import_ms"`
	// Whether PostgreSQL had gathered the rows table's statistics before
	// the first query. An import does not ask for them; autovacuum gathers
	// them some time after it.
	RowsAnalyzedBefore bool                    `json:"rows_table_analyzed_before_queries"`
	Queries            []graphQueryObservation `json:"queries"`
	RowReadPlans       []graphRowReadPlan      `json:"row_read_plans"`
}

func TestNetworkFlowDefaultLimitGraphQueryMeasurement(t *testing.T) {
	capture := &graphReadCapture{}
	h, login, incident := sourceAdmissionHarnessObserving(t, nil, capture)
	limits := h.Server.Config.NetworkFlowActivity.EffectiveResourceLimits()
	if limits.MaxAcceptedRowsPerTable != 400000 || limits.MaxContributingRowsPerGraph != 400000 || limits.MaxGraphVertices != graphMeasurementVertices || limits.MaxGraphEdges != graphMeasurementEdges {
		t.Fatalf("defaults are not in effect: accepted=%d contributing=%d vertices=%d edges=%d", limits.MaxAcceptedRowsPerTable, limits.MaxContributingRowsPerGraph, limits.MaxGraphVertices, limits.MaxGraphEdges)
	}
	source := newGraphMeasurementSource(t, int(limits.MaxAcceptedRowsPerTable))
	evidence := graphQueryEvidence{
		ArtifactKind:  "cartulary.network_flow_graph_query_measurement.v1",
		ClaimPosture:  "informative_environment_specific",
		ObservedAt:    time.Now().UTC().Format(time.RFC3339Nano),
		GoMaxProcs:    runtime.GOMAXPROCS(0),
		NumCPU:        runtime.NumCPU(),
		SourceRows:    source.rows,
		SourceBytes:   source.size,
		SourceColumns: len(source.analytical.headers),
	}
	// What was observed is kept when a later step fails, since a failure at
	// this size is itself the evidence.
	t.Cleanup(func() {
		root, err := fixtureartifacts.SelectedUnitRoot()
		if err != nil {
			t.Logf("graph query evidence not retained: %v", err)
			return
		}
		raw, err := json.MarshalIndent(evidence, "", "  ")
		if err != nil {
			t.Error(err)
			return
		}
		if err := os.WriteFile(filepath.Join(root, networkFlowGraphQueryArtifact), append(raw, '\n'), 0o600); err != nil {
			t.Error(err)
		}
	})

	importStarted := time.Now()
	session, unit := importtest.StreamCSVSession(t, h.Server.HTTP.URL, login, incident, "graph-measurement-source", source.reader(), "graph-measurement.csv")
	assertPublicAnalyticalSource(t, h, login, session, unit, source.analytical, true, true, source.rows)
	evidence.ImportMS = milliseconds(time.Since(importStarted))
	var tableID string
	if err := h.DB.QueryRowContext(t.Context(), `SELECT t.network_flow_table_id FROM network_flow_tables t JOIN import_committed_sources s USING(committed_source_id) WHERE s.origin_import_session_id::text=$1`, session).Scan(&tableID); err != nil {
		t.Fatalf("resolve measured table: %v", err)
	}

	analyzed := func() bool {
		var known bool
		if err := h.DB.QueryRowContext(t.Context(), `SELECT last_analyze IS NOT NULL OR last_autoanalyze IS NOT NULL FROM pg_stat_user_tables WHERE schemaname = 'public' AND relname = 'network_flow_rows'`).Scan(&known); err != nil {
			t.Fatalf("read the rows table's statistics state: %v", err)
		}
		return known
	}
	evidence.RowsAnalyzedBefore = analyzed()

	var rowRead *graphRead
	ask := func(name string, examples bool, accepted string) {
		var observation graphQueryObservation
		reads := capture.during(func() {
			observation = measureGraphQuery(t, h.Server.HTTP.URL, login, incident, tableID, name, examples, accepted)
		})
		for i := range reads {
			read := &reads[i]
			if read.rows < graphMeasurementRowRead {
				observation.SmallerStatements++
				continue
			}
			observation.RowReads = append(observation.RowReads, graphRowReadObservation{Rows: read.rows, FirstRowMS: milliseconds(read.firstRow), ReadMS: milliseconds(read.closed)})
			if rowRead == nil || read.rows > rowRead.rows {
				rowRead = read
			}
		}
		evidence.Queries = append(evidence.Queries, observation)
		t.Logf("graph query %s: headers=%.0fms body=%.0fms bytes=%d coding=%s wire=%d vertices=%d edges=%d example_refs=%d row_reads=%+v",
			observation.Query, observation.HeadersMS, observation.BodyMS, observation.ResponseBytes, observation.ContentCoding, observation.WireBytes, observation.Vertices, observation.Edges, observation.ExampleRowRefs, observation.RowReads)
		if len(observation.RowReads) != 1 || observation.RowReads[0].Rows != source.rows {
			t.Fatalf("graph query %s read its rows with %d statements of at least %d rows; want one of %d rows", name, len(observation.RowReads), graphMeasurementRowRead, source.rows)
		}
	}
	// The Graph view asks without example row references. The second
	// request repeats the first with the rows already read once.
	ask("default_graph_first", false, "identity")
	ask("default_graph_repeated", false, "identity")
	ask("default_graph_in_gzip_form", false, "gzip")
	ask("default_graph_with_example_row_refs", true, "identity")
	evidence.RowReadPlans = append(evidence.RowReadPlans, planGraphRowRead(t, capture.db, "as_the_server_ran_it", rowRead.sql, rowRead.args, source.rows))

	// The same once the table's statistics exist, as they do some time
	// after an import.
	if _, err := h.DB.ExecContext(t.Context(), `ANALYZE public.network_flow_rows`); err != nil {
		t.Fatalf("analyze the rows table: %v", err)
	}
	ask("default_graph_after_analyze", false, "identity")
	evidence.RowReadPlans = append(evidence.RowReadPlans, planGraphRowRead(t, capture.db, "as_the_server_ran_it_after_analyze", rowRead.sql, rowRead.args, source.rows))
}

func measureGraphQuery(t *testing.T, serverURL string, login authcookietest.AuthCookies, incident, tableID, name string, examples bool, accepted string) graphQueryObservation {
	t.Helper()
	body := map[string]any{
		"schema_id":   "cartulary.network_flow.graph_query_request.v3",
		"table_scope": map[string]any{"mode": "active_table", "active_table_id": tableID},
		"aggregation": map[string]any{"mode": "default_flow_edge_v1", "include_example_row_refs": examples},
	}
	// Memory a finished request no longer uses is returned first, so the
	// reading before the request is of what the process still holds.
	debug.FreeOSMemory()
	residentBefore := graphMeasurementStatus("VmRSS:")
	// Writing 5 asks the kernel to start the process's peak again from here.
	peakReset := os.WriteFile("/proc/self/clear_refs", []byte("5"), 0o200) == nil
	processorBefore := graphMeasurementProcessorTime(t)
	started := time.Now()
	// Naming Accept-Encoding keeps the client from decoding by itself.
	resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, serverURL+"/api/v1/incidents/"+incident+"/network-flow/graphs/query", body,
		httptestx.WithCookies(login.Session), httptestx.WithHeader("Accept-Encoding", accepted))
	headers := time.Since(started)
	defer func() { _ = resp.Body.Close() }()
	wire, err := io.ReadAll(resp.Body)
	total := time.Since(started)
	processor := graphMeasurementProcessorTime(t) - processorBefore
	residentPeak := graphMeasurementStatus("VmHWM:")
	if err != nil {
		t.Fatalf("read graph query %s after %v: %v", name, total.Round(time.Millisecond), err)
	}
	raw, coding := wire, "identity"
	if resp.Header.Get("Content-Encoding") == "gzip" {
		coding = "gzip"
		form, err := gzip.NewReader(bytes.NewReader(wire))
		if err != nil {
			t.Fatalf("read the gzip form of graph query %s: %v", name, err)
		}
		if raw, err = io.ReadAll(form); err != nil {
			t.Fatalf("decode graph query %s: %v", name, err)
		}
	}
	if resp.StatusCode == http.StatusOK && coding != accepted {
		t.Fatalf("graph query %s was sent as %s to a request that prefers %s", name, coding, accepted)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("graph query %s answered %d after %v: %.400s", name, resp.StatusCode, total.Round(time.Millisecond), raw)
	}
	var envelope struct {
		Data struct {
			Projection struct {
				Vertices []json.RawMessage `json:"vertices"`
				Edges    []json.RawMessage `json:"edges"`
			} `json:"graph_projection_result"`
			EdgeAnnotations []struct {
				ExampleRowRefs []json.RawMessage `json:"example_row_refs"`
			} `json:"edge_annotations"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatalf("decode graph query %s: %v", name, err)
	}
	observation := graphQueryObservation{
		Query: name, IncludeExampleRefs: examples,
		HeadersMS: milliseconds(headers), BodyMS: milliseconds(total), ResponseBytes: len(raw), ContentCoding: coding, WireBytes: len(wire),
		Vertices: len(envelope.Data.Projection.Vertices), Edges: len(envelope.Data.Projection.Edges),
		ProcessRSSBefore: residentBefore, ProcessPeakRSS: residentPeak, PeakIsOfRequest: peakReset,
		ProcessCPUMS: milliseconds(processor),
	}
	for _, annotation := range envelope.Data.EdgeAnnotations {
		observation.ExampleRowRefs += len(annotation.ExampleRowRefs)
	}
	if observation.Vertices != graphMeasurementVertices || observation.Edges != graphMeasurementEdges {
		t.Fatalf("graph query %s answered %d vertices and %d edges; want %d and %d", name, observation.Vertices, observation.Edges, graphMeasurementVertices, graphMeasurementEdges)
	}
	if examples != (observation.ExampleRowRefs > 0) {
		t.Fatalf("graph query %s answered %d example row references with include_example_row_refs=%v", name, observation.ExampleRowRefs, examples)
	}
	return observation
}

// graphMeasurementProcessorTime is what this process has used so far.
func graphMeasurementProcessorTime(t *testing.T) time.Duration {
	t.Helper()
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		t.Fatalf("read the process's processor time: %v", err)
	}
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}

// planGraphRowRead has PostgreSQL run and time one statement with the
// arguments the server gave it, and the cost of sending its rows.
func planGraphRowRead(t *testing.T, db dbport.DB, name, statement string, args []any, wantRows int) graphRowReadPlan {
	t.Helper()
	var raw []byte
	if err := db.QueryRow(t.Context(), "EXPLAIN (ANALYZE, BUFFERS, SERIALIZE BINARY, FORMAT JSON) "+statement, args...).Scan(&raw); err != nil {
		t.Fatalf("plan the graph row read %s: %v", name, err)
	}
	var plans []map[string]any
	if err := json.Unmarshal(raw, &plans); err != nil || len(plans) != 1 {
		t.Fatalf("decode the plan of the graph row read %s: %v", name, err)
	}
	number := func(object map[string]any, key string) float64 {
		value, _ := object[key].(float64)
		return value
	}
	texts := func(value any) []string {
		items, _ := value.([]any)
		out := make([]string, 0, len(items))
		for _, item := range items {
			if text, ok := item.(string); ok {
				out = append(out, text)
			}
		}
		return out
	}
	plan := graphRowReadPlan{Statement: name, ExecutionMS: number(plans[0], "Execution Time")}
	if serialization, ok := plans[0]["Serialization"].(map[string]any); ok {
		plan.SerializationMS = number(serialization, "Time")
		plan.OutputKB = number(serialization, "Output Volume")
	}
	root, _ := plans[0]["Plan"].(map[string]any)
	plan.Rows = int(number(root, "Actual Rows"))
	// Blocks written to temporary files are counted on the node that wrote
	// them and on every node above it, so the root holds the total.
	plan.TempWrittenKB = number(root, "Temp Written Blocks") * 8
	sortSpace := func(groups any) {
		group, _ := groups.(map[string]any)
		plan.SortMethods = append(plan.SortMethods, texts(group["Sort Methods Used"])...)
		if memory, ok := group["Sort Space Memory"].(map[string]any); ok {
			plan.SortPeakMemory = max(plan.SortPeakMemory, number(memory, "Peak Sort Space Used"))
		}
		if disk, ok := group["Sort Space Disk"].(map[string]any); ok {
			plan.SortPeakDisk = max(plan.SortPeakDisk, number(disk, "Peak Sort Space Used"))
		}
	}
	var walk func(map[string]any)
	walk = func(node map[string]any) {
		kind, _ := node["Node Type"].(string)
		plan.NodeTypes = append(plan.NodeTypes, kind)
		if index, ok := node["Index Name"].(string); ok {
			plan.IndexNames = append(plan.IndexNames, index)
		}
		plan.PresortedKey = append(plan.PresortedKey, texts(node["Presorted Key"])...)
		// A sort of the whole input names one method; an incremental sort
		// names those of its groups.
		if method, ok := node["Sort Method"].(string); ok {
			plan.SortMethods = append(plan.SortMethods, method)
			if space, _ := node["Sort Space Type"].(string); space == "Disk" {
				plan.SortPeakDisk = max(plan.SortPeakDisk, number(node, "Sort Space Used"))
			} else {
				plan.SortPeakMemory = max(plan.SortPeakMemory, number(node, "Sort Space Used"))
			}
		}
		sortSpace(node["Full-sort Groups"])
		sortSpace(node["Pre-sorted Groups"])
		children, _ := node["Plans"].([]any)
		for _, child := range children {
			if next, ok := child.(map[string]any); ok {
				walk(next)
			}
		}
	}
	walk(root)
	if plan.Rows != wantRows {
		t.Fatalf("the graph row read %s returned %d rows; want %d", name, plan.Rows, wantRows)
	}
	t.Logf("graph row read %s: execution=%.0fms serialization=%.0fms output=%.0fkB temp=%.0fkB sort=%v", name, plan.ExecutionMS, plan.SerializationMS, plan.OutputKB, plan.TempWrittenKB, plan.SortMethods)
	return plan
}

// graphMeasurementStatus is one size of this process as the kernel states it,
// in bytes, or zero where it states none.
func graphMeasurementStatus(name string) uint64 {
	body, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(body), "\n") {
		if fields := strings.Fields(line); len(fields) >= 2 && fields[0] == name {
			kilobytes, _ := strconv.ParseUint(fields[1], 10, 64)
			return kilobytes * 1024
		}
	}
	return 0
}
