import { act, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type { LectureSection } from "@/src/shared/api/punisher";
import { setUiPrefs } from "@/src/shared/lib/ui-prefs";
import { LectureBody } from "../ui/LectureBody";

// 강의 본문 = 키트 Prose(ui beta.58): 글자 배율은 설정 > 읽기 글자 크기, 폭은 부모 열의 --reading-measure, 섹션 간격은 앱(flow 끔).
describe("LectureBody", () => {
  afterEach(() => { act(() => { setUiPrefs({ fontSize: "md" }); }); });

  const section: LectureSection = { anchor: "s1", kind: "principles", title: "원리", minutes: 0, blocks: [] };

  function prose() {
    return screen.getByRole("heading", { name: "원리" }).closest(".fg-prose") as HTMLElement;
  }

  it("wraps the sections in Prose without its own measure or flow", () => {
    render(<LectureBody content={{ sections: [section] }} />);
    expect(prose().tagName).toBe("DIV");
    expect(prose()).toHaveClass("fg-prose--noflow");
    expect(prose().style.getPropertyValue("--fg-prose-measure")).toBe("");
    expect(prose().querySelector("section[data-lecture-anchor='s1']")).not.toBeNull();
  });

  it("follows the reading font size setting", () => {
    render(<LectureBody content={{ sections: [section] }} />);
    expect(prose().style.getPropertyValue("--fg-prose-scale")).toBe("1");
    act(() => { setUiPrefs({ fontSize: "lg" }); });
    expect(prose().style.getPropertyValue("--fg-prose-scale")).toBe("1.125");
    act(() => { setUiPrefs({ fontSize: "sm" }); });
    expect(prose().style.getPropertyValue("--fg-prose-scale")).toBe("0.9375");
  });
});
