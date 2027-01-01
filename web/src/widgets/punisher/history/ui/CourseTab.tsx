import { CornerDownRight } from "lucide-react";
import { Disclosure, EmptyState, ErrorState, List, ListRow, ListSkeleton, ProgressSegments } from "@forgen-team/ui";
import { useCourseHistory } from "@/src/entities/punisher";
import { describePunisherError, type CourseHistory, type HistoryNode } from "@/src/shared/api/punisher";
import { useLocale, useT, type Locale } from "@/src/shared/i18n";
import { flattenTree, recordHref } from "../lib/courseHistory";
import { historyDay } from "../lib/historyDate";
import { messages } from "../i18n";
import { ToToday } from "./ToToday";

type T = (typeof messages)["ko"];

/** 들여쓰기는 여기까지만 넓어진다 — 더 깊은 단계는 글로 센다(폰에서 글이 눌리지 않게) */
const MAX_INDENT = 4;
const INDENT_REM = 1;

function nodeMeta(node: HistoryNode, t: T, locale: Locale, extra: string[] = []): string {
  return [
    ...extra,
    node.lastAt ? historyDay(node.lastAt, locale) : "",
    node.completedAt ? "" : t.percentRead(node.percent),
    node.missed ? t.missed(node.missed) : "",
    node.questions ? t.questionCount(node.questions) : "",
  ].filter(Boolean).join(" · ");
}

function LectureRows({ node }: { node: HistoryNode }) {
  const t = useT(messages);
  const locale = useLocale();
  return (
    <>
      <ListRow href={recordHref(node.conceptId)} title={node.name} meta={nodeMeta(node, t, locale, node.number ? [t.lectureNumber(node.number)] : [])} metaLines={2} />
      {flattenTree(node.children).map(({ node: dug, level }) => (
        <ListRow
          key={dug.conceptId}
          href={recordHref(dug.conceptId)}
          liProps={{ style: { paddingLeft: `${Math.min(level, MAX_INDENT) * INDENT_REM}rem` } }}
          leading={<CornerDownRight aria-hidden="true" />}
          title={dug.name}
          meta={nodeMeta(dug, t, locale, [t.dugLevel(level), dug.course ?? ""])}
          metaLines={2}
        />
      ))}
    </>
  );
}

function courseMeta(course: CourseHistory, t: T, locale: Locale): string {
  return [
    course.startedAt ? t.since(historyDay(course.startedAt, locale)) : "",
    course.id ? t.lectureCount(course.done, course.total) : "",
    course.onlyDug && course.id ? t.onlyDug : "",
    course.dug ? t.dugCount(course.dug) : "",
    course.questions ? t.questionCount(course.questions) : "",
  ].filter(Boolean).join(" · ");
}

/** 기록 첫 화면 — 코스마다 들은 강의를 순서대로, 파고든 강의는 그 아래 나무로. 지금 코스만 펼쳐 둔다. */
export function CourseTab() {
  const t = useT(messages);
  const locale = useLocale();
  const query = useCourseHistory();
  if (query.error) { return <ErrorState title={describePunisherError(query.error)} onRetry={() => void query.refetch()} />; }
  if (!query.data) { return <ListSkeleton rows={6} />; }
  if (query.data.length === 0) { return <EmptyState title={t.emptyLearn} action={<ToToday />} />; }
  return (
    <div className="flex w-full max-w-3xl flex-col divide-y divide-line border-y border-line">
      {query.data.map((course, index) => (
        <Disclosure key={course.id || "other"} title={course.title || t.otherCourse} meta={course.current ? t.currentCourse : undefined} defaultOpen={index === 0}>
          <div className="flex flex-col gap-3 pb-4">
            <div className="flex flex-col gap-2 px-4">
              {course.id && <ProgressSegments total={course.total} done={course.done} label={course.title} valueText={t.lectureCount(course.done, course.total)} />}
              <p className="text-sm text-fg-secondary">{courseMeta(course, t, locale)}</p>
            </div>
            <List>{course.lectures.map((node) => <LectureRows key={node.conceptId} node={node} />)}</List>
          </div>
        </Disclosure>
      ))}
    </div>
  );
}
