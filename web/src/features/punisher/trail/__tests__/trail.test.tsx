import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Trail } from "@/src/shared/api/punisher";

const push = vi.fn();
const returnTo = vi.fn(async (_from: string, to: string) => ({ lectureId: to, anchor: "s3", visited: ["메모리 계층", "CPU 캐시"] }));

vi.mock("@/src/shared/lib/router", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@/src/shared/lib/router")>()),
  useRouter: () => ({ push, replace: vi.fn(), back: vi.fn() }),
}));
vi.mock("@/src/shared/api/punisher", async (importOriginal) => {
  const actual = await importOriginal<typeof import("@/src/shared/api/punisher")>();
  return { ...actual, punisherApi: new Proxy(actual.punisherApi, { get: (target, key) => (key === "returnTo" ? returnTo : Reflect.get(target, key)) }) };
});

const { TrailPanel } = await import("../TrailPanel");

function trailOf(depth: number): Trail {
  const step = (n: number) => ({ lectureId: `l${n}`, conceptId: `c${n}`, name: `강의 ${n}`, completed: false });
  return { steps: Array.from({ length: depth }, (_, i) => step(i)), here: step(depth) };
}

function renderTrail(depth: number) {
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <TrailPanel trail={trailOf(depth)} />
    </QueryClientProvider>,
  );
}

describe("파고든 길", () => {
  beforeEach(() => { push.mockClear(); returnTo.mockClear(); });

  it("돌아가면 떠난 자리로 열고 무엇을 보고 왔는지 알린다", async () => {
    renderTrail(3);
    fireEvent.click(screen.getByRole("button", { name: "강의 0, 읽던 곳으로 돌아가기" }));
    await waitFor(() => expect(push).toHaveBeenCalledWith("/lectures/l0?at=s3"));
    expect(returnTo).toHaveBeenCalledWith("l3", "l0");
    expect(await screen.findByText("강의 2편을 보고 왔어요 · 메모리 계층, CPU 캐시")).toBeInTheDocument();
  });

  it("응답 전에 길 상자가 사라져도 강의로 돌아간다", async () => {
    let answer = () => {};
    returnTo.mockImplementationOnce((_from, to) => new Promise((resolve) => { answer = () => resolve({ lectureId: to, anchor: "s3", visited: ["메모리 계층"] }); }));
    const view = renderTrail(2);
    fireEvent.click(screen.getByRole("button", { name: "강의 0, 읽던 곳으로 돌아가기" }));
    await waitFor(() => expect(returnTo).toHaveBeenCalled());
    view.unmount();
    answer();
    await waitFor(() => expect(push).toHaveBeenCalledWith("/lectures/l0?at=s3"));
  });

  it("스무 단계를 파고들어도 처음과 가까운 단계가 보이고, 사이는 펼칠 수 있다", () => {
    renderTrail(20);
    expect(screen.getByText("파고든 길 · 20단계")).toBeInTheDocument();
    expect(screen.getAllByRole("button", { name: /돌아가기$/ })).toHaveLength(3);
    fireEvent.click(screen.getByRole("button", { name: "사이의 강의 17개 보기" }));
    expect(screen.getAllByRole("button", { name: /돌아가기$/ })).toHaveLength(20);
  });
});
