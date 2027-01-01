import { useState } from "react";
import { CornerDownRight } from "lucide-react";
import { Button } from "@forgen-team/ui";
import type { Trail, TrailStep } from "@/src/shared/api/punisher";
import { useT } from "@/src/shared/i18n";
import { messages } from "./i18n";
import { useGoBack } from "./useGoBack";

/** 이만큼까지는 다 보이고, 넘으면 처음과 가까운 둘만 보인다(길은 계속 쌓인다) */
const SHOWN_STEPS = 4;
const NEAREST = 2;

type T = (typeof messages)["ko"];

export function placeOf(step: TrailStep, t: T): string {
  return step.course && step.number ? t.place(step.course, step.number) : "";
}

/** 처음부터 지금까지 들어온 강의 — 어느 단계로든 바로 돌아간다. 단계 수에는 한도가 없다. */
export function TrailPanel({ trail }: { trail: Trail }) {
  const t = useT(messages);
  const [expanded, setExpanded] = useState(false);
  const { goBack, pendingTo } = useGoBack(trail.here.lectureId);
  const { steps } = trail;
  const folded = !expanded && steps.length > SHOWN_STEPS;
  const shown = folded ? [steps[0], ...steps.slice(-NEAREST)] : steps;
  return (
    <nav aria-label={t.title} className="mb-6 border border-line bg-accent-subtle px-4 py-3">
      <p className="text-sm font-medium text-fg-secondary">{[t.title, t.levels(steps.length)].join(" · ")}</p>
      <ol className="mt-1">
        {shown.map((step, index) => step && (
          <li key={step.lectureId}>
            {folded && index === 1 && (
              <Button size="sm" variant="ghost" onClick={() => setExpanded(true)}>{t.hidden(steps.length - shown.length)}</Button>
            )}
            <div className="flex min-h-11 items-center gap-2">
              {index > 0 && <CornerDownRight className="size-4 shrink-0 text-fg-muted" aria-hidden="true" />}
              <span className="min-w-0 flex-1 text-sm">
                <span className="text-fg">{step.name}</span>
                {index === 0 && placeOf(step, t) && <span className="text-fg-secondary"> · {placeOf(step, t)}</span>}
              </span>
              <Button size="sm" variant="ghost" aria-label={t.backTo(step.name)} loading={pendingTo === step.lectureId} disabled={pendingTo !== null} onClick={() => goBack(step.lectureId)}>{t.back}</Button>
            </div>
          </li>
        ))}
        <li aria-current="step" className="flex min-h-11 items-center gap-2 text-sm">
          <CornerDownRight className="size-4 shrink-0 text-fg-muted" aria-hidden="true" />
          <span className="min-w-0 flex-1 font-semibold text-fg">{trail.here.name}</span>
          <span className="px-2 text-accent-text">{t.here}</span>
        </li>
      </ol>
    </nav>
  );
}

/** 강의 끝·오늘에서 쓰는 돌아가기 버튼 — 한 단계, 그리고 처음 강의로. */
export function TrailBackButtons({ trail, primary }: { trail: Trail; primary: boolean }) {
  const t = useT(messages);
  const { goBack, pendingTo } = useGoBack(trail.here.lectureId);
  const first = trail.steps[0];
  const parent = trail.steps[trail.steps.length - 1];
  if (!first || !parent) { return null; }
  const button = (step: TrailStep, label: string, main: boolean) => (
    <Button variant={main ? "primary" : "secondary"} loading={pendingTo === step.lectureId} disabled={pendingTo !== null} onClick={() => goBack(step.lectureId)}>{label}</Button>
  );
  if (first === parent) { return button(first, t.only(first.name), primary); }
  return (
    <>
      {button(parent, t.oneUp(parent.name), primary)}
      {button(first, t.toStart(first.name), false)}
    </>
  );
}
