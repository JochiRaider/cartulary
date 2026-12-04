import type {
  WorkbookRecordReference,
  WorkbookRecordReferencePort,
} from "../ports/WorkbookRecordReferencePort";
import { createWorkbookOperationExecutor } from "./workbookOperationExecutor";

/** Core 03 REQ-03-325: 25 per page, 100 kept, 250 ms of stable selection. */
export const workbookRecordReferencePolicy: WorkbookRecordReferencePort["policy"] =
  Object.freeze({
    pageSize: 25,
    retainedLimit: 100,
    settledSelectionMs: 250,
  });

/**
 * Reads `listRecordReferences` for both directions. The route is record
 * scoped and live authorized; the caller's incident needs no parameter.
 */
export function createWorkbookRecordReferenceReader(options: {
  readonly apiBase: string | undefined;
}): WorkbookRecordReferencePort {
  const operations = createWorkbookOperationExecutor(options);
  const { pageSize } = workbookRecordReferencePolicy;
  return {
    policy: workbookRecordReferencePolicy,
    async page(recordId, cursor, signal) {
      if (signal.aborted) return { kind: "aborted" };
      let responseAccepted = false;
      try {
        const result = await operations.execute({
          operationID: "listRecordReferences",
          pathParameters: { record_id: recordId },
          query: {
            limit: pageSize,
            ...(cursor === null ? {} : { cursor_token: cursor }),
          },
          signal,
        });
        if (signal.aborted) return { kind: "aborted" };
        if (result.kind === "rejected") return result;
        responseAccepted = true;
        const { data, meta } = result.value;
        if (
          data.record_id !== recordId ||
          meta.paging.limit !== pageSize ||
          data.items.length > pageSize ||
          new Set(data.items.map((item) => item.item_ref)).size !==
            data.items.length ||
          (meta.paging.has_more
            ? !meta.paging.next_cursor || meta.paging.next_cursor === cursor
            : meta.paging.next_cursor !== null)
        )
          throw new Error("Invalid record reference page");
        return {
          kind: "accepted",
          value: {
            items: data.items.map(
              (item): WorkbookRecordReference => ({
                itemRef: item.item_ref,
                direction: item.direction,
                fieldKey: item.field_key,
                recordId: item.record_id,
                displayText: item.display_text,
                viewSchemaId: item.view_schema_id ?? null,
              }),
            ),
            nextCursor: meta.paging.has_more ? meta.paging.next_cursor : null,
          },
        };
      } catch {
        return signal.aborted
          ? { kind: "aborted" }
          : {
              kind: "rejected",
              failure: {
                kind: responseAccepted ? "invalid_contract" : "retryable",
                message: responseAccepted
                  ? "The reference list was invalid."
                  : "References could not be loaded.",
              },
            };
      }
    },
  };
}
