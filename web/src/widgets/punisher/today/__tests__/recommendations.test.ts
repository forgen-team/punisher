import { describe, expect, it } from "vitest";
import { recommendationHref } from "../lib/recommendations";

describe("다시 볼 강의 행", () => {
  it("강의가 있으면 그 강의, 없으면 /start 로 만들기(진짜 링크)", () => {
    expect(recommendationHref({ conceptId: "net.tcp", lectureId: "l 1" })).toBe("/lectures/l%201");
    expect(recommendationHref({ conceptId: "net.tcp" })).toBe("/start?concept=net.tcp");
  });
});
