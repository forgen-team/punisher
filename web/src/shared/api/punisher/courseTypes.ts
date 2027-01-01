import type { CourseTask } from "./trailTypes";

/** 코스 — 영역 하나 또는 내가 만든 묶음을 1강부터 차례로 듣는다. 지금 듣는 코스는 하나(서버 internal/services/courses.go). */

export type CourseLectureState = "done" | "now" | "todo";

/** 다른 코스에서 배우는, 아직 안 들은 선행 개념("먼저 보면 좋아요") */
export interface CourseBefore {
  conceptId: string;
  name: string;
  course: string;
}

export interface CourseLecture {
  number: number;
  conceptId: string;
  name: string;
  depth: number;
  state: CourseLectureState;
  /** 열 강의 — 없으면 아직 연 적이 없다(/start 가 열거나 만든다) */
  lectureId?: string;
  anchor?: string;
  percent?: number;
  minutesLeft: number;
  before: CourseBefore[];
}

export interface CourseSummary {
  id: string;
  kind: "area" | "chapter";
  title: string;
  /** 마치면 할 수 있는 일 한 문장 */
  outcome: string;
  total: number;
  done: number;
  remainingMinutes: number;
  current: boolean;
  /** 이어서 들을 강의 — 다 들었으면 null */
  next: CourseLecture | null;
  /** 먼저 들으면 좋은, 아직 안 끝낸 코스 이름 */
  after?: string;
}

export interface CourseDetail extends CourseSummary {
  lectures: CourseLecture[];
  /** 단계마다 하나(내가 만든 코스는 끝에 하나) */
  tasks: CourseTask[];
}
