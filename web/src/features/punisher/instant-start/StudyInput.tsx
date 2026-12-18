import { useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { Button, TextField, useToast } from "@forgen-team/ui";
import { useConcepts, useCreateStudyRequest } from "@/src/entities/punisher";
import { InlineError } from "@/src/shared/ui/punisher";
import { useDraftState } from "@/src/shared/lib/drafts";
import { useConfirmLeave, useRouter } from "@/src/shared/lib/router";
import type { InstantResponse, Resolution, StudyScope } from "@/src/shared/api/punisher";
import { useT } from "@/src/shared/i18n";
import { ResolutionChoices } from "./ResolutionChoices";
import { useLaunchInstant } from "./useLaunchInstant";
import { canStudyAsLecture, directLectureConcept, lectureConceptId, newChapterHref, suggestedScope } from "./lib/scope";
import { messages } from "./i18n";

const MAX = 500;
const DEFAULT_CHAPTER_SIZE = 8;

interface Plan {
  query: string;
  resolution: Resolution;
  scope: StudyScope;
}

/**
 * 오늘 › 강의·새 챕터 — '공부하고 싶은 것' 입력 하나 + [보내기].
 * 보내면 지도에서 개념을 찾아 범위를 한 줄로 보인다: 강의 한 편(개념 이름) / 새 챕터(개념 약 n개). 한 번에 다른 쪽으로 바꾼다.
 * 강의: 딱 맞는 개념이 하나면 바로 시작, 여럿이면 후보 고르기. 챕터: 입력한 글을 넘겨 새 챕터 설계(/chapters/new?topic=)로.
 * 질문 해설(묻기)은 강의를 읽다가 구절에서만 연다 — 여기서는 만들지 않는다.
 */
export function StudyInput() {
  const router = useRouter();
  const confirmLeave = useConfirmLeave();
  const t = useT(messages);
  const toast = useToast();
  // 쓰던 글은 이 기기에 보관한다 — 다른 화면에 갔다 와도 남는다. 보내면 칸을 비우고 보낸 글은 미리보기 줄에 보인다(점검 17).
  const draft = useDraftState("instant-query", "");
  const query = draft.value;
  // 응답을 기다리는 동안 새로 쓴 글을 지우지 않게, 응답이 온 때의 칸 값을 읽는다.
  const latestQuery = useRef(query);
  latestQuery.current = query;
  const [plan, setPlan] = useState<Plan | null>(null);
  const [choices, setChoices] = useState<InstantResponse | null>(null);
  // 보낸 글 — 칸을 비운 뒤에도 미리보기·선택지 줄에 보이고, 고르기·나중에 공부에 넘긴다.
  const [sent, setSent] = useState("");
  // 새 챕터 화면으로 넘어가는 동안 한 번 더 누르지 않게.
  const [navigating, setNavigating] = useState(false);
  const instant = useLaunchInstant();
  const later = useCreateStudyRequest();
  const { data: concepts } = useConcepts();
  const isPending = instant.isPending || navigating;
  const tooLong = query.trim().length > MAX;

  function nameOf(res: Resolution, id: string): string {
    return res.path?.find((step) => step.conceptId === id)?.name ?? concepts?.find((c) => c.id === id)?.name ?? id;
  }

  async function submit() {
    const trimmed = query.trim();
    if (!trimmed || isPending || tooLong) { return; }
    setPlan(null);
    setChoices(null);
    try {
      const res = await instant.launch({ query: trimmed });
      if (latestQuery.current.trim() === trimmed) { draft.discard(); }
      setSent(trimmed);
      if (res?.resolution) {
        setPlan({ query: trimmed, resolution: res.resolution, scope: suggestedScope(res.resolution) });
      } else if (res) {
        setChoices(res);
      }
    } catch {
      // 오류는 아래 <InlineError error={instant.error}> 가 표시한다.
    }
  }

  async function startLecture(current: Plan) {
    const conceptId = directLectureConcept(current.resolution);
    if (!conceptId) {
      setChoices({ status: "needs_selection", resolution: current.resolution });
      return;
    }
    try {
      setChoices(await instant.launch({ conceptId, query: current.query }));
    } catch {
      // 미리보기를 두고 오류만 표시한다.
    }
  }

  async function designChapter(current: Plan) {
    // 떠나기 확인 창에서 머물면 이동하지 않으므로 버튼도 막지 않는다.
    if (!(await confirmLeave())) { return; }
    setNavigating(true);
    router.push(newChapterHref(current.query), { guard: false });
  }

  async function pick(conceptId: string) {
    try {
      setChoices(await instant.launch({ conceptId, query: sent || undefined }));
    } catch {
      // 선택지를 유지하고 오류만 표시한다.
    }
  }

  function studyLater() {
    if (!sent || later.isPending) { return; }
    later.mutate(sent, {
      onSuccess: () => {
        setPlan(null);
        setChoices(null);
        toast.show(t.savedForLater);
      },
    });
  }

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    void submit();
  }

  function handleKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key !== "Enter" || event.nativeEvent.isComposing || event.shiftKey) { return; }
    event.preventDefault();
    void submit();
  }

  let preview = null;
  if (plan && !choices) {
    const lecture = plan.scope === "lecture";
    const other: StudyScope = lecture ? "chapter" : "lecture";
    const canSwitch = lecture || canStudyAsLecture(plan.resolution);
    const line = lecture
      ? t.lecturePlan(nameOf(plan.resolution, lectureConceptId(plan.resolution)))
      : t.chapterPlan(plan.resolution.chapterSize || DEFAULT_CHAPTER_SIZE);
    preview = (
      <div className="flex flex-col gap-2 border-y border-line py-3">
        <p role="status" className="text-sm text-fg-secondary">
          <span className="font-medium text-fg">{plan.query}</span>
          {" · "}
          {line}
        </p>
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="ghost" size="sm" disabled={isPending || later.isPending} onClick={studyLater}>
            {t.studyLater}
          </Button>
          {/* 바꾸기와 주 버튼은 한 묶음 — 좁은 폭에서 꺾여도 함께 오른쪽에 남는다. */}
          <div className="ml-auto flex items-center gap-2">
            {canSwitch && (
              <Button variant="secondary" size="sm" disabled={isPending} onClick={() => setPlan({ ...plan, scope: other })}>
                {lecture ? t.switchToChapter : t.switchToLecture}
              </Button>
            )}
            <Button
              variant="primary"
              size="sm"
              loading={isPending}
              onClick={() => (lecture ? void startLecture(plan) : void designChapter(plan))}
            >
              {lecture ? t.startLecture : t.designChapter}
            </Button>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-3">
      <form onSubmit={handleSubmit} className="flex flex-col gap-2">
        <TextField
          multiline
          label={t.label}
          value={query}
          onValueChange={({ value }) => draft.setValue(value)}
          placeholder={t.placeholder}
          textareaProps={{
            maxLength: MAX,
            rows: 3,
            enterKeyHint: "send",
            onKeyDown: handleKeyDown,
            className: "resize-y",
          }}
        />
        <div className="flex items-center justify-end gap-3">
          {tooLong && (
            <span role="alert" className="text-xs font-medium tabular-nums text-danger">
              {t.tooLong(MAX)}
            </span>
          )}
          <Button type="submit" variant={plan || choices ? "secondary" : "primary"} size="sm" loading={instant.isPending && !plan} disabled={!query.trim() || tooLong}>
            {t.send}
          </Button>
        </div>
      </form>
      <div aria-live="polite" className="flex flex-col gap-2 empty:hidden">
        <InlineError error={instant.error ?? later.error} />
        {preview}
        {choices && (
          <ResolutionChoices response={choices} query={sent} disabled={isPending || later.isPending} onPick={pick} onLater={studyLater} />
        )}
      </div>
    </div>
  );
}
