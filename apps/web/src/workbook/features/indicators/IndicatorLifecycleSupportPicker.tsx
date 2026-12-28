import { indicatorLifecycleTestId } from "@cartulary/ui-contracts";
import { requireViewContract } from "@cartulary/view-contracts";
import { useEffect, useMemo, useState, useSyncExternalStore } from "react";
import {
  Button,
  FieldGroup,
  FieldLabelText,
} from "../../../shared/controls/controls";
import { ListAppend } from "../../../shared/ListAppend";
import {
  workbookFormFieldStackStyle as lifecycleField,
  workbookFormInputStyle as lifecycleInput,
  workbookFormFieldsStyle as lifecycleStack,
  workbookFormPreservedTextStyle as lifecycleText,
} from "../../components/workbookFormStyles";
import { genericReferenceOptionsFromRows } from "../../models/genericWorkbookModel";
import {
  emptyWorkbookQueryState,
  type WorkbookQueryState,
} from "../../models/workbookQuery";
import {
  listWorkbookSurfaceRegistryEntries,
  timelineViewSchemaId,
} from "../../models/workbookSurfaceRegistry";
import type { IndicatorSupportReference } from "./indicatorLifecycleModel";
import type { IndicatorLifecycleOwnerPort } from "./indicatorLifecycleOperation";
import { IndicatorLifecyclePaging } from "./indicatorLifecyclePaging";

export function IndicatorLifecycleSupportPicker({
  owner,
  selected,
  disabled,
  onChange,
}: {
  owner: IndicatorLifecycleOwnerPort;
  selected: readonly IndicatorSupportReference[];
  disabled: boolean;
  onChange: (value: readonly IndicatorSupportReference[]) => void;
}) {
  const [viewId, setViewId] = useState<string>(timelineViewSchemaId);
  const [query, setQuery] = useState<WorkbookQueryState>(
    emptyWorkbookQueryState,
  );
  const [text, setText] = useState("");
  const [fieldKey, setFieldKey] = useState("");
  const generation = owner.getSnapshot().generation;
  const contract = requireViewContract(viewId);
  const searchFields = contract.fields.filter(
    (field) =>
      field.filterOps.includes("full_text") ||
      field.filterOps.includes("prefix"),
  );
  const field =
    searchFields.find((field) => field.fieldKey === fieldKey) ??
    searchFields[0];
  const pages = useMemo(() => {
    void generation;
    return new IndicatorLifecyclePaging(
      (cursor, signal) => owner.records(viewId, query, cursor, signal),
      (row) => row.record_id,
    );
  }, [owner, viewId, query, generation]);
  const state = useSyncExternalStore(pages.subscribe, pages.getSnapshot);
  useEffect(() => {
    void pages.load();
    return () => pages.dispose();
  }, [pages]);
  const options = genericReferenceOptionsFromRows(viewId, [...state.items]);
  return (
    <FieldGroup
      frame="bounded"
      data-testid={indicatorLifecycleTestId("support")}
      disabled={disabled}
      style={lifecycleStack}
    >
      <legend>Supporting records (optional)</legend>
      <p style={lifecycleText}>
        Choose records from this incident. You can leave support empty.
      </p>
      {selected.length ? (
        <ul>
          {selected.map((item) => (
            <li key={item.recordId}>
              {item.label}{" "}
              <Button
                tone="secondary"
                aria-label={`Remove support ${item.label}`}
                onClick={() =>
                  onChange(
                    selected.filter(
                      (candidate) => candidate.recordId !== item.recordId,
                    ),
                  )
                }
              >
                Remove
              </Button>
            </li>
          ))}
        </ul>
      ) : (
        <p style={lifecycleText}>No supporting records selected.</p>
      )}
      <label style={lifecycleField}>
        <FieldLabelText>Record surface</FieldLabelText>
        <select
          style={lifecycleInput}
          value={viewId}
          onChange={(event) => {
            setViewId(event.target.value);
            setQuery(emptyWorkbookQueryState());
            setText("");
            setFieldKey("");
          }}
        >
          {listWorkbookSurfaceRegistryEntries().map((entry) => (
            <option key={entry.viewSchemaId} value={entry.viewSchemaId}>
              {entry.title}
            </option>
          ))}
        </select>
      </label>
      {field ? (
        <>
          <label style={lifecycleField}>
            <FieldLabelText>Search field</FieldLabelText>
            <select
              style={lifecycleInput}
              value={field.fieldKey}
              onChange={(event) => setFieldKey(event.target.value)}
            >
              {searchFields.map((candidate) => (
                <option key={candidate.fieldKey} value={candidate.fieldKey}>
                  {candidate.label}
                </option>
              ))}
            </select>
          </label>
          <label style={lifecycleField}>
            <FieldLabelText>
              {field.filterOps.includes("full_text")
                ? "Search words"
                : "Starts with"}
            </FieldLabelText>
            <input
              style={lifecycleInput}
              value={text}
              onChange={(event) => setText(event.target.value)}
            />
          </label>
          <Button
            tone="secondary"
            onClick={() =>
              setQuery({
                ...emptyWorkbookQueryState(),
                filters:
                  text === ""
                    ? []
                    : [
                        {
                          fieldKey: field.fieldKey,
                          op: field.filterOps.includes("full_text")
                            ? "full_text"
                            : "prefix",
                          arg: field.filterOps.includes("full_text")
                            ? { query: text }
                            : { value: text },
                        },
                      ],
              })
            }
          >
            Find supporting records
          </Button>
        </>
      ) : null}
      {options.length ? (
        <ul>
          {options.map((item) => (
            <li key={item.recordId}>
              <label>
                <input
                  type="checkbox"
                  value={item.recordId}
                  checked={selected.some(
                    (candidate) => candidate.recordId === item.recordId,
                  )}
                  onChange={(event) =>
                    onChange(
                      event.target.checked
                        ? [...selected, item]
                        : selected.filter(
                            (candidate) => candidate.recordId !== item.recordId,
                          ),
                    )
                  }
                />{" "}
                {item.label}
              </label>
            </li>
          ))}
        </ul>
      ) : state.phase === "ready" ? (
        <p>No matching supporting records.</p>
      ) : null}
      <LifecyclePagingFeedback
        pages={pages}
        state={state}
        label="supporting records"
      />
    </FieldGroup>
  );
}

export function LifecyclePagingFeedback<T>({
  pages,
  state,
  label,
  controlsOnly = false,
}: {
  pages: IndicatorLifecyclePaging<T>;
  state: ReturnType<IndicatorLifecyclePaging<T>["getSnapshot"]>;
  label: string;
  controlsOnly?: boolean;
}) {
  return (
    <>
      {!controlsOnly &&
      ["initial_loading", "loading_more", "refreshing"].includes(
        state.phase,
      ) ? (
        <p role="status">
          {state.phase === "loading_more"
            ? "Loading more"
            : state.phase === "refreshing"
              ? "Refreshing"
              : "Loading"}{" "}
          {label}…
        </p>
      ) : null}
      {state.failure ? (
        <div>
          {controlsOnly ? null : (
            <p role="status">
              {state.failure.message}
              {state.items.length
                ? " Previously loaded results remain visible and may be incomplete or stale."
                : ""}
            </p>
          )}
          <Button tone="secondary" onClick={() => void pages.retry()}>
            {state.restartRequired ? `Restart ${label}` : `Retry ${label}`}
          </Button>
        </div>
      ) : null}
      <ListAppend
        label={<>Load more {label}</>}
        more={
          state.hasMore &&
          (state.phase === "ready" || state.phase === "loading_more")
        }
        pending={state.phase === "loading_more"}
        onAppend={() => void pages.more()}
      />
    </>
  );
}
