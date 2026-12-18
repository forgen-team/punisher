import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { ChapterDraft } from "@/src/shared/api/punisher";
import { DraftPreview } from "../ui/DraftPreview";

describe("DraftPreview 선행 개념", () => {
  it("선행이 챕터 안 열쇠(key)나 지도 개념 id 로 와도 이름으로 보인다", () => {
    const draft = {
      title: "쿠버네티스 네트워킹", summary: "",
      concepts: [
        { id: "u1.pod-network", key: "pod-network", action: "reuse", name: "파드 네트워크", area: "infra", depth: 2, summary: "", objectives: null, prerequisites: ["net.tcp"] },
        { id: "u1.cni", key: "cni", action: "reuse", name: "CNI 플러그인", area: "infra", depth: 2, summary: "", objectives: null, prerequisites: ["pod-network"] },
      ],
    } as unknown as ChapterDraft;
    render(<DraftPreview draft={draft} names={new Map([["net.tcp", "TCP"]])} />);
    expect(screen.getByText("먼저 알면 좋은 것: TCP")).toBeInTheDocument();
    expect(screen.getByText("먼저 알면 좋은 것: 파드 네트워크")).toBeInTheDocument();
    expect(screen.queryByText(/pod-network/)).toBeNull();
  });
});
