import { Button, List, ListRow, Section } from "@forgen-team/ui";
import { areaLabel } from "@/src/entities/punisher";
import { useLaunchInstant } from "@/src/features/punisher/instant-start";
import type { ConceptLink } from "@/src/shared/api/punisher";
import { useT } from "@/src/shared/i18n";
import { InlineError } from "@/src/shared/ui/punisher";
import { messages } from "../i18n";

const MAX_SHOWN = 3;

/** 아직 안 배운 선행 강의 — 막지 않고 권한다. 듣고 오면 이 강의로 돌아온다(파고든 길). */
export function BeforeLectures({ lectureId, prerequisites, onTrail }: { lectureId: string; prerequisites: ConceptLink[]; onTrail: ReadonlySet<string> }) {
  const t = useT(messages);
  const { launch, isPending, error } = useLaunchInstant();
  const missing = prerequisites.filter((p) => !p.dismissed && p.userState !== "completed" && p.userState !== "known" && !onTrail.has(p.id));
  if (missing.length === 0) { return null; }
  const open = (conceptId: string) => {
    launch({ conceptId, parentLectureId: lectureId }).catch(() => undefined); // 오류는 아래 InlineError 가 보인다
  };
  return (
    <Section title={t.beforeTitle} className="mb-6">
      <List>
        {missing.slice(0, MAX_SHOWN).map((p) => (
          <ListRow
            key={p.id}
            title={p.name}
            meta={areaLabel(p.area)}
            trailing={<Button size="sm" variant="secondary" disabled={isPending} aria-label={t.beforeOpenNamed(p.name)} onClick={() => open(p.id)}>{t.beforeOpen}</Button>}
          />
        ))}
      </List>
      <InlineError error={error} />
    </Section>
  );
}
