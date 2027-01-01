import { useToast } from "@forgen-team/ui";
import { useSelectCourse } from "@/src/entities/punisher";
import { describePunisherError, type CourseSummary } from "@/src/shared/api/punisher";
import { useRouter } from "@/src/shared/lib/router";
import { useT } from "@/src/shared/i18n";
import { messages } from "./i18n";

/** 지금 코스 바꾸기 — 바꾸면 오늘로 가서 그 코스의 강의부터 보인다. */
export function useSwitchCourse() {
  const t = useT(messages);
  const toast = useToast();
  const router = useRouter();
  const select = useSelectCourse();
  return {
    pendingId: select.isPending ? select.variables : undefined,
    switchTo: (course: Pick<CourseSummary, "id" | "title">) =>
      select.mutate(course.id, {
        onSuccess: () => {
          toast.show(t.switched(course.title));
          router.push("/");
        },
        onError: (error) => toast.show(describePunisherError(error), { tone: "danger" }),
      }),
  };
}
