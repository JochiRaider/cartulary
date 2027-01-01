import type { networkFlowErrorMetadata } from "../services/networkFlowContractAdapter";
import { temporaryUnavailabilityText } from "../shared/publicError";

/**
 * What the page says of a failed Network Flow request (Design §13.1). The
 * words follow from the typed code and reason. They name no code, reason
 * token or limit key, and the server's own text is never among them.
 */
export type NetworkFlowFailureWords = {
  /** What happened, in one sentence that stands alone. */
  readonly brief: string;
  /** What the analyst can do about it, where there is something. */
  readonly way?: string;
};

type Registry = typeof networkFlowErrorMetadata;
type RouteCode<Entry> = Entry extends {
  readonly code: infer Code;
  readonly contexts: readonly (infer Context)[];
}
  ? "route" extends Context
    ? Code
    : never
  : never;
type NetworkFlowRouteCode = RouteCode<Registry["errors"][number]>;
type Reason = Registry["reason_registries"][number]["reason_codes"][number];

/** Words, or words that name the limit's value where the answer carries one. */
type Worded =
  | NetworkFlowFailureWords
  | ((limit: number | null) => NetworkFlowFailureWords);
type CodeWords = {
  readonly words: Worded;
  readonly reasons?: Partial<Record<Reason, Worded>>;
};

const correctQuery = "Correct it and apply the query again.";
const narrowGraph =
  "Narrow it with a filter, a shorter time window or fewer tables.";
const refreshTables = "Choose Refresh tables to see the current ones.";
const reloadPage = "Reload the page and try again.";

/** A limit's value with its noun: `5,000 vertices`. */
const limitNoun = (limit: number, one: string, many: string) =>
  `${limit.toLocaleString("en-US")} ${limit === 1 ? one : many}`;

/** A graph beyond a count limit: the limit by its value, and a way under it. */
const graphOver =
  (one: string, many: string, way = narrowGraph): Worded =>
  (limit) => ({
    brief:
      limit === null
        ? `The graph has more ${many} than a graph can have.`
        : `The graph is over its limit of ${limitNoun(limit, one, many)}.`,
    way,
  });
/** A sum with more digits than a graph's sums can have. */
const sumOver =
  (sum: string): Worded =>
  (limit) => ({
    brief:
      limit === null
        ? `An edge's ${sum} total is larger than a graph can show.`
        : `An edge's ${sum} total is over the limit of ${limitNoun(limit, "digit", "digits")}.`,
    way: narrowGraph,
  });
/** An incident that already holds as many of something as it can. */
const incidentFull =
  (one: string, many: string, qualifier: string, way?: string): Worded =>
  (limit) => ({
    brief:
      limit === null
        ? `This incident has as many ${many} as it can have${qualifier}.`
        : `This incident is at its limit of ${limitNoun(limit, one, many)}${qualifier}.`,
    ...(way === undefined ? {} : { way }),
  });
/** A file beyond one of the limits of an import. */
const fileOver =
  (what: string, one: string, many: string): Worded =>
  (limit) => ({
    brief:
      limit === null
        ? `${what} has more ${many} than an import can take.`
        : `${what} is over the limit of ${limitNoun(limit, one, many)}.`,
    way: "Change the file and import it again.",
  });

/**
 * Every code a Network Flow route answers with. A code that joins the
 * registry without words of its own does not compile.
 */
const routeWords: Readonly<Record<NetworkFlowRouteCode, CodeWords>> = {
  network_flow_invalid_request: {
    words: {
      brief: "The server could not use this request.",
      way: reloadPage,
    },
  },
  network_flow_table_limit_exceeded: {
    words: incidentFull("Network Flow table", "Network Flow tables", ""),
    reasons: {
      active_table_limit_exceeded: incidentFull(
        "active Network Flow table",
        "active Network Flow tables",
        "",
        "Delete one to make room.",
      ),
      retained_table_limit_exceeded: incidentFull(
        "Network Flow table",
        "Network Flow tables",
        ", deleted ones included",
      ),
    },
  },
  network_flow_resource_limit_exceeded: {
    words: {
      brief: "This request is larger than Network Flow allows.",
      way: "Ask for less, with a filter, a shorter time window or fewer tables.",
    },
    reasons: {
      column_limit_exceeded: fileOver("The file", "column", "columns"),
      header_scalar_limit_exceeded: fileOver(
        "A column header",
        "character",
        "characters",
      ),
      cell_scalar_limit_exceeded: fileOver("A cell", "character", "characters"),
      row_limit_exceeded: fileOver("The file", "row", "rows"),
      accepted_row_limit_exceeded: fileOver(
        "The file",
        "accepted row",
        "accepted rows",
      ),
    },
  },
  network_flow_table_not_found: {
    words: { brief: "This table is no longer available.", way: refreshTables },
  },
  network_flow_table_not_active: {
    words: { brief: "This table was deleted.", way: refreshTables },
  },
  network_flow_table_version_conflict: {
    words: {
      brief: "This table changed after you opened it.",
      way: "Review the current table, then try again.",
    },
  },
  network_flow_invalid_display_name: {
    words: { brief: "This name cannot be used.", way: "Choose another." },
    reasons: {
      empty_display_name: { brief: "The name is empty.", way: "Enter a name." },
      display_name_too_long: {
        brief: "The name is too long.",
        way: "Shorten it.",
      },
      duplicate_display_name: {
        brief: "Another table already has this name.",
        way: "Choose another.",
      },
      forbidden_control: {
        brief: "The name has control characters.",
        way: "Remove them.",
      },
    },
  },
  network_flow_invalid_table_scope: {
    words: {
      brief: "The query's choice of tables is not valid.",
      way: correctQuery,
    },
    reasons: {
      selected_table_limit_exceeded: {
        brief: "The query has too many tables.",
        way: "Choose fewer tables.",
      },
      duplicate_table_id: {
        brief: "The query names a table twice.",
        way: correctQuery,
      },
      empty_resolved_scope: {
        brief: "The query has no table to read.",
        way: "Choose at least one table.",
      },
      table_not_active: {
        brief: "A table of the query was deleted.",
        way: "Choose other tables.",
      },
    },
  },
  network_flow_invalid_filter: {
    words: { brief: "A filter is not valid.", way: correctQuery },
    reasons: {
      unknown_field: {
        brief: "A filter names a field that these rows do not have.",
        way: correctQuery,
      },
      operator_not_allowed: {
        brief: "A filter compares its field in a way the field does not allow.",
        way: correctQuery,
      },
      invalid_value: {
        brief: "A filter's value does not fit its field.",
        way: correctQuery,
      },
      duplicate_in_value: {
        brief: "A filter lists the same value twice.",
        way: correctQuery,
      },
      duplicate_filter: {
        brief: "Two filters are the same.",
        way: "Remove one and apply the query again.",
      },
      empty_range: {
        brief: "A filter's range holds no value.",
        way: "Correct its bounds and apply the query again.",
      },
      too_many_filters: {
        brief: "The query has too many filters.",
        way: "Remove some and apply the query again.",
      },
    },
  },
  network_flow_invalid_sort: {
    words: {
      brief: "The rows cannot be sorted this way.",
      way: "Sort by another column.",
    },
  },
  network_flow_invalid_limit: {
    words: {
      brief: "The number of rows per page is not valid.",
      way: reloadPage,
    },
  },
  network_flow_cursor_invalid: {
    words: {
      brief: "The list cannot continue from this page.",
      way: "Start it again from page one.",
    },
    reasons: {
      expired: {
        brief: "This page of the list has expired.",
        way: "Start it again from page one.",
      },
      scope_stale: {
        brief: "The tables behind this list changed.",
        way: refreshTables,
      },
      actor_mismatch: {
        brief: "This list belongs to another session.",
        way: "Sign in again if asked.",
      },
      authorization_lost: {
        brief: "Your access to this list has changed.",
      },
    },
  },
  network_flow_invalid_time_range: {
    words: { brief: "The time window is not valid.", way: correctQuery },
    reasons: {
      empty_range: {
        brief: "The time window is empty.",
        way: "Set its start before its end.",
      },
      both_bounds_null: {
        brief: "The time window has no start and no end.",
        way: "Set at least one, or remove the window.",
      },
      complete_range_required: {
        brief: "Time buckets need a time window with a start and an end.",
        way: "Set both.",
      },
    },
  },
  network_flow_invalid_graph_aggregation: {
    words: {
      brief: "The graph's time buckets are not valid.",
      way: "Choose a bucket width from the list.",
    },
  },
  network_flow_invalid_limit_override: {
    words: { brief: "The graph's limits are not valid.", way: reloadPage },
  },
  network_flow_graph_limit_exceeded: {
    words: { brief: "The graph is over one of its limits.", way: narrowGraph },
    reasons: {
      vertex_limit_exceeded: graphOver("vertex", "vertices"),
      edge_limit_exceeded: graphOver("edge", "edges"),
      contributing_row_limit_exceeded: graphOver("flow row", "flow rows"),
      time_bucket_limit_exceeded: graphOver(
        "time bucket",
        "time buckets",
        "Choose a shorter time window or a larger bucket width.",
      ),
    },
  },
  network_flow_counter_sum_limit_exceeded: {
    words: {
      brief: "An edge's total is larger than a graph can show.",
      way: narrowGraph,
    },
    reasons: {
      bytes_sum_digit_limit_exceeded: sumOver("byte"),
      packets_sum_digit_limit_exceeded: sumOver("packet"),
    },
  },
  network_flow_graph_projection_failed: {
    words: { brief: "The graph could not be built." },
    reasons: {
      projection_cancelled: { brief: "The graph's build was stopped." },
      projection_timeout: {
        brief: "The graph took too long to build.",
        way: narrowGraph,
      },
      projection_unavailable: { brief: "Graphs cannot be built right now." },
    },
  },
  network_flow_graph_query_stale: {
    words: {
      brief: "The graph changed after it was shown.",
      way: "Recompute it to continue.",
    },
    reasons: {
      vertex_not_found: {
        brief: "The selected vertex is no longer in the graph.",
        way: "Recompute the graph to continue.",
      },
      edge_not_found: {
        brief: "The selected edge is no longer in the graph.",
        way: "Recompute the graph to continue.",
      },
      scope_stale: {
        brief: "The tables behind the graph changed.",
        way: "Recompute the graph to continue.",
      },
    },
  },
  network_flow_graph_view_not_found: {
    words: {
      brief: "This saved graph is no longer available.",
      way: "Reload the saved graphs to see the current ones.",
    },
  },
  network_flow_graph_view_not_materialized: {
    words: { brief: "This saved graph has no result yet." },
    reasons: {
      initial_materialization_pending: {
        brief: "This saved graph is still being built.",
        way: "Its result appears when the build has finished.",
      },
      initial_materialization_failed: {
        brief: "This saved graph could not be built, so it has no result.",
      },
    },
  },
  network_flow_graph_view_version_conflict: {
    words: {
      brief: "This saved graph changed after you opened it.",
      way: "Review the current graph, then try again.",
    },
  },
  network_flow_graph_view_limit_exceeded: {
    words: incidentFull("saved graph", "saved graphs", ""),
    reasons: {
      active_graph_view_limit_exceeded: incidentFull(
        "saved graph",
        "saved graphs",
        "",
        "Retire one to make room.",
      ),
      retained_graph_view_limit_exceeded: incidentFull(
        "saved graph",
        "saved graphs",
        ", retired ones included",
      ),
    },
  },
  network_flow_graph_materialization_limit_exceeded: {
    words: {
      brief:
        "This incident is already building as many saved graphs as it can at once.",
      way: "Try again when a build has finished.",
    },
  },
  network_flow_graph_materialization_failed: {
    words: {
      brief: "The saved graph could not be built.",
      way: "Refresh it to try again.",
    },
    reasons: {
      source_invalid: {
        brief: "The saved graph can no longer be built from its tables.",
        way: "Save a new graph from a current query.",
      },
      projection_unavailable: {
        brief: "Graphs could not be built at that time.",
        way: "Refresh the saved graph to try again.",
      },
      projection_rejected: {
        brief: "The saved graph's rows could not be turned into a graph.",
      },
      publication_conflict: {
        brief: "The saved graph, or access to it, changed during the build.",
        way: "Refresh the saved graph to try again.",
      },
      cancelled: {
        brief: "The saved graph's build was canceled.",
        way: "Refresh the saved graph to try again.",
      },
      timeout: {
        brief: "The saved graph took too long to build.",
        way: "Refresh it to try again, or save a narrower graph.",
      },
      retry_exhausted: {
        brief: "The saved graph could not be built after several attempts.",
        way: "Refresh the saved graph to try again.",
      },
    },
  },
  network_flow_indicator_link_ambiguous: {
    words: {
      brief: "The selection does not name one address to link.",
      way: "Select one address.",
    },
  },
  network_flow_invalid_indicator_selector: {
    words: { brief: "This selection cannot be linked to an indicator." },
    reasons: {
      field_not_linkable: {
        brief: "This field cannot be linked to an indicator.",
        way: "Select an address.",
      },
      row_not_accepted: {
        brief: "A rejected row cannot be linked to an indicator.",
        way: "Select an accepted row.",
      },
      candidate_mismatch: {
        brief: "The selected address changed after you chose it.",
        way: "Select it again.",
      },
    },
  },
  network_flow_invalid_indicator_target: {
    words: {
      brief: "The chosen indicator does not fit this address.",
      way: "Choose another indicator.",
    },
    reasons: {
      target_not_visible: {
        brief: "The chosen indicator is not available to you.",
        way: "Choose another indicator.",
      },
      target_value_mismatch: {
        brief: "The chosen indicator has a different address.",
        way: "Choose another indicator.",
      },
      target_type_mismatch: {
        brief: "The chosen indicator is not an IP address.",
        way: "Choose another indicator.",
      },
      core_ip_indicator_type_unavailable: {
        brief: "This incident cannot hold IP address indicators.",
      },
    },
  },
  network_flow_indicator_link_forbidden: {
    words: { brief: "You do not have permission to make this link." },
  },
  network_flow_external_enrichment_forbidden: {
    words: {
      brief: "Network Flow does not look anything up outside Cartulary.",
    },
  },
  network_flow_id_generation_failed: {
    words: {
      brief: "The server could not create the new item. Nothing was saved.",
    },
  },
};

/** Codes of other owners that a Network Flow route also answers with. */
const sharedWords = {
  authorization_denied: {
    brief: "You do not have permission for this in this incident.",
  },
  client_txn_conflict: {
    brief: "This request conflicts with an earlier one.",
    way: "Review the current state, then start again.",
  },
  extension_profile_not_claimed: {
    brief: "Network Analysis is not available here.",
  },
  extension_workspace_unavailable: {
    brief: "Network Analysis is not available right now.",
  },
  incident_closed: {
    brief: "This incident is closed. Nothing in it can be changed.",
  },
  incident_not_found: { brief: "This incident is not available to you." },
  service_unavailable: { brief: temporaryUnavailabilityText() },
  session_required: { brief: "Your session has ended.", way: "Sign in again." },
  transaction_conflict: {
    brief: "Another change was being saved at the same time.",
    way: "Try again.",
  },
} as const satisfies Readonly<Record<string, NetworkFlowFailureWords>>;

/** Failures the browser finds itself, where no answer names a code. */
export type NetworkFlowClientCode =
  | "network_flow_observation_stopped"
  | "network_flow_response_invalid"
  | "network_flow_transport_failed";
const clientWords: Readonly<
  Record<NetworkFlowClientCode, NetworkFlowFailureWords>
> = {
  network_flow_observation_stopped: {
    brief: "The page stopped waiting for an answer.",
    way: "Try again.",
  },
  network_flow_response_invalid: {
    brief: "The server's answer could not be read, so nothing in it was used.",
  },
  network_flow_transport_failed: {
    brief: "No answer came back from the server.",
    way: "Try again.",
  },
};

/** An answer whose code this page has no words for. */
function statusWords(status: number): NetworkFlowFailureWords {
  if (status === 401) return sharedWords.session_required;
  if (status === 403) return sharedWords.authorization_denied;
  if (status === 404) return { brief: "This is no longer available." };
  if (status === 409)
    return {
      brief: "This changed after you opened it.",
      way: "Review the current state, then try again.",
    };
  if (status === 413) return { brief: "This request is too large." };
  return status >= 400 && status < 500
    ? { brief: "The server did not accept this request." }
    : { brief: "The server could not finish this request." };
}

function own<Value>(
  record: Readonly<Record<string, Value>>,
  key: string | null,
): Value | undefined {
  return key !== null && Object.hasOwn(record, key) ? record[key] : undefined;
}

export function networkFlowFailureWords(failure: {
  readonly code: string;
  readonly limit?: number | null | undefined;
  readonly reason?: string | null | undefined;
  readonly status: number;
}): NetworkFlowFailureWords {
  const route = own<CodeWords>(routeWords, failure.code);
  if (route === undefined)
    return (
      own<NetworkFlowFailureWords>(sharedWords, failure.code) ??
      own<NetworkFlowFailureWords>(clientWords, failure.code) ??
      statusWords(failure.status)
    );
  const words =
    own<Worded>(route.reasons ?? {}, failure.reason ?? null) ?? route.words;
  return typeof words === "function" ? words(failure.limit ?? null) : words;
}

const buildFailurePrefix = "network_flow_graph_materialization_";
/** A saved graph's last failed build, whose stored code carries its reason. */
export function networkFlowBuildFailureText(
  failureCode: string | null,
): string {
  return networkFlowFailureText(
    networkFlowFailureWords({
      code: "network_flow_graph_materialization_failed",
      reason: failureCode?.startsWith(buildFailurePrefix)
        ? failureCode.slice(buildFailurePrefix.length)
        : null,
      status: 0,
    }),
  );
}

/** The words in full: what happened, then what to do. */
export function networkFlowFailureText(words: NetworkFlowFailureWords): string {
  return words.way === undefined ? words.brief : `${words.brief} ${words.way}`;
}
