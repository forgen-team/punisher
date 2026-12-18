import { CHAPTER_TOPIC_PARAM } from "@/src/features/punisher/instant-start";
import { useSearchParams } from "@/src/shared/lib/router";
import { ChapterPickerWidget } from "@/src/widgets/punisher/chapter-picker";

/** 새 챕터 (T-steps) — 제목·←·설정은 틀이 그린다. ?topic= 은 오늘에서 넘긴 '공부하고 싶은 것'. */
export function NewChapterPage() {
  const params = useSearchParams();
  return <ChapterPickerWidget initialTopic={params.get(CHAPTER_TOPIC_PARAM) ?? ""} />;
}
