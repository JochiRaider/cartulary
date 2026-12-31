import type { CreateViewRowRequest } from "@cartulary/protocol-ts/http";
import {
  gridShellTestId,
  timelineMutationSubstrateReadyTestId,
} from "@cartulary/ui-contracts";
import {
  assessmentsViewSchemaId,
  handoffViewSchemaId,
  hostsViewSchemaId,
  identitiesViewSchemaId,
  indicatorsViewSchemaId,
  listViewContracts,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { expect, test } from "./fixtures";
import { openNetworkFlowIncident } from "./support/extensions/network_flow_activity/workspace";
import { apiBase, webBase } from "./support/runtime/configuration";
import { uniqueTxn } from "./support/runtime/fixtureIdentity";
import { viewportSettlesAt } from "./support/runtime/viewportLayout";
import { createViewRow } from "./support/workbook/query";
import { fixtureFields } from "./support/workbook/queryBrowsing";
import {
  openGenericInspectorForRecord,
  openTimelineInspector,
} from "./support/workbook/rowMutations";

// Core 04 REQ-04-173, verified by AC-648: Record and Commands send no
// incident-derived value to a third party, and render no anchor, form,
// image, frame or other URL-bearing element that would.
const applicationOrigins = new Set(
  [webBase, apiBase].map((origin) => new URL(origin).origin),
);
const indicatorValue = "198.51.100.77";
const hostname = "egress-probe.example.test";

/** Third-party URLs in the page that carry one of the values. */
async function thirdPartyUrlsCarrying(
  page: Page,
  values: readonly string[],
): Promise<string[]> {
  return page.evaluate(
    ({ values, origins }) => {
      const bearing: ReadonlyArray<readonly [string, string]> = [
        ["a", "href"],
        ["area", "href"],
        ["form", "action"],
        ["button", "formaction"],
        ["input", "formaction"],
        ["img", "src"],
        ["img", "srcset"],
        ["source", "src"],
        ["source", "srcset"],
        ["iframe", "src"],
        ["frame", "src"],
        ["embed", "src"],
        ["object", "data"],
        ["video", "src"],
        ["video", "poster"],
        ["audio", "src"],
        ["link", "href"],
        ["script", "src"],
      ];
      const found: string[] = [];
      for (const [tag, attribute] of bearing)
        for (const element of document.querySelectorAll(
          `${tag}[${attribute}]`,
        )) {
          const raw = element.getAttribute(attribute) ?? "";
          const candidates = attribute.endsWith("srcset")
            ? raw.split(",").map((entry) => entry.trim().split(/\s+/u)[0] ?? "")
            : [raw];
          for (const candidate of candidates) {
            let url: URL;
            try {
              url = new URL(candidate, window.location.href);
            } catch {
              continue;
            }
            if (
              !/^(https?|wss?|ftp):$/u.test(url.protocol) ||
              origins.includes(url.origin)
            )
              continue;
            let decoded = url.href;
            try {
              decoded = decodeURIComponent(url.href);
            } catch {
              // Keep the encoded form; the raw comparison below still runs.
            }
            if (
              values.some(
                (value) => url.href.includes(value) || decoded.includes(value),
              )
            )
              found.push(`${tag}[${attribute}] ${url.href}`);
          }
        }
      return found;
    },
    { values: [...values], origins: [...applicationOrigins] },
  );
}

function outsideApplication(url: string) {
  const parsed = new URL(url);
  if (!/^(https?|wss?):$/u.test(parsed.protocol)) return false;
  const origin = parsed.origin.replace(/^ws/u, "http");
  return !applicationOrigins.has(origin);
}

test("Record and Commands send no request outside the application and render no third-party URL carrying a fixture value on any of the seventeen surfaces.", async ({
  page,
  testActor,
}) => {
  test.setTimeout(300_000);
  await viewportSettlesAt(page, { width: 1440, height: 900 });
  const outbound: string[] = [];
  page.on("request", (request) => {
    if (outsideApplication(request.url())) outbound.push(request.url());
  });
  page.on("websocket", (socket) => {
    if (outsideApplication(socket.url())) outbound.push(socket.url());
  });

  // Claimed profiles put their record-context entries in Record and
  // Commands too: the Network Analysis entry on the IPv4 Indicator.
  const incidentId = await openNetworkFlowIncident(page, "EGRESS");
  const surfaces = listViewContracts().map((contract) => contract.viewSchemaId);
  expect(surfaces).toHaveLength(17);
  const subject = await createViewRow(page, incidentId, hostsViewSchemaId, {
    client_txn_id: uniqueTxn("egress-subject"),
    "host.display_name": "Egress subject host",
    "host.hostname": hostname,
  });
  const values = [incidentId, indicatorValue, hostname, subject.record_id];
  const records: Array<{ view: string; recordId: string }> = [];
  for (const [index, view] of surfaces.entries()) {
    const fixture = fixtureFields[view];
    if (!fixture) throw new Error(`No egress fixture for ${view}`);
    const probe = `egress-probe-${index}-${view.split(".")[2] ?? "surface"}`;
    const payload = {
      client_txn_id: uniqueTxn(`egress-${index}`),
      ...fixture.minimum,
      [fixture.field]: probe,
      ...(view === indicatorsViewSchemaId
        ? {
            "indicator.indicator_type": "ipv4_addr",
            "indicator.display_value": indicatorValue,
          }
        : {}),
      ...(view === assessmentsViewSchemaId
        ? { "assessment.subject_ref": subject.record_id }
        : {}),
      // Entities need an identifier and a handoff its incoming owner.
      ...(view === hostsViewSchemaId
        ? { "host.hostname": `egress-${index}.example.test` }
        : {}),
      ...(view === identitiesViewSchemaId
        ? {
            "identity.sid": `S-1-5-21-123456789-123456789-123456789-${2000 + index}`,
          }
        : {}),
      ...(view === handoffViewSchemaId
        ? { "handoff.incoming_owner_user_id": testActor.user_id }
        : {}),
    } as CreateViewRowRequest;
    const row = await createViewRow(page, incidentId, view, payload).catch(
      (error: unknown) => {
        throw new Error(`Egress fixture for ${view}: ${String(error)}`);
      },
    );
    records.push({ view, recordId: row.record_id });
    values.push(probe, row.record_id);
  }

  for (const { view, recordId } of records) {
    await page.goto(
      `/?incident_id=${incidentId}&view_schema_id=${encodeURIComponent(view)}`,
    );
    await expect(page.getByTestId(gridShellTestId(view))).toBeVisible();
    if (view === timelineViewSchemaId) {
      await expect(
        page.getByTestId(timelineMutationSubstrateReadyTestId()),
      ).toBeVisible();
      await openTimelineInspector(page, recordId);
    } else await openGenericInspectorForRecord(page, view, recordId);
    const record = page.locator(
      `aside[data-inspector-state="ready"][data-record-id="${recordId}"]`,
    );
    await expect(
      record.locator("[data-inspector-workflow-group]").first(),
    ).toBeVisible();
    if (view === indicatorsViewSchemaId)
      await expect(
        record.locator(
          '[data-record-context-entry="network_flow_activity.flows_for_ip_indicator"]',
        ),
      ).toBeVisible();
    expect(
      await thirdPartyUrlsCarrying(page, values),
      `Record ${view}`,
    ).toEqual([]);

    await page.getByRole("button", { name: "Commands", exact: true }).click();
    const commands = page.getByRole("region", {
      name: "Commands",
      exact: true,
    });
    await expect(
      commands.getByRole("textbox", { name: "Search commands", exact: true }),
    ).toBeFocused();
    expect(
      await thirdPartyUrlsCarrying(page, values),
      `Commands ${view}`,
    ).toEqual([]);
    expect(outbound, view).toEqual([]);
  }
  expect(outbound).toEqual([]);
});
