import type { ReactNode } from "react";
import { Check, CornerDownRight, CornerUpLeft, ListChecks, MessageCircleQuestion, NotebookPen, Play } from "lucide-react";
import { Button, EmptyState, ErrorState, List, ListRow, ListSkeleton, Section } from "@forgen-team/ui";
import { courseHref, lectureAnchorHref, lectureHref, useConceptRecord } from "@/src/entities/punisher";
import { PunisherApiError, describePunisherError, type ConceptRecord, type RecordEvent, type RecordEventKind } from "@/src/shared/api/punisher";
import { formatDate, useLocale, useT } from "@/src/shared/i18n";
import { Link } from "@/src/shared/lib/router";
import { useScreenTitle } from "@/src/shared/lib/screen-chrome";
import { messages } from "./i18n";

type T = (typeof messages)["ko"];

const ICONS: Record<RecordEventKind, ReactNode> = {
  started: <Play aria-hidden="true" />,
  dug: <CornerDownRight aria-hidden="true" />,
  returned: <CornerUpLeft aria-hidden="true" />,
  question: <MessageCircleQuestion aria-hidden="true" />,
  note: <NotebookPen aria-hidden="true" />,
  check: <ListChecks aria-hidden="true" />,
  completed: <Check aria-hidden="true" />,
};

const WHEN: Intl.DateTimeFormatOptions = { month: "long", day: "numeric", hour: "2-digit", minute: "2-digit", hourCycle: "h23" };

function eventTitle(event: RecordEvent, t: T): string {
  switch (event.kind) {
    case "started": return t.evStarted;
    case "dug": return (event.level ?? 1) > 1 ? t.evDugDeeper(event.text ?? "", event.level ?? 1) : t.evDug(event.text ?? "");
    case "returned": return t.evReturned;
    case "question": return t.evQuestion(event.text ?? "");
    case "note": return t.evNote(event.text ?? "");
    case "check": return t.evCheck(event.correct ?? 0, event.total ?? 0);
    case "completed": return t.evCompleted;
  }
}

function Remaining({ record }: { record: ConceptRecord }) {
  const t = useT(messages);
  const checked = record.events.some((e) => e.kind === "check");
  if (record.completedAt && checked) { return null; }
  return (
    <Section title={t.remaining}>
      <div className="flex flex-col items-start gap-3">
        <p className="text-sm text-fg-secondary">{record.completedAt ? t.leftCheck : t.leftReading(Math.max(0, 100 - record.percent))}</p>
        <Button asChild variant="primary"><Link href={lectureHref(record.lectureId)}>{record.completedAt ? t.openLecture : t.continueLecture}</Link></Button>
      </div>
    </Section>
  );
}

/** 강의 하나의 기록 — 언제 시작해 어디로 파고들었다 돌아왔고, 무엇을 묻고 틀렸는지 시간순으로. */
export function LectureRecordWidget({ conceptId }: { conceptId: string }) {
  const t = useT(messages);
  const locale = useLocale();
  const query = useConceptRecord(conceptId);
  const record = query.data;
  useScreenTitle(record?.name);
  if (query.error instanceof PunisherApiError && query.error.status === 404) { return <EmptyState title={t.noRecord} />; }
  if (query.error) { return <ErrorState title={describePunisherError(query.error)} onRetry={() => void query.refetch()} />; }
  if (!record) { return <ListSkeleton rows={6} />; }
  return (
    <div className="flex flex-col gap-6">
      {record.course && record.courseId && (
        <p className="text-sm text-fg-secondary">
          <Link href={courseHref(record.courseId)} className="text-accent-text underline-offset-2 hover:underline">{record.course}</Link>
          {record.number ? ` · ${t.lectureNumber(record.number)}` : ""}
        </p>
      )}
      <Section title={t.howStudied}>
        <List>
          {record.events.map((event, index) => (
            <ListRow
              key={`${event.kind}-${event.at}-${index}`}
              href={event.lectureId ? lectureAnchorHref(event.lectureId, event.anchor) : undefined}
              leading={ICONS[event.kind]}
              title={eventTitle(event, t)}
              meta={formatDate(new Date(event.at), locale, WHEN)}
            />
          ))}
        </List>
      </Section>
      <Remaining record={record} />
    </div>
  );
}
