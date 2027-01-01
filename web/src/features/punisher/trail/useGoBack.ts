import { useToast } from "@forgen-team/ui";
import { lectureAnchorHref, useReturnTo } from "@/src/entities/punisher";
import { useT } from "@/src/shared/i18n";
import { useRouter } from "@/src/shared/lib/router";
import { messages } from "./i18n";

/** 파고든 길에서 돌아간다 — 그 강의에서 떠난 자리로 열고, 무엇을 보고 왔는지 알린다. */
export function useGoBack(from: string) {
  const t = useT(messages);
  const toast = useToast();
  const router = useRouter();
  const back = useReturnTo();
  function goBack(to: string) {
    // 돌아가면 길이 없어져 이 버튼도 사라진다 — mutate 의 콜백은 그때 불리지 않으므로 promise 로 잇는다.
    back.mutateAsync({ from, to }).then(
      (res) => {
        router.push(lectureAnchorHref(res.lectureId, res.anchor));
        toast.show(t.returned(res.visited.length, res.visited.join(", ")));
      },
      () => toast.show(t.failed, { tone: "danger" }),
    );
  }
  return { goBack, pendingTo: back.isPending ? back.variables.to : null };
}
