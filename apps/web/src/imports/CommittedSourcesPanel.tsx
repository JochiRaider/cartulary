import { useEffect, useRef, useState } from "react";
import { boundedRead } from "../services/asyncObservation";
import {
  type ImportClient,
  importFailureMessage,
} from "../services/importClient";
import type {
  CommittedImportSource,
  CommittedImportSourcesPage,
} from "../services/importContractAdapter";
import { Button, ButtonLink } from "../shared/controls/controls";
import { ListTimestamp } from "../shared/listTimestamp";
import {
  workbookFormFieldsStyle,
  workbookFormHeadingStyle,
  workbookFormMessageStyle,
  workbookReferenceIdentityStyle,
  workbookTypography,
} from "../workbook/components/workbookFormStyles";

type SourceSummary =
  CommittedImportSourcesPage["data"]["committed_sources"][number];

/** The sources read so far and the reading of the page after them. */
type SourceList =
  | { readonly kind: "loading" }
  | { readonly kind: "failed"; readonly message: string }
  | {
      readonly kind: "loaded";
      readonly sources: readonly SourceSummary[];
      /** The cursor of the page after the loaded rows, or null at the end. */
      readonly next: string | null;
      readonly more:
        | { readonly kind: "idle" }
        | { readonly kind: "loading" }
        | { readonly kind: "failed"; readonly message: string };
      /** The first row of the page added last, where focus goes after it. */
      readonly added: string | null;
    };

type SourceDetail =
  | { readonly kind: "loading" }
  | { readonly kind: "failed"; readonly message: string }
  | { readonly kind: "loaded"; readonly source: CommittedImportSource };

const unread = "Source details could not be loaded. Try again.";

/**
 * Read-only presentation: closing it aborts observations and drops protected
 * data.
 *
 * The list appends: Load more sources adds the next page under the rows
 * already shown. The loaded rows are kept while one source is open, so Back
 * to sources returns to the same list at the row that was opened.
 */
export function CommittedSourcesPanel({
  client,
  initialSourceId,
  recordId,
}: {
  readonly client: ImportClient;
  readonly initialSourceId: string | null;
  readonly recordId?: string | null;
}) {
  const [opened, setOpened] = useState<{
    readonly sourceId: string;
    readonly attempt: number;
  } | null>(
    initialSourceId === null ? null : { sourceId: initialSourceId, attempt: 0 },
  );
  const [detail, setDetail] = useState<SourceDetail>({ kind: "loading" });
  const [list, setList] = useState<SourceList>({ kind: "loading" });
  // The page being read: the first one has no cursor. Null while none is.
  // A panel opened on one source reads no list until the list is shown.
  const [reading, setReading] = useState<{ readonly cursor?: string } | null>(
    initialSourceId === null ? {} : null,
  );
  const listed = useRef(initialSourceId === null);
  const heading = useRef<HTMLHeadingElement>(null);
  const rows = useRef(new Map<string, HTMLButtonElement>());
  const loadMore = useRef<HTMLButtonElement | null>(null);
  // Where focus goes once the next render has drawn it.
  const focusNext = useRef<"heading" | { readonly row: string } | null>(
    "heading",
  );

  useEffect(() => {
    if (opened === null) return;
    const abort = new AbortController();
    void boundedRead(
      (signal) => client.readCommittedSource(opened.sourceId, signal),
      abort.signal,
    ).then(
      (result) => {
        if (abort.signal.aborted) return;
        setDetail(
          result.kind === "received"
            ? { kind: "loaded", source: result.value }
            : { kind: "failed", message: importFailureMessage(result.failure) },
        );
      },
      () => {
        if (!abort.signal.aborted)
          setDetail({ kind: "failed", message: unread });
      },
    );
    return () => abort.abort();
  }, [client, opened]);

  useEffect(() => {
    if (reading === null) return;
    const abort = new AbortController();
    const settle = (
      result:
        | { readonly page: CommittedImportSourcesPage }
        | { readonly message: string },
    ) => {
      if (abort.signal.aborted) return;
      setReading(null);
      setList((current) => {
        const before =
          reading.cursor !== undefined && current.kind === "loaded"
            ? current
            : null;
        if ("message" in result)
          return before
            ? { ...before, more: { kind: "failed", message: result.message } }
            : { kind: "failed", message: result.message };
        const sources = result.page.data.committed_sources;
        return {
          kind: "loaded",
          sources: before ? [...before.sources, ...sources] : sources,
          next: result.page.meta.paging?.next_cursor ?? null,
          more: { kind: "idle" },
          added: before ? (sources[0]?.committed_source_id ?? null) : null,
        };
      });
    };
    void boundedRead(
      (signal) =>
        client.listCommittedSources(
          reading.cursor,
          signal,
          recordId ?? undefined,
        ),
      abort.signal,
    ).then(
      (result) =>
        settle(
          result.kind === "received"
            ? { page: result.value }
            : { message: importFailureMessage(result.failure) },
        ),
      () => settle({ message: unread }),
    );
    return () => abort.abort();
  }, [client, reading, recordId]);

  // After paint, so the heading takes focus after the panel that holds this
  // one has placed its own opening focus.
  useEffect(() => {
    // The command that asked for a page leaves when the last page arrives.
    // If it held focus, focus goes to the first row that page added.
    const command = loadMore.current;
    if (
      command !== null &&
      !command.isConnected &&
      list.kind === "loaded" &&
      list.added !== null &&
      (document.activeElement === document.body ||
        document.activeElement === null)
    )
      focusNext.current = { row: list.added };
    if (command !== null && !command.isConnected) loadMore.current = null;
    const target = focusNext.current;
    if (target === null) return;
    const element =
      target === "heading" ? heading.current : rows.current.get(target.row);
    if (!element) return;
    focusNext.current = null;
    element.focus(target === "heading" ? { preventScroll: true } : undefined);
  });

  const open = (sourceId: string) => {
    setDetail({ kind: "loading" });
    setOpened((current) => ({
      sourceId,
      attempt: current?.sourceId === sourceId ? current.attempt + 1 : 0,
    }));
    focusNext.current = "heading";
  };
  const readFirstPage = () => {
    listed.current = true;
    setList({ kind: "loading" });
    setReading({});
    focusNext.current = "heading";
  };
  const back = () => {
    if (opened === null) return;
    setOpened(null);
    if (!listed.current) {
      readFirstPage();
      return;
    }
    // The row that was opened, when the list holds it.
    focusNext.current =
      list.kind === "loaded" &&
      list.sources.some(
        (source) => source.committed_source_id === opened.sourceId,
      )
        ? { row: opened.sourceId }
        : "heading";
  };
  const readMore = (next: string) => {
    setList((current) =>
      current.kind === "loaded"
        ? { ...current, more: { kind: "loading" } }
        : current,
    );
    setReading({ cursor: next });
  };

  const failed =
    opened === null
      ? list.kind === "failed"
        ? { message: list.message, retry: readFirstPage }
        : null
      : detail.kind === "failed"
        ? { message: detail.message, retry: () => open(opened.sourceId) }
        : null;
  const loading =
    opened === null ? list.kind === "loading" : detail.kind === "loading";
  return (
    <section
      aria-labelledby="committed-sources-heading"
      style={workbookFormFieldsStyle}
    >
      <h2
        id="committed-sources-heading"
        ref={heading}
        tabIndex={-1}
        style={workbookFormHeadingStyle}
      >
        Source history
      </h2>
      <p style={workbookFormMessageStyle}>
        Source files kept from imports, and the mappings used when they were
        applied. Current records may have been edited since import.
      </p>
      {recordId ? <p>Showing sources that produced this record.</p> : null}
      {opened !== null ? (
        <Button
          tone="secondary"
          style={{ justifySelf: "start" }}
          onClick={back}
        >
          Back to sources
        </Button>
      ) : null}
      {loading ? <p role="status">Loading sources…</p> : null}
      {failed ? (
        <div>
          <p role="alert">{failed.message}</p>
          <Button tone="secondary" onClick={failed.retry}>
            Retry source read
          </Button>
        </div>
      ) : null}
      {opened === null && list.kind === "loaded" ? (
        <SourceRows
          list={list}
          loadMore={loadMore}
          rows={rows.current}
          onOpen={open}
          onReadMore={readMore}
        />
      ) : null}
      {opened !== null && detail.kind === "loaded" ? (
        <SourceDetails client={client} source={detail.source} />
      ) : null}
    </section>
  );
}

function SourceRows({
  list,
  loadMore,
  onOpen,
  onReadMore,
  rows,
}: {
  readonly list: Extract<SourceList, { readonly kind: "loaded" }>;
  readonly loadMore: { current: HTMLButtonElement | null };
  readonly onOpen: (sourceId: string) => void;
  readonly onReadMore: (next: string) => void;
  readonly rows: Map<string, HTMLButtonElement>;
}) {
  const { more, next, sources } = list;
  return (
    <>
      {sources.length === 0 ? (
        <p>No committed import sources.</p>
      ) : (
        <ul
          style={{
            display: "grid",
            gap: "var(--ct-spacing-sm)",
            listStyle: "none",
            padding: 0,
            margin: 0,
          }}
        >
          {sources.map((source) => (
            <li key={source.committed_source_id}>
              <Button
                ref={(element) => {
                  if (element) rows.set(source.committed_source_id, element);
                  else rows.delete(source.committed_source_id);
                }}
                tone="secondary"
                onClick={() => onOpen(source.committed_source_id)}
              >
                {source.original_filename}
              </Button>
              <span style={workbookReferenceIdentityStyle}>
                Applied <ListTimestamp value={source.committed_at} />
              </span>
            </li>
          ))}
        </ul>
      )}
      {more.kind === "loading" ? (
        <p role="status">Loading more sources…</p>
      ) : null}
      {more.kind === "failed" ? <p role="alert">{more.message}</p> : null}
      {next !== null ? (
        // Never disabled natively: the command keeps focus while its page is
        // read, and a second press during the read does nothing.
        <Button
          ref={(element) => {
            if (element) loadMore.current = element;
          }}
          tone="secondary"
          style={{ justifySelf: "start" }}
          aria-disabled={more.kind === "loading"}
          onClick={() => {
            if (more.kind !== "loading") onReadMore(next);
          }}
        >
          Load more sources
        </Button>
      ) : null}
    </>
  );
}

function SourceDetails({
  client,
  source,
}: {
  readonly client: ImportClient;
  readonly source: CommittedImportSource;
}) {
  return (
    <>
      <h3 style={workbookFormHeadingStyle}>{source.original_filename}</h3>
      <dl style={{ ...workbookFormFieldsStyle, margin: 0 }}>
        {(
          [
            ["Applied at", source.committed_at],
            ["Original actor ID", source.created_by_user_id],
            ["Source ID", source.committed_source_id],
            ["Size in bytes", String(source.byte_size)],
            ["SHA-256", source.content_sha256],
            ["Source parser", source.parser_profile_id],
            ["Source parser version", source.parser_version],
            [
              "Applied target",
              source.target_view_schema_id || source.extension_profile_id,
            ],
            ["Source locator", source.locator],
            ["Source rectangle", source.source_rect_a1],
            ["Original import session", source.origin_import_session_id],
            ["Original import unit", source.origin_import_unit_id],
            ["Mapping fingerprint", source.mapping_fingerprint],
          ] as const
        ).map(([label, value]) => (
          <div key={label}>
            <dt
              style={{
                ...workbookTypography("metadata"),
                color: "var(--ct-colors-ink-muted)",
              }}
            >
              {label}
            </dt>
            <dd style={{ margin: 0, whiteSpace: "pre-wrap" }}>
              {value || "Not applicable"}
            </dd>
          </div>
        ))}
      </dl>
      <details>
        <summary style={{ ...workbookTypography("button"), cursor: "pointer" }}>
          Approved mapping
        </summary>
        <pre style={{ ...workbookTypography("mono"), whiteSpace: "pre-wrap" }}>
          {JSON.stringify(source.approved_mapping, null, 2)}
        </pre>
      </details>
      <ButtonLink
        tone="secondary"
        style={{ justifySelf: "start" }}
        href={client.committedSourceDownloadURL(source.committed_source_id)}
        download
      >
        Download original source
      </ButtonLink>
    </>
  );
}
