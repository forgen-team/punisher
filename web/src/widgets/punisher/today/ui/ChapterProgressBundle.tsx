import { ArrowRight, Layers } from "lucide-react";
import { ErrorState, IconButton, ListRow, TodayBundle } from "@forgen-team/ui";
import { useChapterProgress } from "@/src/entities/punisher";
import { describePunisherError, type ChapterProgress } from "@/src/shared/api/punisher";
import { useT } from "@/src/shared/i18n";
import { messages } from "../i18n";
import { BUNDLE_LIMIT } from "../lib/recommendations";
import { BundleList } from "./TodayBox";

/** 챕터 목록이 있는 곳 — 지도의 영역 고르기가 연 챕터를 모두 담는다. */
const CHAPTER_LIST_PATH = "/map";

function chapterHref(id: string): string {
  return `${CHAPTER_LIST_PATH}?chapter=${encodeURIComponent(id)}`;
}

interface ChapterRowProps {
  chapter: ChapterProgress;
  starting: boolean;
  onContinue: (conceptId: string) => void;
}

/** 챕터 한 줄 — 행을 누르거나 오른쪽 아이콘 버튼을 누르면 다음 개념 강의로. 다 읽은 챕터는 지도의 그 챕터를 연다. */
function ChapterRow({ chapter, starting, onContinue }: ChapterRowProps) {
  const t = useT(messages);
  const next = chapter.next;
  const meta = [t.chapterMastered(chapter.mastered, chapter.total), next ? t.chapterNext(next.name) : ""].filter(Boolean).join(" · ");
  if (!next) {
    return <ListRow href={chapterHref(chapter.id)} leading={<Layers aria-hidden />} title={chapter.title} meta={meta} />;
  }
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
 * 공부할 것 › 내 챕터 — 연 챕터마다 한 줄(최근 챕터 먼저, 최대 3): 챕터 이름 · 숙달 N/M · 다음 개념.
 * 4개 이상이면 머리 끝 "모두 보기"로 챕터 목록(지도)에. 챕터가 없으면 그리지 않는다(입구는 '강의·새 챕터' 입력).
 */
export function ChapterProgressBundle({ starting, onContinue }: { starting: boolean; onContinue: (conceptId: string) => void }) {
  const t = useT(messages);
  const progress = useChapterProgress();
  const list = progress.data ?? [];
  if (progress.error) {
    return (
      <TodayBundle source={t.chapters} label="">
        <ErrorState compact title={describePunisherError(progress.error)} onRetry={() => void progress.refetch()} />
      </TodayBundle>
    );
  }
  if (list.length === 0) { return null; }
  const more = list.length > BUNDLE_LIMIT ? { label: t.viewAll, href: CHAPTER_LIST_PATH } : undefined;
  return (
    <TodayBundle source={t.chapters} label="" count={list.length} more={more}>
      <BundleList>
        {list.slice(0, BUNDLE_LIMIT).map((chapter) => (
          <ChapterRow key={chapter.id} chapter={chapter} starting={starting} onContinue={onContinue} />
        ))}
      </BundleList>
    </TodayBundle>
  );
}
