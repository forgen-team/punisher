/** 파고든 길과 코스별 기록(서버 internal/services/trail.go · study_history.go · course_tasks.go). */

export interface TrailStep {
  lectureId: string;
  conceptId: string;
  name: string;
  /** 이 강의에서 파고든 자리 */
  anchor?: string;
  course?: string;
  number?: number;
  completed: boolean;
}

/** 처음 강의부터 지금 강의까지 — 몇 단계든 */
export interface Trail {
  steps: TrailStep[];
  here: TrailStep;
}

export interface TrailReturn {
  lectureId: string;
  anchor: string;
  /** 듣고 온 강의 이름(연 순서) */
  visited: string[];
}

export interface HistoryNode {
  conceptId: string;
  name: string;
  lectureId: string;
  course?: string;
  number?: number;
  percent: number;
  lastAt?: string;
  completedAt?: string;
  questions: number;
  notes: number;
  /** 확인 문제에서 혼자 맞히지 못한 수 */
  missed: number;
  children: HistoryNode[];
}

export interface CourseHistory {
  /** 어느 코스에도 없는 강의 묶음이면 "" */
  id: string;
  title: string;
  current: boolean;
  done: number;
  total: number;
  startedAt?: string;
  lastAt?: string;
  dug: number;
  questions: number;
  /** 모두 다른 강의에서 파고들다가 들은 코스 */
  onlyDug: boolean;
  lectures: HistoryNode[];
}

export type RecordEventKind = "started" | "dug" | "returned" | "question" | "note" | "check" | "completed";

export interface RecordEvent {
  kind: RecordEventKind;
  at: string;
  lectureId?: string;
  anchor?: string;
  text?: string;
  level?: number;
  correct?: number;
  total?: number;
}

export interface ConceptRecord extends HistoryNode {
  courseId?: string;
  events: RecordEvent[];
}

/** 단계(또는 코스)를 마무리하는 실무 과제 */
export interface CourseTask {
  key: string;
  depth: number;
  title: string;
  situation: string;
  steps: string[];
  done: string[];
  note: string;
  doneAt?: string;
}
