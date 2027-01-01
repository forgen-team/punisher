import { Button, TodaySection } from "@forgen-team/ui";
import { CornerDownRight } from "lucide-react";
import { lectureAnchorHref } from "@/src/entities/punisher";
import { TrailBackButtons, placeOf, trailMessages } from "@/src/features/punisher/trail";
import type { Trail } from "@/src/shared/api/punisher";
import { useT } from "@/src/shared/i18n";
import { Link } from "@/src/shared/lib/router";
import { BoxPad } from "./TodayBox";

/** 오늘에서 보여 줄 단계 수 — 나머지는 강의를 열면 모두 보인다 */
const SHOWN = 4;

/** 닫기 전에 파고들던 길 — 이어서 듣거나, 떠난 자리로 돌아간다. */
export function TrailBundle({ trail }: { trail: Trail }) {
  const t = useT(trailMessages);
  const path = [...trail.steps, trail.here];
  const shown = path.length > SHOWN ? [path[0], ...path.slice(1 - SHOWN)] : path;
  const skipped = path.length - shown.length;
  return (
    <TodaySection title={t.resumeTitle}>
      <BoxPad className="pb-4 pt-3">
        <ol className="mb-4 flex flex-col gap-1">
          {shown.map((step, index) => step && (
            <li key={step.lectureId} className="flex items-center gap-2 text-sm">
              {index > 0 && <CornerDownRight className="size-4 shrink-0 text-fg-muted" aria-hidden="true" />}
              <span className={step === trail.here ? "font-semibold text-fg" : "text-fg-secondary"}>
                {[step.name, index === 0 ? placeOf(step, t) : "", index === 0 && skipped > 0 ? `+${skipped}` : ""].filter(Boolean).join(" · ")}
              </span>
            </li>
          ))}
        </ol>
        <div className="flex flex-wrap gap-2">
          {!trail.here.completed && (
            <Button asChild variant="primary"><Link href={lectureAnchorHref(trail.here.lectureId, trail.here.anchor)}>{t.resume}</Link></Button>
          )}
          <TrailBackButtons trail={trail} primary={trail.here.completed} />
        </div>
      </BoxPad>
    </TodaySection>
  );
}
