import { Layers } from "lucide-react";
import { Button, ErrorState, ListRow, TodayBundle } from "@forgen-team/ui";
import { useChapterProgress } from "@/src/entities/punisher";
import { describePunisherError } from "@/src/shared/api/punisher";
import { useT } from "@/src/shared/i18n";
import { messages } from "../i18n";
import { BUNDLE_LIMIT } from "../lib/recommendations";
import { BundleList } from "./TodayBox";

function chapterHref(id: string): string {
  return `/map?chapter=${encodeURIComponent(id)}`;
}

/**
 * 공부할 것 › 내 챕터 — 연 챕터마다 한 줄(최근 챕터 먼저, 최대 3): 챕터 이름 · 숙달 N/M · 다음 개념 + [이어서](다음 개념 강의로).
 * 행은 지도의 그 챕터를 연다. 챕터가 없으면 그리지 않는다(입구는 오른쪽 '강의·챕터 만들기' 입력).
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
  return (
    <TodayBundle source={t.chapters} label="" count={list.length}>
      <BundleList>
        {list.slice(0, BUNDLE_LIMIT).map((chapter) => (
          <ListRow
            key={chapter.id}
            href={chapterHref(chapter.id)}
            leading={<Layers aria-hidden />}
            title={chapter.title}
            meta={[t.chapterMastered(chapter.mastered, chapter.total), chapter.next ? t.chapterNext(chapter.next.name) : ""].filter(Boolean).join(" · ")}
            trailing={
              chapter.next ? (
                <Button
                  variant="secondary"
                  size="sm"
                  disabled={starting}
                  aria-label={t.continueChapter(chapter.title)}
                  onClick={() => chapter.next && onContinue(chapter.next.conceptId)}
                >
                  {t.continue}
                </Button>
              ) : undefined
            }
          />
        ))}
      </BundleList>
    </TodayBundle>
  );
}
