import { useState } from "react";
import { ArrowRight, Layers } from "lucide-react";
import { ErrorState, IconButton, ListRow, TodayBundle } from "@forgen-team/ui";
import { useChapterProgress } from "@/src/entities/punisher";
import { describePunisherError, type ChapterProgress } from "@/src/shared/api/punisher";
import { useT } from "@/src/shared/i18n";
import { messages } from "../i18n";
import { BUNDLE_LIMIT } from "../lib/recommendations";
import { BundleList, MoreToggle } from "./TodayBox";

/** 오늘에 보일 챕터 — 강의를 다 읽은 챕터(이어서 공부할 개념 없음)는 지도에서 본다. */
export function activeChapters(list: readonly ChapterProgress[] | undefined): Array<ChapterProgress & { next: NonNullable<ChapterProgress["next"]> }> {
  return (list ?? []).filter((c): c is ChapterProgress & { next: NonNullable<ChapterProgress["next"]> } => c.next !== null);
}

interface ChapterRowProps {
  chapter: ReturnType<typeof activeChapters>[number];
  starting: boolean;
  onContinue: (conceptId: string) => void;
}

/** 챕터 한 줄 — 행을 누르거나 오른쪽 아이콘 버튼을 누르면 다음 개념 강의로. */
function ChapterRow({ chapter, starting, onContinue }: ChapterRowProps) {
  const t = useT(messages);
  const next = chapter.next;
  const stages = [
    chapter.mastered > 0 ? t.stageMastered(chapter.mastered) : "",
    chapter.familiar > 0 ? t.stageFamiliar(chapter.familiar) : "",
    chapter.seen > 0 ? t.stageSeen(chapter.seen) : "",
  ].filter(Boolean).join(" · ") || t.stageMastered(0);
  // 다음 개념을 앞에 — 폰 폭에서 줄이 잘려도 [이어서]가 여는 개념은 보인다.
  const meta = `${t.chapterNext(next.name)} · ${t.chapterOf(stages, chapter.total)}`;
  const go = () => { if (!starting) { onContinue(next.conceptId); } };
  return (
    <ListRow
      onClick={go}
      leading={<Layers aria-hidden />}
      title={chapter.title}
      meta={meta}
      trailing={<IconButton aria-label={t.continueChapter(chapter.title)} icon={<ArrowRight aria-hidden />} disabled={starting} onClick={go} />}
    />
  );
}

/**
 * 공부할 것 › 내 챕터 — 공부 중인 챕터마다 한 줄(최근 챕터 먼저): 챕터 이름 · 다음 개념 · 단계별 개념 수 / M.
 * 3줄을 넘으면 같은 상자 다른 묶음처럼 "n개 더"로 그 자리에서 펼친다. 공부 중인 챕터가 없으면 그리지 않는다.
 */
export function ChapterProgressBundle({ starting, onContinue }: { starting: boolean; onContinue: (conceptId: string) => void }) {
  const t = useT(messages);
  const progress = useChapterProgress();
  const [expanded, setExpanded] = useState(false);
  const list = activeChapters(progress.data);
  if (progress.error) {
    return (
      <TodayBundle source={t.chapters} label="">
        <ErrorState compact title={describePunisherError(progress.error)} onRetry={() => void progress.refetch()} />
      </TodayBundle>
    );
  }
  if (list.length === 0) { return null; }
  const visible = expanded ? list : list.slice(0, BUNDLE_LIMIT);
  return (
    <TodayBundle source={t.chapters} label="" count={list.length}>
      <BundleList>
        {visible.map((chapter) => (
          <ChapterRow key={chapter.id} chapter={chapter} starting={starting} onContinue={onContinue} />
        ))}
      </BundleList>
      <MoreToggle hidden={list.length - BUNDLE_LIMIT} expanded={expanded} onToggle={() => setExpanded((v) => !v)} />
    </TodayBundle>
  );
}
