import { describe, expect, it } from "vitest";
import { translate } from "@/src/shared/i18n";
import { PAGE_WIDTH_MAX, SHELL_FRAME_MAX, placePageActions, shellCenterClass } from "@forgen-team/ui";
import { withAppSettings } from "../actionLayout";
import { toAppActions } from "../PageActions";
import { backFallbackFor, pageKindFor, pagePropsFor, pageWidthFor, shellPageWidthFor, usesGeneration } from "../frame";
import { messages } from "../i18n";
import { titleKeyFor } from "../titles";

const t = translate(messages, "ko");

describe("frame rules", () => {
  it("shell title-row width = body width; today caps at 1440 (TodayColumns) though its Page is split", () => {
    expect(shellPageWidthFor("/")).toBe("today");
    expect(shellPageWidthFor("")).toBe("today");
    for (const path of ["/map", "/history", "/settings", "/settings/prompts"]) {
      expect(shellPageWidthFor(path)).toBe(pageWidthFor(path));
    }
    // 강의·해설(T-reading): 머리줄은 독서 폭
    expect(shellPageWidthFor("/inquiries/1")).toBe("reading");
    expect(shellPageWidthFor("/lectures/3")).toBe("reading");
  });

  it("picks the screen kind from the path: lists/list-detail split, map/lecture canvas, forms/settings/reading read", () => {
    const kinds: Array<[string, string]> = [
      ["/", "split"],
      ["/history", "split"],
      ["/settings/prompts", "split"],
      ["/map", "canvas"],
      ["/lectures/1", "reading"],
      ["/settings", "read"],
      ["/inquiries/1", "reading"],
      ["/check/1", "read"],
      ["/cards", "read"],
      ["/chapters/new", "read"],
      ["/instant/j", "read"],
      ["/start", "read"],
      ["/nope", "read"],
    ];
    for (const [path, kind] of kinds) { expect(pageKindFor(path), path).toBe(kind); }
  });

  it("the width comes from the kit's kind table: read 768, split and canvas uncapped", () => {
    expect(pageWidthFor("/settings")).toBe("default");
    expect(pageWidthFor("/history")).toBe("split");
    expect(pageWidthFor("/map")).toBe("full");
    expect(PAGE_WIDTH_MAX[pageWidthFor("/settings")]).toBe("768px");
    for (const path of ["/", "/history", "/settings/prompts", "/map", "/lectures/1"]) {
      expect(PAGE_WIDTH_MAX[pageWidthFor(path)], path).toBeUndefined();
    }
  });

  it("reading screens (lecture, inquiry) never cap the Page: the body column alone takes the reading measure beside the TOC and aside", () => {
    for (const path of ["/lectures/1", "/inquiries/1"]) {
      expect(pagePropsFor(path), path).toEqual({ width: "full" });
      expect(PAGE_WIDTH_MAX[pageWidthFor(path)], path).toBeUndefined();
    }
    expect(pagePropsFor("/settings")).toEqual({ kind: "read" });
    expect(pagePropsFor("/map")).toEqual({ kind: "canvas" });
  });

  it("one frame = the whole app area (C-8 rev 4): no frame cap, no centring, so every screen starts at the same left line", () => {
    expect(SHELL_FRAME_MAX).toBe("none");
    for (const path of ["/", "/map", "/history", "/settings", "/settings/prompts", "/inquiries/1"]) {
      const cls = shellCenterClass(pageWidthFor(path));
      // 남는 클래스는 여백 0 인 fg-shell-frame 뿐(상한 없는 폭은 빈 문자열)
      expect(["", "fg-shell-frame"], path).toContain(cls);
    }
  });

  it("← goes nowhere on section first screens and to the section first screen otherwise", () => {
    expect(backFallbackFor("/")).toBeNull();
    expect(backFallbackFor("/map")).toBeNull();
    expect(backFallbackFor("/history")).toBeNull();
    for (const path of ["/lectures/1", "/check/1", "/cards", "/inquiries/1", "/instant/j", "/start"]) {
      expect(backFallbackFor(path)).toBe("/");
    }
    expect(backFallbackFor("/chapters/new")).toBe("/map");
    expect(backFallbackFor("/settings")).toBe("/");
    expect(backFallbackFor("/settings/prompts")).toBe("/");
  });

  it("puts the Claude banner only on screens that generate", () => {
    for (const path of ["/", "/lectures/1", "/check/1", "/inquiries/1", "/chapters/new", "/instant/j", "/start"]) {
      expect(usesGeneration(path)).toBe(true);
    }
    for (const path of ["/map", "/history", "/cards", "/settings", "/settings/prompts"]) {
      expect(usesGeneration(path)).toBe(false);
    }
  });

  it("titles each path, 오늘 included", () => {
    expect(t[titleKeyFor("/")]).toBe("오늘");
    expect(t[titleKeyFor("/map")]).toBe("지도");
    expect(t[titleKeyFor("/history")]).toBe("기록");
    expect(t[titleKeyFor("/settings")]).toBe("punisher 설정");
    expect(t[titleKeyFor("/settings/prompts")]).toBe("강의 프롬프트");
    expect(t[titleKeyFor("/nope")]).toBe("찾을 수 없어요");
  });
});

describe("page actions", () => {
  it("adds punisher 설정 last, except on the settings screen", () => {
    const list = withAppSettings([{ id: "new", label: "새 챕터", kind: "default" }], "/map", t.appSettings);
    expect(list.map((a) => a.label)).toEqual(["새 챕터", "punisher 설정"]);
    expect(list[1]).toMatchObject({ kind: "settings", href: "/settings" });
    expect(withAppSettings(null, "/settings", t.appSettings)).toEqual([]);
    expect(withAppSettings(null, "/settings/prompts", t.appSettings).map((a) => a.label)).toEqual(["punisher 설정"]);
    // 셸 ⋯ 상시 "검색"은 없다
    expect(withAppSettings(null, "/", t.appSettings).some((a) => a.id === "search")).toBe(false);
  });

  const actions = withAppSettings([
    { id: "a", label: "A", kind: "default" },
    { id: "b", label: "B", kind: "default", icon: "plus" },
    { id: "c", label: "C", kind: "default", icon: "map" },
    { id: "m", label: "M" },
    { id: "x", label: "X", danger: true },
  ], "/map", t.appSettings);

  it("maps the shell action shape to ui AppAction: no kind = ⋯ (more), icon name → picture, unknown name → none", () => {
    const mapped = toAppActions([...actions, { id: "u", label: "U", icon: "no-such-icon" }]);
    expect(mapped.find((a) => a.id === "m")?.kind).toBe("more");
    expect(mapped.find((a) => a.id === "a")?.kind).toBe("default");
    expect(mapped.find((a) => a.id === "b")?.icon).toBeTruthy();
    expect(mapped.find((a) => a.id === "u")?.icon).toBeUndefined();
  });

  it("desktop (ui placePageActions): first two defaults as text buttons, then 설정, rest in ⋯ with danger last", () => {
    const { visible, settings, overflow } = placePageActions(toAppActions(actions), "desktop");
    expect(visible.map((a) => a.id)).toEqual(["a", "b"]);
    expect(settings?.id).toBe("settings");
    expect(overflow.map((a) => a.id)).toEqual(["c", "m", "x"]);
  });

  it("phone (ui placePageActions): the first default with an icon, then ⋯ = rest → settings → danger", () => {
    const { visible, settings, overflow } = placePageActions(toAppActions(actions), "phone");
    expect(visible.map((a) => a.id)).toEqual(["b"]);
    expect(settings).toBeNull();
    expect(overflow.map((a) => a.id)).toEqual(["a", "c", "m", "settings", "x"]);
  });
});
