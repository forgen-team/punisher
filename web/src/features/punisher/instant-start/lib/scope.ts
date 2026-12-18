import type { Resolution, StudyScope } from "@/src/shared/api/punisher";

/** 새 챕터 화면이 입력한 글을 받는 쿼리 이름(/chapters/new?topic=). */
export const CHAPTER_TOPIC_PARAM = "topic";

export function newChapterHref(text: string): string {
  return `/chapters/new?${CHAPTER_TOPIC_PARAM}=${encodeURIComponent(text)}`;
}

/** 서버가 정한 범위(강의 한 편 / 새 챕터). 옛 서버라 없으면 찾은 개념이 있을 때만 강의. */
export function suggestedScope(res: Resolution): StudyScope {
  if (res.scope) { return res.scope; }
  return (res.conceptIds?.length ?? 0) > 0 ? "lecture" : "chapter";
}

/** 강의 한 편으로 바꿀 수 있나 — 지도에서 찾은 개념이 있어야 한다. */
export function canStudyAsLecture(res: Resolution): boolean {
  return (res.conceptIds?.length ?? 0) > 0;
}

/** 미리보기에 이름을 보일 강의 개념 — 오늘의 출발점, 경로를 다 배웠으면 찾은 개념. */
export function lectureConceptId(res: Resolution): string {
  return res.startingConceptId || res.conceptIds?.[0] || "";
}

/** 고르기 없이 바로 시작할 개념 — 딱 맞는 개념이 하나이고 출발점이 있을 때만. */
export function directLectureConcept(res: Resolution): string {
  return res.conceptIds?.length === 1 ? res.startingConceptId : "";
}
