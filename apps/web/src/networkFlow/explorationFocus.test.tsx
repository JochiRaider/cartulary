import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { useState } from "react";
import { afterEach, expect, it } from "vitest";
import { WorkbookRecoveryFixture } from "../testing/WorkbookRecoveryFixture";
import { explorationFixture } from "./explorationTestSupport";
import { useGraphDrawingSession } from "./graphDrawing/graphDrawingSession";
import {
  type ExplorationContributorPage,
  NetworkFlowExplorationPanel,
} from "./NetworkFlowExplorationPanel";
import {
  type ExplorationAction,
  emptyExploration,
  explorationFocusCurrent,
  transitionExploration,
} from "./networkFlowExplorationNavigation";

const page: ExplorationContributorPage = {
  items: [],
  loadState: "ready",
  loadGenerationKey: 0,
  error: null,
  pageNumber: 1,
  paged: false,
  canNext: false,
  canPrevious: false,
  pending: null,
  failed: null,
  notice: null,
  recovery: "none",
  nextPage: () => {},
  canRefresh: false,
  canRestart: false,
  refresh: () => {},
  previousPage: () => {},
  retry: () => {},
  restart: () => {},
};
afterEach(cleanup);
it("withdraws removed graph focus safely and cancels an older semantic focus intent", () => {
  const graph = explorationFixture(2, 1, true);
  let navigate: (action: ExplorationAction) => void = () => {};
  function Subject() {
    const [navigation, setNavigation] = useState(() =>
      transitionExploration(emptyExploration("reader"), {
        type: "accept",
        result: graph,
      }),
    );
    navigate = (action) =>
      setNavigation((current) => transitionExploration(current, action));
    const drawing = useGraphDrawingSession(navigation.identity);
    return (
      <>
        <button type="button">Newer interaction</button>
        <NetworkFlowExplorationPanel
          navigation={navigation}
          contributorPage={page}
          status={{
            loadState: "ready",
            stale: false,
            failure: null,
            validationMessage: null,
          }}
          tables={[]}
          canLink
          drawing={drawing}
          onNavigate={navigate}
          onRefreshGraph={() => {}}
          onLinkEdge={() => {}}
          onLinkVertex={() => {}}
          isFocusCurrent={(intent) =>
            explorationFocusCurrent(navigation, intent)
          }
        />
      </>
    );
  }
  render(
    <WorkbookRecoveryFixture>
      <Subject />
    </WorkbookRecoveryFixture>,
  );
  const selected = screen.getAllByRole("button", { name: /^Select edge/u })[0];
  if (!selected) throw new Error("Missing edge control");
  selected.focus();
  fireEvent.click(selected);
  expect(screen.queryByText("Unavailable endpoint")).toBeNull();
  const recovery = screen.getByRole("button", { name: "Recovery (0)" });
  fireEvent.click(recovery);
  expect(
    screen.queryByRole("complementary", { name: "Graph contributors" }),
  ).toBeNull();
  expect(selected.getAttribute("aria-pressed")).toBe("true");
  fireEvent.click(selected);
  expect(
    screen.queryByRole("region", { name: "Recovery navigation" }),
  ).toBeNull();
  expect(
    screen.getByRole("complementary", { name: "Graph contributors" }),
  ).toBeTruthy();

  const close = screen.getByRole("button", {
    name: "Close graph contributors",
  });
  close.focus();
  act(() => navigate({ type: "clear" }));
  expect(document.activeElement).toBe(
    screen.getByRole("region", { name: "Network Flow graph" }),
  );
  act(() => navigate({ type: "accept", result: graph }));
  const current = screen.getAllByRole("button", { name: /^Select edge/u })[0];
  if (!current) throw new Error("Missing current edge");
  fireEvent.click(current);
  const newer = screen.getByRole("button", { name: "Newer interaction" });
  act(() => {
    navigate({ type: "close" });
    navigate({ type: "bucket", index: 2 });
    newer.focus();
  });
  expect(document.activeElement).toBe(newer);
  expect(
    screen.queryByRole("complementary", { name: "Graph contributors" }),
  ).toBeNull();
});
