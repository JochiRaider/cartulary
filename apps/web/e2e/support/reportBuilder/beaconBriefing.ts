import assert from "node:assert/strict";
import { paletteClassDef } from "@cartulary/slide-kit";
import type { Page } from "@playwright/test";
import type { BuilderCorpus } from "./corpus";
import { digest } from "./deckBinding";
import {
  bold,
  deckSchemaId,
  diagramBlock,
  paragraph,
  seedDeck,
  strip,
  textBlock,
} from "./decks";
import { seedIncident } from "./incidentSeed";

// One briefing slide from the same incident as the four-step investigation
// map. Keep the two routes separate and the chronology outside the drawing.
export async function seedBeaconBriefing(page: Page, corpus: BuilderCorpus) {
  const seed = await seedIncident(page, corpus, "story", {
    events: ["1", "2", "3", "4", "A", "8"],
  });
  const map = diagramBlock(
    "b_map",
    `flowchart LR
  ATT([Attacker]):::peer
  VPN[VPN gateway<br>Access revoked]:::closed
  FS[File server]:::peer
  WS114[WS-114<br>Beacon active]:::focus
  C2[Command server]:::peer
  ATT revoked@-.-x VPN
  VPN --> FS
  ATT entry@==> WS114
  WS114 beacon@<==> C2
  class revoked cut
  linkStyle 0 stroke-width:3px
  class entry,beacon active
  ${paletteClassDef("focus", { kind: "box", color: "navy" })}
  ${paletteClassDef("closed", { kind: "box", color: "red" })}
  ${paletteClassDef("cut", { kind: "arrow", color: "red" })}
  ${paletteClassDef("active", { kind: "arrow", color: "navy" })}
  ${paletteClassDef("peer", { kind: "box", color: "grey" })}
`,
  );
  assert(map.diagram);
  map.height = 1;
  map.diagram.positions = [
    { box: "ATT", x: 100, y: 180 },
    { box: "C2", x: 775, y: 265 },
    { box: "FS", x: 775, y: 95 },
    { box: "VPN", x: 440, y: 95 },
    { box: "WS114", x: 440, y: 265 },
  ];

  function milestone(
    event: string,
    heading: string,
    color: "grey" | "red" | "navy",
  ) {
    const synopsis =
      seed.rows.get(event)?.cells["timeline.activity_synopsis_text"]?.value;
    assert(typeof synopsis === "string");
    const block = textBlock(
      "event_" + event,
      strip(heading, color),
      paragraph([bold(synopsis)]),
    );
    block.sources = [
      {
        record_id: seed.record(event),
        field: "timeline.activity_synopsis_text",
        text_sha256: digest(synopsis),
        target: null,
      },
    ];
    return { width: 4, blocks: [block] };
  }
  const id = await seedDeck(page, seed.incidentId, {
    title: "Incident review",
    document: {
      schema_id: deckSchemaId,
      slides: [
        {
          slide_id: "access_paths",
          title: "The attacker returned three days after losing VPN access",
          notes:
            "The stolen session opened a path to the file server. The team revoked VPN access on 4 November, but missed the beacon on WS-114.",
          rows: [
            { height: 1, columns: [{ width: 12, blocks: [map] }] },
            {
              height: null,
              columns: [
                milestone("3", "02 NOV   /   INITIAL ACCESS", "grey"),
                milestone("A", "04 NOV   /   RESPONSE", "red"),
                milestone("8", "07 NOV   /   RETURN", "navy"),
              ],
            },
          ],
        },
      ],
    },
  });
  return { incidentId: seed.incidentId, id };
}
