import { Suspense } from "react";
import { useParams } from "react-router-dom";
import { EmptyState, ListSkeleton, Skeleton } from "@forgen-team/ui";
import { Link, useSearchParams } from "@/src/shared/lib/router";
import { TodayWidget } from "@/src/widgets/punisher/today";
import { CourseWidget, CoursesWidget } from "@/src/widgets/punisher/courses";
import { KnowledgeMapWidget } from "@/src/widgets/punisher/knowledge-map";
import { HistoryWidget, LectureRecordWidget } from "@/src/widgets/punisher/history";
import { LectureViewer } from "@/src/widgets/punisher/lecture-viewer";
import { InstantStreamView } from "@/src/widgets/punisher/instant-stream";
import { InquiryView } from "@/src/widgets/punisher/inquiry-view";
import { CheckView } from "@/src/widgets/punisher/check-view";
import { CardsWidget } from "@/src/widgets/punisher/cards";
import { StartLectureView } from "@/src/widgets/punisher/start";
import { useT } from "@/src/shared/i18n";
import { messages } from "./i18n";

/** /cards — 복습 카드(W5a). */
export function CardsPage() {
  return <CardsWidget />;
}

/** /start?concept=&q= — 개념으로 강의 열기(오늘의 추천·강의 끝 [다음 강의]·RSS 글 해설이 startLectureHref 로 들어온다). */
export function StartPage() {
  const params = useSearchParams();
  return <StartLectureView conceptId={params.get("concept") ?? ""} query={params.get("q") ?? ""} />;
}

export function TodayPage() {
  return <TodayWidget />;
}

export function CoursesPage() {
  return <CoursesWidget />;
}

export function CoursePage() {
  const { id = "" } = useParams();
  return <CourseWidget key={id} courseId={id} />;
}

export function MapPage() {
  return (
    <Suspense fallback={<Skeleton lines={3} className="h-96" />}>
      <KnowledgeMapWidget />
    </Suspense>
  );
}

export function HistoryPage() {
  return (
    <Suspense fallback={<ListSkeleton rows={6} />}>
      <HistoryWidget />
    </Suspense>
  );
}

/** /history/lectures/:conceptId — 강의 하나를 어떻게 공부했는지. */
export function LectureRecordPage() {
  const { conceptId = "" } = useParams();
  return <LectureRecordWidget key={conceptId} conceptId={conceptId} />;
}

export function LecturePage() {
  const { id = "" } = useParams();
  return <LectureViewer key={id} lectureId={id} />;
}

export function InquiryPage() {
  const { id = "" } = useParams();
  return <InquiryView key={id} inquiryId={id} />;
}

export function CheckPage() {
  const { id = "" } = useParams();
  return <CheckView key={id} checkId={id} />;
}

export function InstantPage() {
  const { jobId = "" } = useParams();
  return <InstantStreamView key={jobId} jobId={jobId} />;
}

export function NotFoundPage() {
  const t = useT(messages);
  return (
    <EmptyState
      title={t.notFoundTitle}
      description={
        <Link href="/" className="underline">
          {t.backToToday}
        </Link>
      }
    />
  );
}
