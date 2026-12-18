/** 다음 챕터 — 지도를 다 채운 뒤 고르거나 입력한 주제로 개념 묶음을 연다(punisher-server chapters). */

export type ChapterSuggestionKind = "proposed" | "deepen" | "trend" | "interest" | "new_area";

export interface ChapterSuggestion {
  id: string;
  kind: ChapterSuggestionKind;
  title: string;
  /** 왜 추천하는지 한 줄 */
  reason: string;
  score: number;
  conceptIds?: string[];
}

export interface ChapterSuggestionsResponse {
  question: string;
  suggestions: ChapterSuggestion[];
}

export type ChapterConceptAction = "create" | "reuse" | "promote";

export interface ChapterDraftConcept {
  id: string;
  key: string;
  action: ChapterConceptAction;
  name: string;
  area: string;
  depth: number;
  summary: string;
  objectives: { text: string; depth: number }[] | null;
  prerequisites: string[] | null;
}

export interface ChapterDraft {
  title: string;
  summary: string;
  /** 배우는 순서(선행 개념이 먼저) */
  concepts: ChapterDraftConcept[];
}

export interface ChapterDraftResponse {
  draftId: string;
  draft: ChapterDraft;
}

/** 오늘 화면의 '다음 챕터 고르기' 카드 근거 */
export interface NextChapterPrompt {
  remainingMinutes: number;
  thresholdMinutes: number;
  dailyMinutes: number;
}

export interface GraphChapter {
  id: string;
  title: string;
}

/** GET /chapters/progress — 오늘의 '내 챕터' 한 줄(최근 챕터 먼저): 단계별 개념 수와 이어서 공부할 개념. */
export interface ChapterProgress {
  id: string;
  title: string;
  /** 지도에 있는 챕터 개념 수(M) */
  total: number;
  /** 숙달한 개념 수(N) */
  mastered: number;
  /** 익숙한 개념 수 */
  familiar: number;
  /** 본 적 있는 개념 수(강의를 열었고 아직 익숙 전) */
  seen: number;
  /** 이어서 공부할 개념 — 모든 강의를 읽었으면 null */
  next: { conceptId: string; name: string } | null;
  createdAt: string;
}
