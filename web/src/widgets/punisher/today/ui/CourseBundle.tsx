import { Button, ErrorState, List, ListRow, ProgressSegments } from "@forgen-team/ui";
import { COURSES_PATH, courseHref, courseLectureHref, useCourses, useSelectCourse } from "@/src/entities/punisher";
import { describePunisherError, type CourseSummary } from "@/src/shared/api/punisher";
import { useT } from "@/src/shared/i18n";
import { Link } from "@/src/shared/lib/router";
import { InlineError } from "@/src/shared/ui/punisher";
import { messages } from "../i18n";
import { BoxPad, BoxSkeleton } from "./TodayBox";

const LINK = "inline-flex min-h-11 items-center text-sm text-accent-text underline-offset-2 hover:underline";
/** 처음 고를 때 보이는 코스 수 — 나머지는 [코스 모두 보기] */
const FIRST_CHOICES = 3;

/** 지금 듣는 코스 — 오늘 할 일은 강의 하나. */
function CurrentCourse({ course }: { course: CourseSummary }) {
  const t = useT(messages);
  const next = course.next;
  const reading = next?.percent ? t.percentRead(next.percent) : "";
  return (
    <BoxPad className="pb-2 pt-4">
      <p className="text-base font-semibold text-fg">{course.title}</p>
      <div className="mb-6 mt-2">
        <ProgressSegments
          total={course.total}
          done={course.done}
          label={t.courseProgress}
          valueText={t.courseCount(course.done, course.total)}
        >
          {t.courseCount(course.done, course.total)}
        </ProgressSegments>
      </div>
      {next ? (
        <>
          <p className="text-sm font-medium text-accent-text">{t.lectureNumber(next.number)}</p>
          <p className="text-2xl font-semibold text-fg">{next.name}</p>
          <p className="mb-4 mt-1 text-sm tabular-nums text-fg-secondary">{[reading, reading ? t.minutesLeft(next.minutesLeft) : t.aboutMinutes(next.minutesLeft)].filter(Boolean).join(" · ")}</p>
          <Button asChild variant="primary" className="w-full">
            <Link href={courseLectureHref(next)}>{reading ? t.continueLecture : t.startThisLecture}</Link>
          </Button>
        </>
      ) : (
        <>
          <p className="mb-4 text-xl font-semibold text-fg">{t.courseFinished}</p>
          <Button asChild variant="primary" className="w-full"><Link href={COURSES_PATH}>{t.pickNextCourse}</Link></Button>
        </>
      )}
      <div className="mt-1 flex flex-wrap gap-x-6">
        <Link href={courseHref(course.id)} className={LINK}>{t.courseLectures}</Link>
        {next && <Link href={COURSES_PATH} className={LINK}>{t.changeCourse}</Link>}
      </div>
    </BoxPad>
  );
}

/** 아직 고른 코스가 없을 때 — 셋만 보이고, 고르면 바로 1강이 나온다. */
function FirstCourse({ courses }: { courses: CourseSummary[] }) {
  const t = useT(messages);
  const select = useSelectCourse();
  return (
    <>
      <BoxPad className="pt-3"><p className="text-base font-semibold text-fg">{t.pickFirstCourse}</p></BoxPad>
      <List>
        {courses.slice(0, FIRST_CHOICES).map((course) => (
          <ListRow
            key={course.id}
            href={courseHref(course.id)}
            title={course.title}
            meta={course.outcome}
            metaLines={2}
            trailing={
              <Button size="sm" variant="secondary" aria-label={t.takeCourseNamed(course.title)} disabled={select.isPending} loading={select.isPending && select.variables === course.id} onClick={() => select.mutate(course.id)}>
                {t.takeCourse}
              </Button>
            }
          />
        ))}
      </List>
      <BoxPad>
        <InlineError error={select.error} />
        <Link href={COURSES_PATH} className={LINK}>{t.allCourses}</Link>
      </BoxPad>
    </>
  );
}

/** 오늘 › 지금 듣는 코스. */
export function CourseBundle() {
  const courses = useCourses();
  if (courses.isLoading) { return <BoxSkeleton rows={3} />; }
  if (courses.error) {
    return <BoxPad><ErrorState title={describePunisherError(courses.error)} onRetry={() => void courses.refetch()} /></BoxPad>;
  }
  const list = courses.data ?? [];
  const current = list.find((c) => c.current);
  return current ? <CurrentCourse course={current} /> : <FirstCourse courses={list} />;
}
