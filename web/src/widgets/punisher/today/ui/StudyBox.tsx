import { BookOpen } from "lucide-react";
import { Disclosure, ListRow } from "@forgen-team/ui";
import { groupByParent } from "@/src/entities/punisher";
import { ResumeRow, resumeKey, useResumeDismiss } from "@/src/features/punisher/resume-dismiss";
import type { RecheckCard, Recommendation } from "@/src/shared/api/punisher";
import { DeeperGroup } from "@/src/shared/ui/punisher";
import { useT } from "@/src/shared/i18n";
import { messages } from "../i18n";
import { recommendationHref } from "../lib/recommendations";
import { BundleList } from "./TodayBox";

interface OtherLecturesProps {
  /** 읽다 만 강의 중 코스의 지금 강의가 아닌 것 */
  resume: Recommendation[];
  /** 자꾸 틀려서 다시 볼 개념(연 강의가 없는 것) */
  recheck: RecheckCard[];
}

/**
 * 지금 듣는 코스 아래 접힌 줄 — 읽다 만 다른 강의와 다시 볼 강의. 할 일을 하나로 보이려고 접어 두되 사라지지는 않는다.
 * "더 깊게" 본 강의는 원 강의 아래로 묶는다.
 */
export function OtherLectures({ resume, recheck }: OtherLecturesProps) {
  const t = useT(messages);
  const dismiss = useResumeDismiss();
  const total = resume.length + recheck.length;
  if (total === 0) { return null; }
  const groups = groupByParent(resume, resumeKey, (it) => it.parentLectureId);
  const row = (item: Recommendation) => <ResumeRow key={resumeKey(item)} item={item} dismissing={dismiss.pending} onDismiss={dismiss.dismiss} />;
  return (
    <Disclosure title={t.otherLectures} meta={t.countItems(total)}>
      <BundleList>
        {groups.map(({ item, children }) => (
          <DeeperGroup key={resumeKey(item)} parent={row(item)}>{children.map((child) => row(child))}</DeeperGroup>
        ))}
        {recheck.map((card) => (
          <ListRow key={card.conceptId} href={recommendationHref(card)} leading={<BookOpen aria-hidden />} title={card.conceptName} meta={t.recheckReason} />
        ))}
      </BundleList>
    </Disclosure>
  );
}
