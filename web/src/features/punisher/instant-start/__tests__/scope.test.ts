import { describe, expect, it } from "vitest";
import type { Resolution } from "@/src/shared/api/punisher";
import { CHAPTER_TOPIC_PARAM, canStudyAsLecture, directLectureConcept, lectureConceptId, newChapterHref, suggestedScope } from "../lib/scope";

const res = (patch: Partial<Resolution>): Resolution => ({
  query: "q", method: "llm", conceptIds: [], startingConceptId: "", path: [], ...patch,
});

describe("공부할 것 범위", () => {
  it("서버가 정한 범위를 따르고, 없으면 개념이 있을 때만 강의", () => {
    expect(suggestedScope(res({ scope: "chapter", conceptIds: ["a"] }))).toBe("chapter");
    expect(suggestedScope(res({ scope: "lecture", conceptIds: ["a"] }))).toBe("lecture");
    expect(suggestedScope(res({ conceptIds: ["a"] }))).toBe("lecture");
    expect(suggestedScope(res({ conceptIds: null }))).toBe("chapter");
  });

  it("지도에서 찾은 개념이 없으면 강의로 바꿀 수 없다(막다른 길 대신 챕터)", () => {
    expect(canStudyAsLecture(res({ conceptIds: [] }))).toBe(false);
    expect(canStudyAsLecture(res({ scope: "chapter", conceptIds: ["a", "b"] }))).toBe(true);
  });

  it("강의 이름은 출발점, 다 배운 경로면 찾은 개념", () => {
    expect(lectureConceptId(res({ conceptIds: ["target"], startingConceptId: "pre" }))).toBe("pre");
    expect(lectureConceptId(res({ conceptIds: ["target"], startingConceptId: "" }))).toBe("target");
    expect(lectureConceptId(res({ conceptIds: [] }))).toBe("");
  });

  it("딱 맞는 개념이 하나이고 출발점이 있으면 고르기 없이 바로 강의", () => {
    expect(directLectureConcept(res({ conceptIds: ["a"], startingConceptId: "a" }))).toBe("a");
    expect(directLectureConcept(res({ conceptIds: ["a", "b"], startingConceptId: "a" }))).toBe("");
    expect(directLectureConcept(res({ conceptIds: ["a"], startingConceptId: "" }))).toBe("");
  });

  it("새 챕터 주소는 입력한 글을 넘긴다", () => {
    expect(newChapterHref("쿠버네티스 네트워킹 & 보안")).toBe(`/chapters/new?${CHAPTER_TOPIC_PARAM}=%EC%BF%A0%EB%B2%84%EB%84%A4%ED%8B%B0%EC%8A%A4%20%EB%84%A4%ED%8A%B8%EC%9B%8C%ED%82%B9%20%26%20%EB%B3%B4%EC%95%88`);
  });
});
