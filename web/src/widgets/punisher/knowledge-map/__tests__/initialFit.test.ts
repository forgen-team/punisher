import { describe, expect, it } from "vitest";
import type { GraphNode } from "@/src/shared/api/punisher";
import { FIT_ALL_MAX_NODES, FIT_MIN_ZOOM, FIT_PADDING, fitCandidates, fitsAtMinZoom, growFit } from "../lib/initialFit";

const node = (id: string, patch: Partial<GraphNode> = {}) => ({ id, state: "not_started", locked: false, frontier: false, ...patch }) as unknown as GraphNode;
const many = (n: number) => Array.from({ length: n }, (_, index) => node(`c${index}`));

describe("fitCandidates", () => {
  it("고른 개념이 있으면 그 개념", () => {
    expect(fitCandidates([node("a"), node("b")], "b")).toEqual([[{ id: "b" }]]);
  });

  it("좁힌 보기: 전체 → 진행·추천 노드 → 최근 진행 노드 하나", () => {
    const nodes = [node("a", { state: "in_progress" }), node("b"), node("p", { state: "in_progress" }), node("r", { frontier: true })];
    expect(fitCandidates(nodes, null, ["p"])).toEqual([undefined, [{ id: "a" }, { id: "p" }, { id: "r" }], [{ id: "p" }]]);
    expect(fitCandidates([node("a"), node("b")], null)).toEqual([undefined]);
  });

  it("전체 지도: 진행 중이 여럿이면 최근에 본 1개, 없으면 추천 노드 → 첫 추천, 둘 다 없으면 전체", () => {
    const base = many(FIT_ALL_MAX_NODES + 5);
    const p1 = node("p1", { state: "in_progress" });
    const p2 = node("p2", { state: "in_progress" });
    expect(fitCandidates([...base, p1, p2, node("r", { frontier: true })], null, ["x", "p2", "p1"])).toEqual([[{ id: "p2" }]]);
    expect(fitCandidates([...base, p1, p2], null)).toEqual([[{ id: "p1" }]]);
    expect(fitCandidates([...base, node("r", { frontier: true }), node("s", { frontier: true })], null)).toEqual([[{ id: "r" }, { id: "s" }], [{ id: "r" }]]);
    expect(fitCandidates(base, null)).toEqual([undefined]);
  });

  it("지도에 없는 고른 개념은 무시한다", () => {
    expect(fitCandidates([node("a")], "zz")).toEqual([undefined]);
  });
});

describe("fitsAtMinZoom", () => {
  const box = (x: number, y: number) => ({ x, y, width: 150, height: 60 });

  it("하한 배율로 다 들어가면 true, 멀리 떨어진 두 노드는 false", () => {
    expect(fitsAtMinZoom([box(0, 0), box(300, 100)], 800, 500)).toBe(true);
    expect(fitsAtMinZoom([box(0, 0), box(2000, 0)], 800, 500)).toBe(false);
  });

  it("경계: 필요한 배율이 하한 바로 위면 들어가고 아래면 안 들어간다", () => {
    const width = 150 * FIT_MIN_ZOOM * (1 + FIT_PADDING);
    expect(fitsAtMinZoom([box(0, 0)], width + 0.01, 1000)).toBe(true);
    expect(fitsAtMinZoom([box(0, 0)], width - 1, 1000)).toBe(false);
  });

  it("상자나 화면 크기가 없으면 false", () => {
    expect(fitsAtMinZoom([], 800, 500)).toBe(false);
    expect(fitsAtMinZoom([box(0, 0)], 0, 0)).toBe(false);
  });
});

describe("growFit", () => {
  // 가로 사슬(챕터 보기): 폭 200, 사이 80.
  const chain = new Map(Array.from({ length: 6 }, (_, index) => [`c${index}`, { x: index * 280, y: 0, width: 200, height: 60 }]));

  it("기준 노드 둘레의 가까운 노드를 하한 배율로 다 들어가는 데까지 더한다(가장자리에 반쯤 잘린 노드가 남지 않게)", () => {
    const grown = growFit([{ id: "c2" }], chain, 1000, 600);
    expect(grown?.map((ref) => ref.id).sort()).toEqual(["c0", "c1", "c2", "c3"]);
    expect(fitsAtMinZoom((grown ?? []).map((ref) => chain.get(ref.id)!), 1000, 600)).toBe(true);
  });

  it("전체(undefined)는 그대로, 다 들어가면 더하지 않고 다 들어간 묶음 그대로", () => {
    expect(growFit(undefined, chain, 1000, 600)).toBeUndefined();
    expect(growFit([{ id: "c0" }], chain, 100000, 600)?.map((ref) => ref.id).sort()).toEqual(["c0", "c1", "c2", "c3", "c4", "c5"]);
  });

  it("기준이 하한 배율로도 안 들어가면 그대로 둔다", () => {
    expect(growFit([{ id: "c0" }], chain, 100, 60)).toEqual([{ id: "c0" }]);
  });
});
