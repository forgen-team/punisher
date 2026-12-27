import { useSyncExternalStore } from "react";

/**
 * 이 기기의 화면 선호 — 복습 단축키, 강의 글자 크기·줄 폭(localStorage). 서버 설정이 아니라 기기마다 다르게 둘 수 있다
 * (폰은 크게, 넓은 화면은 좁은 줄 등).
 */
export type FontSize = "sm" | "md" | "lg";
export type LineWidth = "narrow" | "normal" | "wide";

export interface UiPrefs {
  shortcuts: boolean;
  fontSize: FontSize;
  lineWidth: LineWidth;
}

export const DEFAULT_UI_PREFS: UiPrefs = { shortcuts: true, fontSize: "md", lineWidth: "normal" };

const KEY = "punisher.uiPrefs";
const listeners = new Set<() => void>();
let cached: UiPrefs | null = null;

function read(): UiPrefs {
  if (cached) { return cached; }
  let next = DEFAULT_UI_PREFS;
  try {
    const raw = window.localStorage.getItem(KEY);
    if (raw) { next = sanitize(JSON.parse(raw) as Partial<UiPrefs>); }
  } catch {
    // 저장소를 못 쓰거나 값이 깨졌으면 기본값
  }
  cached = next;
  return next;
}

export function sanitize(v: Partial<UiPrefs>): UiPrefs {
  return {
    shortcuts: typeof v.shortcuts === "boolean" ? v.shortcuts : DEFAULT_UI_PREFS.shortcuts,
    fontSize: v.fontSize === "sm" || v.fontSize === "lg" || v.fontSize === "md" ? v.fontSize : DEFAULT_UI_PREFS.fontSize,
    lineWidth: v.lineWidth === "narrow" || v.lineWidth === "wide" || v.lineWidth === "normal" ? v.lineWidth : DEFAULT_UI_PREFS.lineWidth,
  };
}

export function setUiPrefs(patch: Partial<UiPrefs>): void {
  cached = sanitize({ ...read(), ...patch });
  try {
    window.localStorage.setItem(KEY, JSON.stringify(cached));
  } catch (err) {
    console.warn("punisher: ui prefs not saved", err);
  }
  for (const l of listeners) { l(); }
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => { listeners.delete(listener); };
}

export function useUiPrefs(): UiPrefs {
  return useSyncExternalStore(subscribe, read, () => DEFAULT_UI_PREFS);
}

/** 강의 본문 글자 배율 — 키트 Prose 의 scale(LectureBody, 행간도 같이 커진다). */
export const READING_SCALE: Record<FontSize, number> = { sm: 0.9375, md: 1, lg: 1.125 };

/** 강의 본문 최대 폭 — 본문 열(LectureLayout)에 거는 CSS 변수. Prose 는 measure 없이 이 값을 따른다. */
export const READING_VARS: Record<LineWidth, Record<string, string>> = {
  narrow: { "--reading-measure": "34rem" },
  normal: { "--reading-measure": "42rem" },
  wide: { "--reading-measure": "52rem" },
};
