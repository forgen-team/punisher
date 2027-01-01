import { lectureHref, startLectureHref } from "@/src/entities/punisher";
import type { Recommendation } from "@/src/shared/api/punisher";

/** 추천 행 = 강의 열기(D13): 강의가 있으면 그 강의, 없으면 /start 로 만들기까지(진짜 링크). */
export function recommendationHref(item: Pick<Recommendation, "conceptId" | "lectureId">): string {
  return item.lectureId ? lectureHref(item.lectureId) : startLectureHref(item.conceptId);
}

/** 나중에 볼 주제에서 먼저 보이는 행 수 — 넘으면 "n개 더". */
export const BUNDLE_LIMIT = 3;
