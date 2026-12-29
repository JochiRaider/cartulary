import type { TokenKind } from "@cartulary/slide-kit";

import {
  type DeckDocument,
  deckSchemaId,
  oneRowSlide,
  type TextNode,
  textBlock,
} from "./decks";

type CodeBlock = Extract<TextNode, { kind: "code" }>;

/** A code block as a deck stores it, and the tokens it is drawn with. */
export interface CodeSample {
  readonly label: string;
  readonly language: CodeBlock["language"];
  readonly text: string;
  /** Each token's kind and characters, in the order they are drawn. */
  readonly tokens: readonly (readonly [TokenKind, string])[];
}

const powershell: CodeSample = {
  label: "PowerShell",
  language: "powershell",
  text: [
    "# Encoded commands, last day",
    "$since = (Get-Date).AddDays(-1)",
    "Get-WinEvent -FilterHashtable @{ Id = 4688 } |",
    "  Where-Object { $_.Message -match '-enc\\s' }",
  ].join("\n"),
  tokens: [
    ["comment", "# Encoded commands, last day"],
    ["variable", "$since"],
    ["command", "Get-Date"],
    ["constant", "1"],
    ["command", "Get-WinEvent"],
    ["constant", "-FilterHashtable"],
    ["constant", "4688"],
    ["command", "Where-Object"],
    ["variable", "$_"],
    ["keyword", "-match"],
    ["string", "'-enc\\s'"],
  ],
};

const shell: CodeSample = {
  label: "Shell",
  language: "shell",
  text: [
    "# Failed logins per source",
    "for f in /var/log/auth.log*; do",
    '  zgrep -h "Failed for $1" "$f"',
    "done | sort | uniq -c",
  ].join("\n"),
  tokens: [
    ["comment", "# Failed logins per source"],
    ["keyword", "for"],
    ["keyword", "in"],
    ["keyword", "do"],
    ["command", "zgrep"],
    ["constant", "-h"],
    ["string", '"Failed for '],
    ["variable", "$1"],
    ["string", '"'],
    ["string", '"'],
    ["variable", "$f"],
    ["string", '"'],
    ["keyword", "done"],
    ["command", "sort"],
    ["command", "uniq"],
    ["constant", "-c"],
  ],
};

const kql: CodeSample = {
  label: "KQL",
  language: "kql",
  text: [
    "// Sign-ins from a new country",
    "SigninLogs",
    "| where TimeGenerated > ago(7d) and ResultType == 0",
    "| summarize Count = count() by User",
  ].join("\n"),
  tokens: [
    ["comment", "// Sign-ins from a new country"],
    ["keyword", "where"],
    ["command", "ago"],
    ["constant", "7d"],
    ["keyword", "and"],
    ["constant", "0"],
    ["keyword", "summarize"],
    ["command", "count"],
    ["keyword", "by"],
  ],
};

const spl: CodeSample = {
  label: "SPL",
  language: "spl",
  text: [
    'index=proxy sourcetype="squid:access" earliest=-24h',
    "| stats sum(mb) AS total_mb BY src_ip",
    "| where total_mb > 500",
  ].join("\n"),
  tokens: [
    ["variable", "index"],
    ["variable", "sourcetype"],
    ["string", '"squid:access"'],
    ["variable", "earliest"],
    ["constant", "24h"],
    ["command", "stats"],
    ["command", "sum"],
    ["keyword", "AS"],
    ["keyword", "BY"],
    ["command", "where"],
    ["constant", "500"],
  ],
};

const log: CodeSample = {
  label: "Log",
  language: "log",
  text: [
    "2026-12-14T09:31:07.412Z INFO  auth user=jdoe src=10.20.4.17:443 result=success",
    '2026-12-14 09:31:09,030 WARN auth "MFA skipped: legacy" from 203.0.113.0/24',
  ].join("\n"),
  tokens: [
    ["constant", "2026-12-14T09:31:07.412Z"],
    ["keyword", "INFO"],
    ["variable", "user"],
    ["variable", "src"],
    ["constant", "10.20.4.17:443"],
    ["variable", "result"],
    ["constant", "2026-12-14 09:31:09,030"],
    ["keyword", "WARN"],
    ["string", '"MFA skipped: legacy"'],
    ["constant", "203.0.113.0/24"],
  ],
};

const json: CodeSample = {
  label: "JSON",
  language: "json",
  text: [
    "{",
    '  "event": "process_create",',
    '  "pid": 4312,',
    '  "elevated": true,',
    '  "parent": null',
    "}",
  ].join("\n"),
  tokens: [
    ["variable", '"event"'],
    ["string", '"process_create"'],
    ["variable", '"pid"'],
    ["constant", "4312"],
    ["variable", '"elevated"'],
    ["constant", "true"],
    ["variable", '"parent"'],
    ["constant", "null"],
  ],
};

const sql: CodeSample = {
  label: "SQL",
  language: "sql",
  text: [
    "-- Accounts seen from many addresses",
    "SELECT account, COUNT(DISTINCT src_ip) AS addresses",
    "FROM logins",
    "WHERE at >= '2026-12-01' LIMIT 5;",
  ].join("\n"),
  tokens: [
    ["comment", "-- Accounts seen from many addresses"],
    ["keyword", "SELECT"],
    ["command", "COUNT"],
    ["keyword", "DISTINCT"],
    ["keyword", "AS"],
    ["keyword", "FROM"],
    ["keyword", "WHERE"],
    ["string", "'2026-12-01'"],
    ["keyword", "LIMIT"],
    ["constant", "5"],
  ],
};

// A block that names no language is drawn in one color, as every code block
// was before a block could name one.
const plain: CodeSample = {
  label: "No language",
  language: null,
  text: "rule beacon_60s:\n  same host, same domain, every 60 s",
  tokens: [],
};

/** The code blocks of the deck's two slides, in the order each draws them. */
export const codeSlides = [
  { slideId: "s_commands", samples: [powershell, shell, kql, spl] },
  { slideId: "s_records", samples: [log, json, sql, plain] },
] as const;

const block = (sample: CodeSample) =>
  textBlock(`b_${sample.language ?? "plain"}`, sample.label, {
    kind: "code",
    text: sample.text,
    language: sample.language,
  });

/**
 * A deck of two slides that hold a code block in each language a block may
 * name, and one that names none.
 */
export function codeDeck(): DeckDocument {
  return {
    schema_id: deckSchemaId,
    slides: [
      oneRowSlide("s_commands", "Commands and queries", [
        { width: 6, blocks: [block(powershell), block(shell)] },
        { width: 6, blocks: [block(kql), block(spl)] },
      ]),
      {
        slide_id: "s_records",
        title: "Records",
        notes: "",
        rows: [
          { height: null, columns: [{ width: 12, blocks: [block(log)] }] },
          {
            height: null,
            columns: [
              { width: 6, blocks: [block(json)] },
              { width: 6, blocks: [block(sql), block(plain)] },
            ],
          },
        ],
      },
    ],
  };
}
