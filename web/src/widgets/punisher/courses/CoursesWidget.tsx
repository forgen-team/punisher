import { Button, ErrorState, List, ListRow, ListSkeleton, Section } from "@forgen-team/ui";
import { courseHref, useCourses } from "@/src/entities/punisher";
import { describePunisherError, type CourseSummary } from "@/src/shared/api/punisher";
import { useT } from "@/src/shared/i18n";
import { Link } from "@/src/shared/lib/router";
import { usePageActions, useScreenSubtitle } from "@/src/shared/lib/screen-chrome";
import { useMemo } from "react";
import { messages, timeLeft } from "./i18n";
import { useSwitchCourse } from "./useSwitchCourse";

interface CourseRowProps {
  course: CourseSummary;
  pending: boolean;
  onSwitch?: (course: CourseSummary) => void;
}

/** 코스 한 줄 — 누르면 강의 목차. 내가 만든 코스는 그 자리에서 지금 코스로 바꿀 수 있다. */
function CourseRow({ course, pending, onSwitch }: CourseRowProps) {
  const t = useT(messages);
  const meta = [t.count(course.done, course.total), course.after && !course.current && course.done === 0 ? t.after(course.after) : timeLeft(t, course.remainingMinutes)].join(" · ");
  return (
    <ListRow
      href={courseHref(course.id)}
      title={course.title}
      meta={meta}
      metaLines={2}
      trailing={onSwitch && course.next ? (
        <Button size="sm" variant="secondary" loading={pending} onClick={() => onSwitch(course)}>{t.switchTo}</Button>
      ) : undefined}
    />
  );
}

/** 코스 고르기 — 지금 듣는 코스 · 내가 만든 코스 · 기본 코스 · 전체 지도. */
export function CoursesWidget() {
  const t = useT(messages);
  useScreenSubtitle(t.subtitle);
  usePageActions(useMemo(() => [{ id: "new-course", label: t.newCourse, icon: "plus", href: "/chapters/new", kind: "default" as const }], [t]));
  const courses = useCourses();
  const { switchTo, pendingId } = useSwitchCourse();
  if (courses.isLoading) { return <ListSkeleton rows={8} />; }
  if (courses.error) { return <ErrorState title={describePunisherError(courses.error)} onRetry={() => void courses.refetch()} />; }
  const list = courses.data ?? [];
  const current = list.filter((c) => c.current);
  const mine = list.filter((c) => c.kind === "chapter" && !c.current);
  const builtin = list.filter((c) => c.kind === "area" && !c.current);
  return (
    <div className="flex flex-col gap-6">
      {current.length > 0 && (
        <Section title={t.current}>
          <List>{current.map((c) => <CourseRow key={c.id} course={c} pending={false} />)}</List>
        </Section>
      )}
      {mine.length > 0 && (
        <Section title={t.mine} count={mine.length}>
          <List>{mine.map((c) => <CourseRow key={c.id} course={c} pending={pendingId === c.id} onSwitch={switchTo} />)}</List>
        </Section>
      )}
      <Section title={t.builtin} count={builtin.length}>
        <List>{builtin.map((c) => <CourseRow key={c.id} course={c} pending={false} />)}</List>
      </Section>
      <Link href="/map" className="self-start text-sm text-accent-text underline-offset-2 hover:underline">{t.map}</Link>
    </div>
  );
}

