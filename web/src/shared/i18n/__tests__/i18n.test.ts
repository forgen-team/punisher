import { describe, expect, it } from "vitest";
import { unit } from "../format";
import { defineMessages, translate } from "../messages";

describe("i18n", () => {
  const m = defineMessages({
    ko: { title: "오늘", count: (n: number) => unit(n, "item") },
    en: { title: "Today", count: (n: number) => `${n} items` },
  });
  it("picks the locale's catalog", () => {
    expect(translate(m, "ko").title).toBe("오늘");
    expect(translate(m, "ko").count(1284)).toBe("1,284개");
    expect(translate(m, "en").count(3)).toBe("3 items");
  });
  it("수와 단위는 포맷터로 붙인다(키트에 없는 초·주 포함)", () => {
    expect([unit(5, "minute"), unit(2, "hour"), unit(3, "times"), unit(40, "second"), unit(8, "week")]).toEqual(["5분", "2시간", "3번", "40초", "8주"]);
  });
});
