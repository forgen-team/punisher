import { formatDate } from "@/src/shared/i18n";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, configure, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter, useLocation } from "react-router-dom";
import type { ActivityResponse, CourseLecture, CourseSummary, InstantResponse, LearningSettingsResponse, Recommendation, ReviewSummary, StudyRequest, TodayResponse } from "@/src/shared/api/punisher";

const rec = (patch: Partial<Recommendation>): Recommendation => ({
  kind: "goal_path", conceptId: "x", conceptName: "x", area: "network", depth: 1, title: "", reason: "", practicalSituation: "", estimatedMinutes: 10, ...patch,
});

const lecture = (patch: Partial<CourseLecture>): CourseLecture => ({ number: 1, conceptId: "x", name: "x", depth: 1, state: "now", minutesLeft: 20, before: [], ...patch });
const course = (patch: Partial<CourseSummary>): CourseSummary => ({
  id: "area-os", kind: "area", title: "운영체제", outcome: "서버가 죽는 원인을 좁힐 수 있어요", total: 28, done: 7, remainingMinutes: 420, current: true,
  next: lecture({ number: 8, conceptId: "os.vm", name: "가상 메모리", lectureId: "l8", anchor: "p3", percent: 35, minutesLeft: 13 }), ...patch,
});

let today: TodayResponse;
let summary: ReviewSummary;
let activity: ActivityResponse;
let requests: StudyRequest[];
let courses: CourseSummary[];
let instant: InstantResponse;

const api = {
  getToday: vi.fn(async () => today),
  getReviewSummary: vi.fn(async () => summary),
  getLearningSettings: vi.fn(async (): Promise<LearningSettingsResponse> => ({ settings: { dailyMinutes: 30, readerLevel: "practitioner" }, exampleLanguages: [] }) as unknown as LearningSettingsResponse),
  listStudyRequests: vi.fn(async () => requests),
  listInquiries: vi.fn(async () => []),
  listConcepts: vi.fn(async () => []),
  listCourses: vi.fn(async () => courses),
  selectCourse: vi.fn(async (courseId: string) => { courses = courses.map((c) => ({ ...c, current: c.id === courseId })); return { courseId }; }),
  startInstant: vi.fn(async (): Promise<InstantResponse> => instant),
  createInquiry: vi.fn(async () => ({ id: "q1" })),
  createStudyRequest: vi.fn(async (query: string) => ({ id: "s9", query })),
  dismissConcept: vi.fn(async () => undefined),
  restoreConcept: vi.fn(async () => undefined),
  dismissLecture: vi.fn(async () => undefined),
  restoreLecture: vi.fn(async () => undefined),
};
const study = { activity: vi.fn(async () => activity) };

vi.mock("@/src/shared/api/punisher", async (importOriginal) => {
  const actual = await importOriginal<typeof import("@/src/shared/api/punisher")>();
  const proxy = <T extends object>(target: T, fakes: Record<string, unknown>) =>
    new Proxy(target, { get: (t, key) => (typeof key === "string" && key in fakes ? fakes[key] : Reflect.get(t, key)) });
  return { ...actual, punisherApi: proxy(actual.punisherApi, api), studyApi: proxy(actual.studyApi, study) };
});

const { TodayWidget } = await import("../TodayWidget");
const { useLeaveGuard } = await import("@/src/shared/lib/leave-guard");

/** 다른 곳에 저장하지 않은 편집이 있는 상태 — 앱 안 이동이 확인 창을 띄운다. */
function UnsavedElsewhere() {
  useLeaveGuard(true);
  return null;
}
const { useScreenChrome } = await import("@/src/shared/lib/screen-chrome");

/** 화면이 틀에 넘긴 부제(Page subtitle)를 읽어 둔다. */
let subtitle: string | null = null;
let location = "";
function ChromeProbe() {
  subtitle = useScreenChrome().subtitle;
  const here = useLocation();
  location = `${here.pathname}${here.search}`;
  return null;
}

// 첫 렌더는 부품 모듈을 불러오느라 느리다 — 상자 세 개의 쿼리가 다 끝날 때까지 기다린다.
configure({ asyncUtilTimeout: 4000 });

function renderToday(options: { unsaved?: boolean } = {}) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  return render(
    <MemoryRouter>
      <QueryClientProvider client={client}>
        <TodayWidget />
        <ChromeProbe />
        {options.unsaved && <UnsavedElsewhere />}
      </QueryClientProvider>
    </MemoryRouter>,
  );
}

const box = (name: string) => screen.findByRole("region", { name });
const group = (name: string) => screen.findByRole("group", { name: new RegExp(`^${name}`) });

async function openMenu(label: string) {
  const trigger = await screen.findByRole("button", { name: label });
  act(() => {
    fireEvent.pointerDown(trigger, { button: 0, pointerType: "mouse" });
    fireEvent.click(trigger);
  });
  return screen.findByRole("menu", { name: label });
}

beforeEach(() => {
  today = {
    items: [
      rec({ kind: "resume", conceptId: "net.cache", conceptName: "HTTP 캐시", lectureId: "l12", title: "Cache-Control 로 응답 재사용하기", percent: 40, anchor: "p7" }),
      rec({ conceptId: "net.etag", conceptName: "ETag 와 조건부 요청", lectureId: "l31", reason: "읽던 강의 다음", estimatedMinutes: 12 }),
      rec({ kind: "new_goal", conceptId: "db.index", conceptName: "SQL 인덱스 기초", reason: "새 목표", estimatedMinutes: 15 }),
    ],
    exhausted: false,
    review: { due: 12, overdue: 0, queued: 0, estimatedMinutes: 15, backlogged: false, lectureMinutes: 30, verify: 0 },
    unchecked: [{ lectureId: "l7", conceptId: "os.proc", conceptName: "프로세스", area: "os", title: "" }],
    synthesis: { due: true },
    session: { lectureMinutes: 27, checkMinutes: 5, reviewMinutes: 10 },
    nextChapter: { remainingMinutes: 95, thresholdMinutes: 420, dailyMinutes: 30 },
  };
  summary = { due: 12, overdue: 0, queued: 0, estimatedMinutes: 15, backlogged: false, throughput: 20, grader: "self", reviewMinutes: 10, verify: 0, today: null };
  activity = { days: [], today: { reviewsDone: 0, reviewsDue: 12, cardsDone: 0, cardsDue: 8, lecturesDone: 0 }, restDays: [], restToday: false, dailyMinutes: 30 };
  requests = [];
  courses = [course({})];
  instant = { status: "needs_selection" };
  window.localStorage.clear();
  api.startInstant.mockClear();
  api.createInquiry.mockClear();
});

describe("오늘 — 상자·묶음", () => {
  it("처리할 것: 복습 묶음 숫자 줄 · 약 n분 · [복습 시작] · [카드로 복습]", async () => {
    renderToday();
    const process = await box("처리할 것");
    await waitFor(() => expect(within(process).getByText("복습 12")).toBeInTheDocument());
    expect(within(process).getByRole("heading", { name: /^처리할 것/ })).toHaveTextContent("처리할 것21");
    expect(within(process).getByText(/확인 대기 1/)).toBeInTheDocument();
    expect(within(process).getByText(/카드 8/)).toBeInTheDocument();
    expect(within(process).getByText(/종합 1/)).toBeInTheDocument();
    expect(within(process).getByText("약 15분")).toBeInTheDocument();
    expect(within(process).getByRole("button", { name: "복습 시작" })).toBeInTheDocument();
    expect(within(process).getByRole("link", { name: "카드로 복습" })).toHaveAttribute("href", "/cards");
  });

  it("지금 듣는 코스: 강의 하나만 크게 — 이어서 듣기는 읽던 자리로", async () => {
    renderToday();
    const now = await box("지금 듣는 코스");
    const go = await within(now).findByRole("link", { name: "이어서 듣기" });
    expect(go).toHaveAttribute("href", "/lectures/l8?at=p3");
    for (const text of ["운영체제", "7 / 28강", "8강", "가상 메모리", "35% 읽음 · 약 13분 남음"]) { expect(now).toHaveTextContent(text); }
    expect(within(now).getByRole("link", { name: "강의 목차" })).toHaveAttribute("href", "/courses/area-os");
    expect(within(now).getByRole("link", { name: "코스 바꾸기" })).toHaveAttribute("href", "/courses");
    // 여러 영역이 섞인 추천 목록은 없다.
    expect(screen.queryByText("SQL 인덱스 기초")).toBeNull();
  });

  it("아직 안 연 강의는 /start 로, 다 들은 코스는 다음 코스 고르기", async () => {
    courses = [course({ next: lecture({ number: 9, conceptId: "os.race", name: "경쟁 조건" }) })];
    const first = renderToday();
    expect(await screen.findByRole("link", { name: "강의 듣기" })).toHaveAttribute("href", "/start?concept=os.race");
    first.unmount();
    courses = [course({ done: 28, next: null })];
    renderToday();
    expect(await screen.findByText("이 코스를 다 들었어요")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "다음 코스 고르기" })).toHaveAttribute("href", "/courses");
  });

  it("고른 코스가 없으면 셋만 보이고, 고르면 그 코스의 강의가 나온다", async () => {
    courses = ["a", "b", "c", "d"].map((id) => course({ id, title: `코스 ${id}`, current: false }));
    renderToday();
    const now = await box("지금 듣는 코스");
    await within(now).findByText("어떤 코스부터 들을까요?");
    expect(within(now).getAllByRole("button", { name: /^코스 . 듣기$/ })).toHaveLength(3);
    fireEvent.click(within(now).getByRole("button", { name: "코스 b 듣기" }));
    expect(await within(now).findByRole("link", { name: "이어서 듣기" })).toBeInTheDocument();
    expect(api.selectCourse).toHaveBeenCalledWith("b");
  });

  it("읽다 만 다른 강의는 개수만 보이고, 펼치면 읽던 자리로 간다", async () => {
    renderToday();
    const more = await screen.findByRole("button", { name: /^읽다 만 다른 강의/ });
    expect(more).toHaveAttribute("aria-expanded", "false");
    fireEvent.click(more);
    const link = await screen.findByRole("link", { name: /HTTP 캐시/ });
    expect(link).toHaveAttribute("href", "/lectures/l12?at=p7");
    expect(link).toHaveTextContent("Cache-Control 로 응답 재사용하기 · 40% 읽음");
  });

  it("코스의 지금 강의는 '읽다 만 다른 강의'에 다시 나오지 않는다", async () => {
    courses = [course({ next: lecture({ conceptId: "net.cache", lectureId: "l12", percent: 40 }) })];
    renderToday();
    await screen.findByRole("link", { name: "이어서 듣기" });
    await waitFor(() => expect(screen.queryByRole("button", { name: /^읽다 만 다른 강의/ })).toBeNull());
  });

  it("오늘 날짜는 본문이 아니라 화면 부제(Page subtitle)로 넘긴다", async () => {
    renderToday();
    await box("지금 듣는 코스");
    const date = formatDate(new Date(), "ko", { month: "long", day: "numeric", weekday: "long" });
    expect(subtitle).toBe(date);
    expect(screen.queryByText(date)).toBeNull();
  });

  it("새 코스 만들기: 보이는 라벨이 달린 입력 하나 + 보내기(질문하기 전환 없음), 공부할 주제, 최근 질문 묶음 없음", async () => {
    requests = [
      { id: "s1", source: "rss", sourceRef: "", query: "TLS 핸드셰이크", context: null, resolvedConceptIds: ["net.tls"], status: "resolved", idempotencyKey: "", resolveAttempts: 1, learned: false, createdAt: "", updatedAt: "" },
    ];
    renderToday();
    const ask = await box("새 코스 만들기");
    expect(within(ask).queryByRole("radio")).toBeNull();
    const input = within(ask).getByRole("textbox", { name: "공부하고 싶은 것" });
    expect(input).not.toHaveAttribute("aria-label");
    expect(within(ask).getByText("공부하고 싶은 것")).toBeVisible();
    expect(within(ask).queryByRole("group", { name: /^최근 질문/ })).toBeNull();
    expect(within(ask).getByRole("button", { name: "보내기" })).toBeDisabled();
    const topics = await within(ask).findByRole("button", { name: /^나중에 볼 주제/ });
    expect(within(ask).queryByRole("button", { name: "강의 시작" })).toBeNull();
    fireEvent.click(topics);
    expect(ask).toHaveTextContent("RSS 글에서");
    expect(within(ask).getByRole("button", { name: "강의 시작" })).toBeInTheDocument();
  });
});

async function send(text: string) {
  const ask = await box("새 코스 만들기");
  fireEvent.change(within(ask).getByRole("textbox", { name: "공부하고 싶은 것" }), { target: { value: text } });
  fireEvent.click(within(ask).getByRole("button", { name: "보내기" }));
  return ask;
}

const path = (conceptId: string, name: string) =>
  ({ conceptId, name, area: "network", depth: 1, state: "not_started", locked: false, isTarget: true, isNext: true }) as const;

describe("오늘 — 공부하고 싶은 것 → 범위 미리보기", () => {
  it("지도에 있는 개념 하나: 강의 한 편 → [새 코스로 바꾸기] ↔ [강의 한 편으로 바꾸기] → [강의 시작]은 고르기 없이 그 개념", async () => {
    instant = {
      status: "needs_selection",
      resolution: { query: "TCP 핸드셰이크", method: "alias", conceptIds: ["net.tcp"], startingConceptId: "net.tcp", path: [path("net.tcp", "TCP 핸드셰이크")], scope: "lecture", chapterSize: 8 },
    };
    renderToday();
    const ask = await send("TCP 핸드셰이크");
    expect(await within(ask).findByRole("status")).toHaveTextContent("TCP 핸드셰이크 · AI가 강의 한 편(TCP 핸드셰이크)으로 만들게요");
    // 보내면 칸은 비우고, 보낸 글은 미리보기 줄에 남는다.
    expect(within(ask).getByRole("textbox", { name: "공부하고 싶은 것" })).toHaveValue("");
    expect(api.createInquiry).not.toHaveBeenCalled();

    fireEvent.click(within(ask).getByRole("button", { name: "새 코스로 바꾸기" }));
    expect(within(ask).getByRole("status")).toHaveTextContent("AI가 새 코스(개념 약 8개)로 만들게요");
    fireEvent.click(within(ask).getByRole("button", { name: "강의 한 편으로 바꾸기" }));

    instant = { status: "started", jobId: "j1", conceptId: "net.tcp" };
    fireEvent.click(within(ask).getByRole("button", { name: "강의 시작" }));
    await waitFor(() => expect(location).toBe("/instant/j1"));
    expect(api.startInstant).toHaveBeenLastCalledWith({ conceptId: "net.tcp", query: "TCP 핸드셰이크" });
  });

  it("지도에 없는 주제: 막다른 길 대신 새 코스 — 강의로 바꾸기 없음, [새 코스]는 입력한 글을 넘긴다", async () => {
    instant = { status: "needs_selection", resolution: { query: "q", method: "none", conceptIds: [], startingConceptId: "", path: [], scope: "chapter", chapterSize: 9 } };
    renderToday();
    const ask = await send("쿠버네티스 네트워킹");
    expect(await within(ask).findByRole("status")).toHaveTextContent("쿠버네티스 네트워킹 · AI가 새 코스(개념 약 9개)로 만들게요");
    expect(within(ask).queryByRole("button", { name: "강의 한 편으로 바꾸기" })).toBeNull();
    expect(within(ask).queryByText(/다른 표현으로/)).toBeNull();
    fireEvent.click(within(ask).getByRole("button", { name: "새 코스" }));
    await waitFor(() => expect(location).toBe(`/chapters/new?topic=${encodeURIComponent("쿠버네티스 네트워킹")}`));
  });

  it("기다리는 동안 새로 쓴 글은 응답이 와도 지우지 않는다(보낸 글과 같을 때만 비운다)", async () => {
    let answer: (value: InstantResponse) => void = () => {};
    api.startInstant.mockImplementationOnce(() => new Promise<InstantResponse>((resolve) => { answer = resolve; }));
    renderToday();
    const ask = await send("TCP 핸드셰이크");
    const field = within(ask).getByRole("textbox", { name: "공부하고 싶은 것" });
    fireEvent.change(field, { target: { value: "UDP 는 왜 빠른가" } });
    await act(async () => {
      answer({ status: "needs_selection", resolution: { query: "q", method: "none", conceptIds: [], startingConceptId: "", path: [], scope: "chapter", chapterSize: 9 } });
    });
    expect(await within(ask).findByRole("status")).toHaveTextContent("TCP 핸드셰이크 · AI가 새 코스");
    expect(field).toHaveValue("UDP 는 왜 빠른가");
  });

  it("[새 코스]에서 떠나기 확인 창이 뜨고 머물면 버튼을 다시 누를 수 있다", async () => {
    instant = { status: "needs_selection", resolution: { query: "q", method: "none", conceptIds: [], startingConceptId: "", path: [], scope: "chapter", chapterSize: 9 } };
    renderToday({ unsaved: true });
    const ask = await send("쿠버네티스 네트워킹");
    await within(ask).findByRole("status");
    const start = within(ask).getByRole("button", { name: "새 코스" });
    fireEvent.click(start);
    const dialog = await screen.findByRole("alertdialog");
    const stay = within(dialog).getAllByRole("button").find((b) => b.textContent !== "나가기");
    fireEvent.click(stay!);
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
    expect(location).toBe("/");
    expect(within(ask).getByRole("button", { name: "새 코스" })).toBeEnabled();
  });

  it("넓은 주제에 개념이 여럿: 강의 한 편으로 바꾸면 [강의 시작]은 개념 고르기로", async () => {
    instant = {
      status: "needs_selection",
      resolution: { query: "q", method: "llm", conceptIds: ["net.tcp", "net.udp"], startingConceptId: "net.tcp", path: [path("net.tcp", "TCP 핸드셰이크")], scope: "chapter", chapterSize: 7 },
    };
    renderToday();
    const ask = await send("네트워크 전송 계층");
    expect(await within(ask).findByRole("status")).toHaveTextContent("AI가 새 코스(개념 약 7개)로 만들게요");
    fireEvent.click(within(ask).getByRole("button", { name: "강의 한 편으로 바꾸기" }));
    fireEvent.click(within(ask).getByRole("button", { name: "강의 시작" }));
    expect(within(ask).getByRole("button", { name: "출발점부터 시작" })).toBeInTheDocument();
    // 선택지로 바뀌어도 보낸 글은 첫 줄에 남는다(칸은 비어 있다).
    expect(within(ask).getByRole("status")).toHaveTextContent(/^네트워크 전송 계층 · /);
    expect(api.startInstant).toHaveBeenCalledTimes(1);
  });

  it("해석이 없으면 보낸 글 · 못 찾음 줄, [나중에 공부]는 보낸 글을 공부할 주제에 남긴다", async () => {
    instant = { status: "needs_selection" };
    renderToday();
    const ask = await send("양자 컴퓨팅");
    expect(await within(ask).findByRole("status")).toHaveTextContent(/^양자 컴퓨팅 · /);
    expect(within(ask).getByRole("textbox", { name: "공부하고 싶은 것" })).toHaveValue("");
    fireEvent.click(within(ask).getByRole("button", { name: "나중에 공부" }));
    await waitFor(() => expect(api.createStudyRequest).toHaveBeenCalled());
    expect(api.createStudyRequest).toHaveBeenCalledWith("양자 컴퓨팅");
  });
});

describe("오늘 — 복습 묶음 상태", () => {
  it("다 함", async () => {
    summary = { ...summary, today: { id: "r1", status: "finished", grader: "self", total: 15, done: 15 } };
    renderToday();
    expect(await screen.findByText("오늘 복습을 다 했어요")).toBeInTheDocument();
    expect(screen.getByText("· 15/15")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "오늘 더 하기" })).toBeInTheDocument();
  });

  it("쉬는 날", async () => {
    activity = { ...activity, restToday: true };
    renderToday();
    expect(await screen.findByText("오늘은 쉬는 날이에요")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "그래도 복습" })).toBeInTheDocument();
  });

  it("없음 — 행동 없음", async () => {
    today = { ...today, review: { ...today.review!, due: 0 }, unchecked: [], synthesis: { due: false } };
    activity = { ...activity, today: { ...activity.today, cardsDue: 0 } };
    renderToday();
    const process = await box("처리할 것");
    expect(await within(process).findByText("지금 볼 복습은 없어요")).toBeInTheDocument();
    expect(within(process).queryByRole("button")).toBeNull();
  });

  it("중간에 나감", async () => {
    summary = { ...summary, today: { id: "r1", status: "active", grader: "self", total: 15, done: 6 } };
    renderToday();
    expect(await screen.findByText("· 9개 남음")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "이어서 복습" })).toBeInTheDocument();
  });

  it("불러오기 실패면 상자 자리에 오류(숨기지 않음)", async () => {
    // 4xx 는 다시 시도하지 않는다(shouldRetry) — 바로 실패 상태.
    const { PunisherApiError } = await import("@/src/shared/api/punisher");
    api.getToday.mockRejectedValueOnce(new PunisherApiError(400, "BAD", "boom"));
    renderToday();
    const process = await box("처리할 것");
    expect(await within(process).findByRole("alert")).toBeInTheDocument();
  });
});

describe("오늘 — 토스트 되돌리기", () => {
  it("이어보기 ⋯ 빼기 → '이어보기에서 뺐어요 [되돌리기]'", async () => {
    renderToday();
    fireEvent.click(await screen.findByRole("button", { name: /^읽다 만 다른 강의/ }));
    const menu = await openMenu("HTTP 캐시 동작");
    fireEvent.click(within(menu).getByRole("menuitem", { name: "이어보기에서 빼기" }));
    await waitFor(() => expect(api.dismissLecture).toHaveBeenCalledWith("l12"));
    expect(await screen.findByText("이어보기에서 뺐어요")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "되돌리기" }));
    await waitFor(() => expect(api.restoreLecture).toHaveBeenCalledWith("l12"));
  });
});
