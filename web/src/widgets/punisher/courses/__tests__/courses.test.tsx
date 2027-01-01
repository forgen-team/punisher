import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter, useLocation } from "react-router-dom";
import type { CourseDetail, CourseLecture, CourseSummary } from "@/src/shared/api/punisher";

const lecture = (patch: Partial<CourseLecture>): CourseLecture => ({ number: 1, conceptId: "x", name: "x", depth: 1, state: "todo", minutesLeft: 20, before: [], ...patch });
const course = (patch: Partial<CourseSummary>): CourseSummary => ({
  id: "area-os", kind: "area", title: "운영체제", outcome: "원인을 좁힐 수 있어요", total: 3, done: 1, remainingMinutes: 130, current: false, next: lecture({ number: 2, conceptId: "os.vm" }), ...patch,
});

let detail: CourseDetail;
let list: CourseSummary[];
const api = {
  listCourses: vi.fn(async () => list),
  getCourse: vi.fn(async () => detail),
  selectCourse: vi.fn(async (courseId: string) => ({ courseId })),
  dismissConcept: vi.fn(async () => undefined),
  saveCourseTask: vi.fn(async (_id: string, key: string, body: { note: string; done: boolean }) => ({ key, done: body.done })),
};
vi.mock("@/src/shared/api/punisher", async (importOriginal) => {
  const actual = await importOriginal<typeof import("@/src/shared/api/punisher")>();
  return { ...actual, punisherApi: new Proxy(actual.punisherApi, { get: (t, key) => (key in api ? api[key as keyof typeof api] : Reflect.get(t, key)) }) };
});
const { CourseWidget, CoursesWidget } = await import("../index");

let where = "";
function Where() {
  where = useLocation().pathname;
  return null;
}
function show(ui: React.ReactElement) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(<MemoryRouter initialEntries={["/courses"]}><QueryClientProvider client={client}>{ui}<Where /></QueryClientProvider></MemoryRouter>);
}

beforeEach(() => {
  api.selectCourse.mockClear();
  const lectures = [
    lecture({ number: 1, conceptId: "os.proc", name: "프로세스", state: "done", lectureId: "l1" }),
    lecture({ number: 2, conceptId: "os.vm", name: "가상 메모리", state: "now", lectureId: "l2", anchor: "p4", percent: 35 }),
    lecture({ number: 3, conceptId: "os.socket", name: "소켓", depth: 2, before: [{ conceptId: "net.tcp", name: "TCP", course: "네트워크와 웹" }] }),
  ];
  detail = { ...course({ current: true, next: lectures[1] }), lectures, tasks: [{ key: "basics", depth: 1, title: "파일을 못 여는 서버 가려내기", situation: "서버가 죽어요", steps: ["strace로 보기"], done: ["원인을 말할 수 있어요"], note: "" }] };
  list = [course({ id: "chapter-k", kind: "chapter", title: "Kafka", done: 0 }), course({ current: true }), course({ id: "area-infra-ops", title: "인프라와 운영", done: 0, after: "운영체제" })];
});

describe("강의 목차", () => {
  it("단계별로 번호가 붙은 강의, 이어서 듣기는 읽던 자리로, 다른 코스의 선행은 안내만", async () => {
    show(<CourseWidget courseId="area-os" />);
    expect(await screen.findByText("원인을 좁힐 수 있어요")).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: /기초/ })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: /중급/ })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: /^프로세스/ })).toHaveAttribute("href", "/lectures/l1");
    const socket = screen.getByRole("link", { name: /^소켓/ });
    expect(socket).toHaveAttribute("href", "/start?concept=os.socket");
    expect(socket).toHaveTextContent("3강 · 먼저 보면 좋아요: TCP (네트워크와 웹)");
    expect(screen.getByRole("link", { name: "2강 이어서 듣기" })).toHaveAttribute("href", "/lectures/l2?at=p4");
    expect(screen.queryByRole("button", { name: "지금 이 코스로 바꾸기" })).toBeNull();
  });

  it("필요 없는 강의는 ⋯ 에서 뺀다", async () => {
    show(<CourseWidget courseId="area-os" />);
    const trigger = await screen.findByRole("button", { name: "소켓 동작" });
    act(() => {
      fireEvent.pointerDown(trigger, { button: 0, pointerType: "mouse" });
      fireEvent.click(trigger);
    });
    const menu = await screen.findByRole("menu", { name: "소켓 동작" });
    fireEvent.click(within(menu).getByRole("menuitem", { name: "필요 없음" }));
    await waitFor(() => expect(api.dismissConcept).toHaveBeenCalledWith("os.socket"));
  });
});

describe("실무 과제", () => {
  it("단계 끝에 있고, 해 본 내용을 적어 완료로 표시한다", async () => {
    show(<CourseWidget courseId="area-os" />);
    fireEvent.click(await screen.findByRole("button", { name: /실무 과제: 파일을 못 여는 서버 가려내기/ }));
    expect(screen.getByText("strace로 보기")).toBeVisible();
    fireEvent.change(screen.getByRole("textbox", { name: "해 본 내용" }), { target: { value: "EACCES 였다" } });
    fireEvent.click(screen.getByRole("button", { name: "해 봤어요" }));
    await waitFor(() => expect(api.saveCourseTask).toHaveBeenCalledWith("area-os", "basics", { note: "EACCES 였다", done: true }));
  });
});

describe("코스 고르기", () => {
  it("내가 만든 코스는 따로 있고, 바꾸기를 눌러야 지금 코스가 된다", async () => {
    show(<CoursesWidget />);
    const mine = (await screen.findByRole("heading", { name: /내가 만든 코스/ })).closest("section") as HTMLElement;
    expect(within(mine).getByRole("link", { name: /^Kafka/ })).toHaveAttribute("href", "/courses/chapter-k");
    expect(screen.getByRole("link", { name: /^인프라와 운영/ })).toHaveTextContent("‘운영체제’ 코스를 먼저 들으면 좋아요");
    expect(screen.getByRole("link", { name: "전체 지도로 보기" })).toHaveAttribute("href", "/map");
    fireEvent.click(within(mine).getByRole("button", { name: "지금 이 코스로 바꾸기" }));
    await waitFor(() => expect(api.selectCourse).toHaveBeenCalledWith("chapter-k"));
    await waitFor(() => expect(where).toBe("/"));
  });
});
