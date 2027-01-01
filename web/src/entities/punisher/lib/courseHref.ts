import type { CourseLecture } from "@/src/shared/api/punisher";
import { lectureAnchorHref, startLectureHref } from "./lectureHref";

export const COURSES_PATH = "/courses";

export function courseHref(id: string): string {
  return `${COURSES_PATH}/${encodeURIComponent(id)}`;
}

/** 내가 만든 묶음(챕터)의 코스 주소. */
export function chapterCourseHref(chapterId: string): string {
  return courseHref(`chapter-${chapterId}`);
}

/**
 * 강의 줄이 여는 곳 — 읽던 자리 → 들은 강의 → 처음이면 /start(열거나 만든다).
 * 강의 없이 '이미 앎'으로 끝낸 개념은 만들 강의가 없으니 지도에서 그 개념을 연다.
 */
export function courseLectureHref(lecture: CourseLecture): string {
  if (lecture.lectureId) { return lectureAnchorHref(lecture.lectureId, lecture.anchor); }
  if (lecture.state === "done") { return `/map?node=${encodeURIComponent(lecture.conceptId)}`; }
  return startLectureHref(lecture.conceptId);
}
