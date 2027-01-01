import { useId, useState } from "react";
import { Button, Disclosure, TextField } from "@forgen-team/ui";
import { useSaveCourseTask } from "@/src/entities/punisher";
import type { CourseTask } from "@/src/shared/api/punisher";
import { useT } from "@/src/shared/i18n";
import { InlineError } from "@/src/shared/ui/punisher";
import { messages } from "./i18n";

const NOTE_MAX = 5000;

/** 단계 끝의 실무 과제 — 상황 → 해 볼 일 → 끝났다는 기준 → 해 본 내용. 강의 진도와는 따로 센다. */
export function TaskSection({ courseId, task }: { courseId: string; task: CourseTask }) {
  const t = useT(messages);
  const headingId = useId();
  const [note, setNote] = useState(task.note);
  const save = useSaveCourseTask(courseId);
  const done = Boolean(task.doneAt);
  const store = (next: boolean) => save.mutate({ key: task.key, note, done: next });
  return (
    <div className="border-b border-line">
      <Disclosure title={`${t.task}: ${task.title}`} meta={done ? t.taskDone : undefined}>
        <div className="flex flex-col gap-4 px-4 pb-4 text-sm text-fg">
          <p className="break-keep text-fg-secondary">{task.situation}</p>
          <div>
            <p id={`${headingId}-steps`} className="font-semibold">{t.taskSteps}</p>
            <ol aria-labelledby={`${headingId}-steps`} className="mt-1 list-decimal space-y-1 break-keep pl-6">{task.steps.map((s) => <li key={s}>{s}</li>)}</ol>
          </div>
          <div>
            <p id={`${headingId}-done`} className="font-semibold">{t.taskCriteria}</p>
            <ul aria-labelledby={`${headingId}-done`} className="mt-1 list-disc space-y-1 break-keep pl-6">{task.done.map((s) => <li key={s}>{s}</li>)}</ul>
          </div>
          <TextField multiline label={t.taskNote} value={note} onValueChange={({ value }) => setNote(value)} maxGraphemeCount={NOTE_MAX} hideCharacterCount />
          <div className="flex flex-wrap gap-2">
            <Button variant={done ? "secondary" : "primary"} loading={save.isPending && save.variables.done !== done} disabled={save.isPending} onClick={() => store(!done)}>{done ? t.taskUndo : t.taskFinish}</Button>
            <Button variant="secondary" loading={save.isPending && save.variables.done === done} disabled={save.isPending || note === task.note} onClick={() => store(done)}>{t.taskSave}</Button>
          </div>
          <InlineError error={save.error} />
        </div>
      </Disclosure>
    </div>
  );
}
