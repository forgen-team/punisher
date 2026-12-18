import { describe, expect, it } from "vitest";
import { messages } from "../i18n";
import { mapDisplayState, stateLabel, withStage } from "../lib/displayState";

const base = { state: "not_started", locked: false, frontier: false } as const;

describe("지도 표시 상태 — 필요 없음", () => {
  it("추천에서 뺀 개념은 필요 없음(요청·추천·잠김보다 앞)", () => {
    expect(mapDisplayState({ ...base, dismissed: true })).toBe("dismissed");
    expect(mapDisplayState({ ...base, locked: true, dismissed: true })).toBe("dismissed");
    expect(mapDisplayState({ ...base, frontier: true, dismissed: true })).toBe("dismissed");
    expect(mapDisplayState({ ...base, dismissed: true, requests: [{ id: "r", query: "q", source: "manual", status: "unresolved" }] })).toBe("dismissed");
  });

  it("배움·읽는 중·이미 앎은 뺀 적이 있어도 그대로", () => {
    expect(mapDisplayState({ ...base, state: "completed", dismissed: true })).toBe("completed");
    expect(mapDisplayState({ ...base, state: "known", dismissed: true })).toBe("known");
    expect(mapDisplayState({ ...base, state: "in_progress", dismissed: true })).toBe("in_progress");
  });

  it("빼지 않았으면 예전과 같다", () => {
    expect(mapDisplayState(base)).toBe("not_started");
    expect(mapDisplayState({ ...base, dismissed: false, locked: true })).toBe("locked");
  });

  it("상태 이름은 ko 필요 없음 · en Not needed", () => {
    expect(stateLabel(messages.ko, "dismissed")).toBe("필요 없음");
    expect(stateLabel(messages.en, "dismissed")).toBe("Not needed");
  });
});

describe("지도 숙달 단계", () => {
  it("익숙·숙달은 상태 이름 뒤에 붙인다", () => {
    expect(withStage(messages.ko, "배움", "completed", "familiar")).toBe("배움 · 익숙");
    expect(withStage(messages.ko, "배움", "completed", "mastered")).toBe("배움 · 숙달");
  });

  it("본 적 있음은 읽은 상태(읽는 중·배움·이미 앎)와 겹치면 붙이지 않는다", () => {
    expect(withStage(messages.ko, "읽는 중", "in_progress", "seen")).toBe("읽는 중");
    expect(withStage(messages.ko, "추천", "recommended", "seen")).toBe("추천 · 본 적 있음");
    expect(withStage(messages.ko, "미학습", "not_started", "")).toBe("미학습");
    expect(withStage(messages.ko, "미학습", "not_started", undefined)).toBe("미학습");
  });
});
