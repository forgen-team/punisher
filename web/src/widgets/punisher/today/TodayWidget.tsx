import { useState, type ReactNode } from "react";
import { ErrorState, TodayColumns, TodaySection } from "@forgen-team/ui";
import { useActivity, useCourses, useCurrentTrail, useReviewSummary, useToday } from "@/src/entities/punisher";
import { ResolutionChoices, StudyInput, useLaunchInstant } from "@/src/features/punisher/instant-start";
import { FirstSetup } from "@/src/features/punisher/first-setup";
import { describePunisherError, type InstantResponse } from "@/src/shared/api/punisher";
import { formatDate, useLocale, useT } from "@/src/shared/i18n";
import { useScreenSubtitle } from "@/src/shared/lib/screen-chrome";
import { InlineError } from "@/src/shared/ui/punisher";
import { messages } from "./i18n";
import { recheckWithoutLecture, reviewBundleState, reviewTotal } from "./lib/reviewBundle";
import { BoxPad, BoxSkeleton, CourseBundle, OtherLectures, ReviewBundle, StudyTopicsBundle, TrailBundle } from "./ui";

const DATE: Intl.DateTimeFormatOptions = { month: "long", day: "numeric", weekday: "long" };

function BoxError({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  return (
    <BoxPad>
      <ErrorState title={describePunisherError(error)} onRetry={onRetry} />
    </BoxPad>
  );
}

/**
 * 오늘(T-home) — 지금 듣는 코스의 강의 하나가 첫 자리, 그다음 복습, 새 코스 만들기(입력 → 나중에 볼 주제).
 * 폰 1열(코스 → 처리할 것 → 새 코스 만들기), 본문 1024 이상 2열 3fr/2fr(왼쪽 코스·처리할 것).
 * 읽다 만 다른 강의와 주제는 개수만 보이게 접어 둔다. 제목·설정·배너·섹션 탭은 틀이 그린다.
 */
export function TodayWidget() {
  const locale = useLocale();
  const t = useT(messages);
  // 오늘 날짜는 화면 머리(Page subtitle — 제목 "오늘" 아래)에. 본문 첫 줄에는 두지 않는다.
  useScreenSubtitle(formatDate(new Date(), locale, DATE));
  const today = useToday();
  const courses = useCourses();
  const trail = useCurrentTrail();
  const summary = useReviewSummary();
  const activity = useActivity();
  const { launch, isPending, error } = useLaunchInstant();
  const [pickResult, setPickResult] = useState<InstantResponse | null>(null);

  async function start(conceptId: string, query?: string, studyRequestId?: string) {
    setPickResult(null);
    try {
      setPickResult(await launch({ conceptId, query, studyRequestId }));
    } catch {
      // 오류는 <InlineError error={error}> 가 표시한다.
    }
  }

  const data = today.data;
  const nowConcept = courses.data?.find((course) => course.current)?.next?.conceptId;
  const otherResume = (data?.items ?? []).filter((item) => item.kind === "resume" && item.conceptId !== nowConcept && item.conceptId !== trail.data?.here.conceptId);

  // 처리할 것 — 숫자는 /today, 오늘 세션은 /reviews/summary, 카드·쉬는 날은 /study/activity. 셋 다 받아야 상태가 정해진다.
  // 상자는 그대로 두고 안만 바꾼다(로딩 → 내용으로 바뀔 때 상자가 다시 그려지지 않게).
  let reviewContent: ReactNode;
  let reviewCount = 0;
  if (today.isLoading || summary.isLoading || activity.isLoading) {
    reviewContent = <BoxSkeleton rows={2} />;
  } else if (today.error || summary.error) {
    reviewContent = <BoxError error={today.error ?? summary.error} onRetry={() => { void today.refetch(); void summary.refetch(); }} />;
  } else {
    const state = reviewBundleState({
      today: data,
      session: summary.data?.today,
      cardsDue: activity.data?.today.cardsDue ?? 0,
      restToday: activity.data?.restToday ?? false,
    });
    reviewCount = state.kind === "due" || state.kind === "rest" ? reviewTotal(state.counts) : 0;
    reviewContent = <ReviewBundle state={state} />;
  }

  const askBox = (
    <TodaySection title={t.ask}>
      <div className="divide-y divide-line-subtle">
      <BoxPad className="pt-3">
        <StudyInput />
        <p className="mt-2 text-sm text-fg-secondary">{t.askHint}</p>
        <div aria-live="polite" className="mt-2 flex flex-col gap-2 empty:hidden">
          <InlineError error={error} />
          {pickResult && <ResolutionChoices response={pickResult} disabled={isPending} onPick={(id) => void start(id)} />}
        </div>
      </BoxPad>
      <StudyTopicsBundle starting={isPending} onStart={(id, query, requestId) => void start(id, query, requestId)} />
      </div>
    </TodaySection>
  );

  return (
    <div className="flex w-full flex-col gap-3">
      <TodayColumns
        todo={
          <>
            {trail.data && <TrailBundle trail={trail.data} />}
            <TodaySection title={t.course}>
              <div className="divide-y divide-line-subtle">
                <CourseBundle />
                <OtherLectures resume={otherResume} recheck={recheckWithoutLecture(data?.recheck)} />
              </div>
            </TodaySection>
            <TodaySection title={t.process} count={reviewCount}><div className="divide-y divide-line-subtle">{reviewContent}</div></TodaySection>
          </>
        }
        study={askBox}
      />
      <FirstSetup />
    </div>
  );
}
