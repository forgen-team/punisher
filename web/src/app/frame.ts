import { pageWidthOfKind, type PageKind, type PageWidth } from "@forgen-team/ui";
import { SECTION_HREFS, isSectionRoot, segmentOf } from "@/src/widgets/punisher/nav";

// 앱 틀(Page) 규칙 — 경로만 보고 정하는 순수 함수들(policy/20 §5·§6·§7, 재설계 punisher.md §1·§2).
// 두 셸(AppShell·WitemsShell)이 같은 표를 쓴다.

/**
 * 화면 종류(policy/20 §7, C-8 2026-12-16 개정 4) — 앱은 종류만 고르고 폭은 키트가 정한다.
 * 틀 = 앱 자리 전체: 모든 화면이 앱 자리 왼쪽 끝에서 시작하고, split·canvas 는 앱 자리를 채우며 read(768)는 왼쪽에 붙는다.
 * - split: 오늘(본문 TodayColumns 가 1440 을 지킨다)·기록(대시보드·목록)·강의 프롬프트(목록 + 편집 2단)
 * - canvas: 지도·강의(목차 | 본문 | 보조 열을 강의 배치가 직접 나눈다)
 * - read: 나머지 — 설정·질문 해설·복습·카드·새 챕터·생성 중·강의 시작·없는 주소
 */
export function pageKindFor(pathname: string): PageKind {
  const path = pathname || "/";
  if (path === "/map" || path.startsWith("/map/") || path.startsWith("/lectures/")) { return "canvas"; }
  if (path === "/" || path === "/history" || path === "/settings/prompts") { return "split"; }
  return "read";
}

/** 본문 Page 폭 이름 = 종류의 폭(read → default 768, split → split, canvas → full). */
export function pageWidthFor(pathname: string): PageWidth {
  return pageWidthOfKind(pageKindFor(pathname));
}

/**
 * 셸 머리줄 폭(ctx.setPageWidth, witems#67) — 본문 Page 폭과 같은 값. 오늘("/")은 Page 가 split(상한 없음)이지만
 * 본문(TodayColumns)이 1440 에서 막히므로(ui fg-page:has(.fg-today-cols)) 머리줄도 "today" 로 맞춘다.
 */
export function shellPageWidthFor(pathname: string): PageWidth | "today" {
  return (pathname || "/") === "/" ? "today" : pageWidthFor(pathname);
}

/**
 * ← 가 주소로 바로 들어왔을 때 갈 곳(policy/20 §5 목적지 2) — 그 경로가 속한 섹션 첫 화면, 섹션 밖이면 처음("/").
 * 섹션 첫 화면이면 null(← 없음).
 */
export function backFallbackFor(pathname: string): string | null {
  if (isSectionRoot(pathname)) { return null; }
  const segment = segmentOf(pathname);
  return segment ? SECTION_HREFS[segment] : "/";
}

/** Claude 상태 배너를 둘 화면 — 생성을 쓰는 곳만(오늘·강의·복습 세션·질문 해설·새 챕터·생성 중·강의 시작). */
export function usesGeneration(pathname: string): boolean {
  const path = pathname || "/";
  return (
    path === "/"
    || path === "/chapters/new"
    || path === "/start"
    || ["/lectures/", "/check/", "/inquiries/", "/instant/"].some((prefix) => path.startsWith(prefix))
  );
}
