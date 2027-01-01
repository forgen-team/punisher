import type { ReactNode } from "react";
import { Prose, ProseHeading } from "@forgen-team/ui";
import { READING_SCALE, useUiPrefs } from "@/src/shared/lib/ui-prefs";
import type { LectureContent, LectureSection } from "@/src/shared/api/punisher";
import { SECTION_KIND_LABELS } from "@/src/entities/punisher";
import { anchorElementId } from "@/src/features/punisher/lecture-progress";
import type { DeeperOrigin } from "@/src/features/punisher/term-popover";
import { PassageMarkers } from "@/src/features/punisher/reading-assist";
import { useSummaryRecalled } from "@/src/features/punisher/lecture-exercise";
import type { LectureBlock } from "@/src/shared/api/punisher";
import { groupBlocks, type BlockGroup } from "../lib/blockGroups";
import { layoutAroundSummary } from "../lib/afterSummary";
import { sectionMinutes } from "../lib/sectionMinutes";
import { BlockGroupRenderer } from "./blocks";
import { messages } from "../i18n";
import { useT } from "@/src/shared/i18n";

function anchorProps(anchor: string) {
  return anchor ? { id: anchorElementId(anchor), "data-lecture-anchor": anchor } : {};
}

/** 묶음의 첫 블록 앵커는 감싼 div 에, 접혀 있는 둘째 블록 앵커는 빈 표식으로 남겨 진도 복원이 끊기지 않게 한다. */
function groupAnchors(group: BlockGroup): [string, string] {
  if (group.type === "pause") { return [group.pause.anchor, group.output?.anchor ?? ""]; }
  if (group.type === "exercise") { return [group.exercise.anchor, group.answer?.anchor ?? ""]; }
  return [group.block.anchor, ""];
}

interface LectureBodyProps {
  content: Pick<LectureContent, "sections">;
  onBeforeDeeper?: () => DeeperOrigin | void;
  /** 섹션 제목 아래 안내(예: 질문 해설의 '내 환경 추정'은 추정임을 표시) */
  sectionNote?: (section: LectureSection) => ReactNode;
}

/**
 * 강의 본문 = 키트 Prose(ui beta.58) — 16px(--text-reading) / 행간 1.75rem, 문단·목록·강조 상자·카드가 물려받는다.
 * 글자 배율은 설정 > 읽기(이 기기)의 글자 크기(scale), 폭은 measure 를 넘기지 않아 부모 열의 --reading-measure 를 따른다.
 * 섹션 사이 간격은 앱이 쥔다(flow={false}, gap-10). 이미 article(LectureLayout) 안이라 div.
 */
export function LectureBody({ content, onBeforeDeeper, sectionNote }: LectureBodyProps) {
  const t = useT(messages);
  const { fontSize } = useUiPrefs();
  return (
    <Prose as="div" flow={false} scale={READING_SCALE[fontSize]}>
      <div className="flex flex-col gap-12">
        {content.sections.map((section, index) => (
          <section
            key={section.anchor || index}
            {...anchorProps(section.anchor)}
            aria-labelledby={`h-${section.anchor || index}`}
            className="scroll-mt-28"
          >
            {/* 섹션 제목 = 키트 ProseHeading(작은 머리말 + h2, ui beta.55). 화면 제목이 h1 이라 h2, id 는 section 의 aria-labelledby 가 가리킨다.
                목차 이동·현재 섹션·진도 저장은 section 의 id·data-lecture-anchor 를 보므로 제목 요소와 무관하다. */}
            <header className="mb-3 border-b border-line">
              <ProseHeading
                level={2}
                id={`h-${section.anchor || index}`}
                kicker={<>
                  {index + 1}. {SECTION_KIND_LABELS[section.kind] ?? section.kind}
                  {sectionMinutes(section) > 0 && ` · ${t.aboutMinutes(sectionMinutes(section))}`}
                </>}
              >
                {section.title || SECTION_KIND_LABELS[section.kind] || section.kind}
              </ProseHeading>
            </header>
            <PassageMarkers anchor={section.anchor} />
            {sectionNote?.(section)}
            <SectionBlocks section={section} onBeforeDeeper={onBeforeDeeper} />
          </section>
        ))}
      </div>
    </Prose>
  );
}

function Blocks({ blocks, onBeforeDeeper }: { blocks: LectureBlock[]; onBeforeDeeper?: LectureBodyProps["onBeforeDeeper"] }) {
  return (
    <>
      {groupBlocks(blocks).map((group, gi) => {
        const [first, second] = groupAnchors(group);
        return (
          <div key={first || `g${gi}`} {...anchorProps(first)} className="scroll-mt-28">
            <BlockGroupRenderer group={group} onBeforeDeeper={onBeforeDeeper} />
            {second && <span {...anchorProps(second)} className="block scroll-mt-28" />}
            <PassageMarkers anchor={first} />
          </div>
        );
      })}
    </>
  );
}

/** judgment_next 는 요약을 떠올린 뒤에 다음 개념(지식 지도 링크)이 보인다(lib/afterSummary). */
function SectionBlocks({ section, onBeforeDeeper }: { section: LectureSection; onBeforeDeeper?: LectureBodyProps["onBeforeDeeper"] }) {
  const layout = section.kind === "judgment_next" ? layoutAroundSummary(section.blocks) : null;
  if (!layout) { return <Blocks blocks={section.blocks} onBeforeDeeper={onBeforeDeeper} />; }
  return (
    <>
      <Blocks blocks={[...layout.before, layout.summary]} onBeforeDeeper={onBeforeDeeper} />
      <AfterSummary summary={layout.summary}>
        <Blocks blocks={layout.after} onBeforeDeeper={onBeforeDeeper} />
      </AfterSummary>
    </>
  );
}

function AfterSummary({ summary, children }: { summary: LectureBlock; children: ReactNode }) {
  const recalled = useSummaryRecalled(summary.anchor, summary.text ?? "");
  return recalled ? <>{children}</> : null;
}
