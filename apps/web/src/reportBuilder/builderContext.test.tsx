import { render, renderHook } from "@testing-library/react";
import { useLayoutEffect } from "react";
import { describe, expect, it, vi } from "vitest";

import { useLatestDenialReport, usePreviewAuthority } from "./builderContext";

describe("Report builder services", () => {
  it("keep one denial report across shell renders that hand a new one, and reach the shell's latest", () => {
    const first = vi.fn();
    const second = vi.fn();
    const { result, rerender } = renderHook(
      ({ report }) => useLatestDenialReport(report),
      { initialProps: { report: first } },
    );
    const kept = result.current;

    rerender({ report: second });
    expect(result.current).toBe(kept);

    result.current();
    expect(second).toHaveBeenCalledTimes(1);
    expect(first).not.toHaveBeenCalled();

    const images = { forget: vi.fn() };
    const preview = renderHook(
      ({ report, suspended }) => usePreviewAuthority(report, suspended, images),
      {
        initialProps: { report: first, suspended: false },
      },
    );
    const begin = preview.result.current;
    const original = begin();
    images.forget.mockClear();
    preview.rerender({ report: second, suspended: false });
    expect(original).toBe(first);
    expect(begin()).toBe(second);
    expect(images.forget).not.toHaveBeenCalled();
    preview.rerender({ report: second, suspended: true });
    expect(begin()).toBeNull();
    expect(images.forget).toHaveBeenCalledWith("every");
    preview.rerender({ report: second, suspended: false });
    expect(begin()).toBe(second);
    expect(images.forget).toHaveBeenCalledTimes(2);
    preview.unmount();
    expect(begin()).toBeNull();

    // A slide's layout effect runs before its workspace's layout effects.
    const dispatch = vi.fn();
    function Slide({
      start,
      image,
    }: {
      start: () => (() => void) | null;
      image: string;
    }) {
      useLayoutEffect(() => {
        dispatch(image, start());
      }, [start, image]);
      return null;
    }
    function Workspace({
      report,
      image,
      suspended = false,
    }: {
      report: () => void;
      image: string;
      suspended?: boolean;
    }) {
      const start = usePreviewAuthority(report, suspended, images);
      return <Slide start={start} image={image} />;
    }
    const workspace = render(<Workspace report={first} image="one" />);
    expect(dispatch).toHaveBeenLastCalledWith("one", first);
    workspace.rerender(<Workspace report={second} image="two" />);
    expect(dispatch).toHaveBeenLastCalledWith("two", second);
    workspace.rerender(<Workspace report={second} image="three" suspended />);
    expect(dispatch).toHaveBeenLastCalledWith("three", null);
    workspace.rerender(<Workspace report={first} image="four" />);
    expect(dispatch).toHaveBeenLastCalledWith("four", first);
    workspace.unmount();
  });
});
