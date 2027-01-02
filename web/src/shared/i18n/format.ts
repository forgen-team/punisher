import { formatNumber as kitNumber, formatUnit } from "@forgen-team/content";
import type { Locale } from "./locale";

const TAG: Record<Locale, string> = { ko: "ko-KR", en: "en-US" };

export function formatDate(date: Date, locale: Locale, options: Intl.DateTimeFormatOptions): string {
  return new Intl.DateTimeFormat(TAG[locale], options).format(date);
}

export function formatNumber(value: number, locale: Locale): string {
  return kitNumber(value, { locale });
}

type KitUnit = "item" | "minute" | "hour" | "day" | "times";
/** 키트 포맷터에 아직 없는 단위 */
const EXTRA_UNITS = { second: "초", week: "주" } as const;

/** 한국어 문구의 수 + 단위("3개"·"12분"). 문구 파일은 단위를 손으로 붙이지 않는다(no-hand-format). */
export function unit(value: number, name: KitUnit | keyof typeof EXTRA_UNITS): string {
  return name === "second" || name === "week" ? `${kitNumber(value)}${EXTRA_UNITS[name]}` : formatUnit(value, name);
}
