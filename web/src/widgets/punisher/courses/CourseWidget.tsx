import { Check, Play } from "lucide-react";
import { Button, ErrorState, List, ListRow, ListSkeleton, Menu, ProgressSegments, Section, useToast } from "@forgen-team/ui";
import { courseLectureHref, useConceptDismiss, useCourse } from "@/src/entities/punisher";
import { describePunisherError, type CourseDetail, type CourseLecture, type CourseTask } from "@/src/shared/api/punisher";
import { useT } from "@/src/shared/i18n";
import { Link } from "@/src/shared/lib/router";
import { useScreenTitle } from "@/src/shared/lib/screen-chrome";
import { messages, timeLeft } from "./i18n";
import { TaskSection } from "./TaskSection";
import { useSwitchCourse } from "./useSwitchCourse";

type T = (typeof messages)["ko"];

/** 기본 코스는 단계(기초·중급·심화)로 나누고, 내가 만든 코스는 설계한 순서 그대로 한 묶음. */
function sectionsOf(course: CourseDetail, t: T): Array<{ key: string; title: string; lectures: CourseLecture[]; tasks: CourseTask[] }> {
  if (course.kind === "chapter") { return [{ key: "all", title: t.lectures, lectures: course.lectures, tasks: course.tasks }]; }
  const depths = [...new Set(course.lectures.map((l) => l.depth))];
  return depths.map((depth) => ({ key: String(depth), title: t.level(depth), lectures: course.lectures.filter((l) => l.depth === depth), tasks: course.tasks.filter((task) => task.depth === depth) }));
}

function lectureMeta(lecture: CourseLecture, t: T): string {
  const before = lecture.before.map((b) => `${b.name} (${b.course})`).join(", ");
  return [
    t.number(lecture.number),
    lecture.state === "done" ? t.done : "",
    lecture.state === "now" ? t.now : "",
    lecture.percent ? t.percentRead(lecture.percent) : "",
    before ? t.before(before) : "",
  ].filter(Boolean).join(" · ");
}

const ICON_SLOT = "flex h-5 w-5 shrink-0 items-center justify-center";

function StateIcon({ state }: { state: CourseLecture["state"] }) {
  return (
    <span className={ICON_SLOT} aria-hidden="true">
      {state === "done" && <Check className="h-5 w-5 text-success" />}
      {state === "now" && <Play className="h-5 w-5 text-accent-text" />}
    </span>
  );
}

/** 강의 줄 ⋯ — 필요 없는 강의는 코스에서 뺀다(되돌리기 토스트). */
function LectureMenu({ lecture }: { lecture: CourseLecture }) {
  const t = useT(messages);
  const toast = useToast();
  const dismiss = useConceptDismiss();
  const skip = () => dismiss.mutate({ conceptId: lecture.conceptId, dismissed: true }, {
    onSuccess: () => toast.undo(t.skipped, () => {
      dismiss.mutate({ conceptId: lecture.conceptId, dismissed: false }, { onError: () => toast.show(t.undoFailed, { tone: "danger" }) });
    }, t.undo),
    onError: (error) => toast.show(describePunisherError(error), { tone: "danger" }),
  });
  return (
    <Menu
      label={t.lectureActions(lecture.name)}
      items={[
        ...(lecture.state === "done" ? [] : [{ key: "skip", label: t.skip, disabled: dismiss.isPending, onSelect: skip }]),
        { key: "map", label: t.viewOnMap, href: `/map?node=${encodeURIComponent(lecture.conceptId)}` },
      ]}
    />
  );
}

/** 강의 목차 — 마치면 할 수 있는 일, 진도, 1강부터 순서대로. 아래에 이어서 듣기(지금 코스가 아니면 바꾸기도). */
export function CourseWidget({ courseId }: { courseId: string }) {
  const t = useT(messages);
  const query = useCourse(courseId);
  const course = query.data;
  useScreenTitle(course?.title);
  const { switchTo, pendingId } = useSwitchCourse();
  if (query.error) { return <ErrorState title={describePunisherError(query.error)} onRetry={() => void query.refetch()} />; }
  if (!course) { return <ListSkeleton rows={8} />; }
  const next = course.next;
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-3">
        {course.outcome && <p className="text-base text-fg">{course.outcome}</p>}
        <ProgressSegments
          total={course.total}
          done={course.lectures.flatMap((l, i) => (l.state === "done" ? [i] : []))}
          current={next ? next.number - 1 : undefined}
          label={t.progress}
          valueText={t.count(course.done, course.total)}
        >
          {[t.count(course.done, course.total), timeLeft(t, course.remainingMinutes)].join(" · ")}
        </ProgressSegments>
      </div>
      {sectionsOf(course, t).map((section) => (
        <Section key={section.key} title={section.title} description={t.count(section.lectures.filter((l) => l.state === "done").length, section.lectures.length)}>
          <List>
            {section.lectures.map((lecture) => (
              <ListRow
                key={lecture.conceptId}
                href={courseLectureHref(lecture)}
                leading={<StateIcon state={lecture.state} />}
                title={lecture.name}
                meta={lectureMeta(lecture, t)}
                metaLines={2}
                selected={lecture.state === "now"}
                trailing={<LectureMenu lecture={lecture} />}
              />
            ))}
          </List>
          {section.tasks.map((task) => <TaskSection key={task.key} courseId={course.id} task={task} />)}
        </Section>
      ))}
      {(next || !course.current) && (
        <div className="sticky bottom-[var(--app-bottom-offset)] z-nav -mx-4 flex flex-wrap items-center justify-end gap-2 border-t border-line bg-canvas px-4 py-3 fold:-mx-6 fold:px-6 lg:mx-0 lg:px-0">
          {!course.current && (
            <Button variant={next ? "primary" : "secondary"} loading={pendingId === course.id} onClick={() => switchTo(course)}>{t.switchTo}</Button>
          )}
          {next && (
            <Button asChild variant={course.current ? "primary" : "secondary"}>
              <Link href={courseLectureHref(next)}>{next.percent ? t.resume(next.number) : t.start(next.number)}</Link>
            </Button>
          )}
        </div>
      )}
    </div>
  );
}
