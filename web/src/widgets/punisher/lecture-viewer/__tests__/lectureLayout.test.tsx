import { act, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { setUiPrefs } from "@/src/shared/lib/ui-prefs";
import { LectureLayout } from "../ui/LectureLayout";

// 강의·해설(T-reading) 배치: 본문 열만 독서 폭(설정 > 읽기 폭)이고, 세 열은 시작선(왼쪽)에 붙는다(policy/20 §7 개정 4).
describe("LectureLayout", () => {
  afterEach(() => { act(() => { setUiPrefs({ lineWidth: "normal" }); }); });

  function article() {
    return screen.getByText("본문").closest("article") as HTMLElement;
  }

  it("caps only the body column at the reading measure and does not centre it", () => {
    render(<LectureLayout sections={[]} totalMinutes={0} activeAnchor="" assist={<p>보조</p>}><p>본문</p></LectureLayout>);
    expect(article()).toHaveClass("max-w-[var(--reading-measure,42rem)]");
    expect(article()).not.toHaveClass("mx-auto");
  });

  it("follows the reader's line-width setting (34 · 42 · 52rem)", () => {
    render(<LectureLayout sections={[]} totalMinutes={0} activeAnchor=""><p>본문</p></LectureLayout>);
    expect(article().style.getPropertyValue("--reading-measure")).toBe("42rem");
    act(() => { setUiPrefs({ lineWidth: "wide" }); });
    expect(article().style.getPropertyValue("--reading-measure")).toBe("52rem");
    act(() => { setUiPrefs({ lineWidth: "narrow" }); });
    expect(article().style.getPropertyValue("--reading-measure")).toBe("34rem");
  });
});
