
import { useId } from "react";
import { Badge } from "@forgen-team/ui";
import { areaLabel } from "@/src/entities/punisher";
import type { ChapterDraft } from "@/src/shared/api/punisher";
import { useT } from "@/src/shared/i18n";
import { CONCEPT_ACTION_LABELS, messages } from "../i18n";

interface DraftPreviewProps {
  draft: ChapterDraft;
  /** 지도에 이미 있는 개념 id → 이름(선행 개념 표시용) */
  names: ReadonlyMap<string, string>;
}

/** 영역 · 깊이 · 목표 수 — 지도에 이미 있는 개념(reuse)은 초안에 영역·깊이가 비어 올 수 있어 빈 값은 뺀다. */
function metaOf(c: ChapterDraft["concepts"][number], t: (typeof messages)["ko"]): string {
  return [
    c.area ? areaLabel(c.area) : "",
    c.depth > 0 ? t.depth(c.depth) : "",
    c.action !== "reuse" ? t.objectiveCount(c.objectives?.length ?? 0) : "",
  ]
    .filter(Boolean)
    .join(" · ");
}

/** 이 설계로 지도에 새로 생기는 개념 수(이미 지도에 있는 개념을 다시 쓰는 것은 빼고) — 0이면 반영할 것이 없다. */
export function newConceptCount(draft: ChapterDraft): number {
  return draft.concepts.filter((c) => c.action !== "reuse").length;
}

/** 미리보기: 배우는 순서대로 개념·선행·목표 수 — Footer 의 [지도에 반영]을 눌러야 지도에 반영된다. */
export function DraftPreview({ draft, names }: DraftPreviewProps) {
  // 선행은 개념 id 나 챕터 안 열쇠(key, 예: "pod-network")로 온다 — 둘 다 이름으로 바꾼다.
  const inChapter = new Map(draft.concepts.flatMap((c) => [[c.id, c.name], [c.key, c.name]] as const));
  const nameOf = (id: string) => inChapter.get(id) ?? names.get(id) ?? id;
  const newCount = newConceptCount(draft);
  const titleId = useId();
  const t = useT(messages);
  const actionLabels = useT(CONCEPT_ACTION_LABELS);

  return (
    <section aria-label={draft.title}>
      <header className="flex flex-col gap-1 border-b border-line pb-4">
        <p className="text-xs font-semibold text-accent-text">{t.previewLabel}</p>
        <h2 id={titleId} className="break-keep text-xl font-semibold text-fg">
          {draft.title}
        </h2>
        {draft.summary && <p className="break-keep text-sm text-fg-secondary">{draft.summary}</p>}
        <p className="text-xs text-fg-muted">{t.newConcepts(newCount)}</p>
      </header>
      <ol>
        {draft.concepts.map((c, index) => (
          <li key={c.id} className="flex break-inside-avoid gap-3 border-b border-line py-3 last:border-b-0">
            <span className="mt-0.5 w-6 shrink-0 text-right text-sm font-semibold tabular-nums text-fg-muted">{index + 1}</span>
            <div className="min-w-0 flex-1">
              <p className="flex flex-wrap items-center gap-1.5 text-base font-semibold text-fg">
                {c.name}
                <Badge variant="weak" tone={c.action === "create" ? "brand" : "neutral"}>{actionLabels[c.action]}</Badge>
              </p>
              {metaOf(c, t) && <p className="mt-0.5 text-xs text-fg-muted">{metaOf(c, t)}</p>}
              {c.summary && c.action !== "reuse" && <p className="mt-1 break-keep text-sm text-fg-secondary">{c.summary}</p>}
              {(c.practical_cases ?? []).length > 0 && (
                <p className="mt-1 break-keep text-sm text-fg-secondary">{t.practicalCase((c.practical_cases ?? [])[0] ?? "")}</p>
              )}
              {(c.prerequisites ?? []).length > 0 && (
                <p className="mt-1 break-keep text-xs text-fg-secondary">{t.prerequisites((c.prerequisites ?? []).map((id) => nameOf(id)).join(", "))}</p>
              )}
            </div>
          </li>
        ))}
      </ol>
      {draft.task?.title && (
        <div className="border-t border-line py-3">
          <p className="text-sm font-semibold text-accent-text">{t.finalTask}</p>
          <p className="break-keep text-base font-semibold text-fg">{draft.task.title}</p>
          <p className="mt-1 break-keep text-sm text-fg-secondary">{draft.task.situation}</p>
        </div>
      )}
    </section>
  );
}
