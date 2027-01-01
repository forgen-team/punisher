import type { HistoryNode } from "@/src/shared/api/punisher";

export function recordHref(conceptId: string): string {
  return `/history/lectures/${encodeURIComponent(conceptId)}`;
}

/** 나무를 깊이와 함께 한 줄씩 — 들여쓰기는 화면이 정한다. */
export function flattenTree(nodes: HistoryNode[], level = 1): Array<{ node: HistoryNode; level: number }> {
  return nodes.flatMap((node) => [{ node, level }, ...flattenTree(node.children, level + 1)]);
}
