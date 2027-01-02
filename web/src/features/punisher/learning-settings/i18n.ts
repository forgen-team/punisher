import type { LabOS } from "@/src/shared/api/punisher";
import { defineMessages } from "@/src/shared/i18n";
import { unit } from "@/src/shared/i18n/format";

export const messages = defineMessages({
  ko: {
    readerLevel: "설명 수준",
    readerLevelHint: "새로 만드는 강의·설명을 얼마나 풀어 쓸지 정해요. 가르치는 내용은 같아요. 이미 만든 강의는 바뀌지 않아요.",
    readerLevelUnset: "아직 고르지 않음",
    exampleLanguage: "예시 코드 언어",
    exampleLanguageHint: "강의·질문 답변·'이 부분 설명'의 코드 예시를 이 언어로 써요. 셸 명령·SQL·설정 파일은 원래 형식 그대로예요. 이미 만든 강의는 바뀌지 않아요.",
    dailyMinutes: "하루 학습량",
    dailyMinutesHint: "남은 강의가 이 속도로 2주 치보다 적어지면 오늘 화면에서 '다음 코스 고르기'를 띄워요.",
    dailyOption: (m: number) => `하루 ${unit(m, "minute")}`,
    labOs: "실습 환경",
    pretest: "강의 전 예측 질문",
    saved: "저장했어요",
    // 복습
    masteryTarget: "숙달 기준",
    masteryOption: (level: number, label: string) => `레벨 ${level} · ${label}`,
    reviewIntervals: "복습 간격(일)",
    reviewMinutes: "하루 복습 시간",
    minutes: (m: number) => unit(m, "minute"),
    adaptiveIntervals: "복습 간격 자동 조절",
    reviewGrader: "복습 채점 방식",
    // 구역 이름(복습은 학습 설정의 복습 항목과 복습·기억 항목을 한 구역으로 합친 이름)
    sectionReview: "복습",
    deviceHint: "이 기기에만 적용돼요.",
    aboutVersion: "버전",
    aboutDataDir: "데이터 위치",
    // 간격 검증
    intervalsCount: (max: number) => `간격은 1~${unit(max, "item")}로 적어 주세요.`,
    intervalsInteger: "간격은 1 이상의 정수(일)로 적어 주세요.",
    intervalsIncreasing: "간격은 점점 커져야 해요.",
  },
  en: {
    readerLevel: "Explanation level",
    readerLevelHint: "How much new lectures and explanations spell things out. What they teach stays the same. Existing lectures don't change.",
    readerLevelUnset: "Not chosen yet",
    exampleLanguage: "Example code language",
    exampleLanguageHint: "Code examples in lectures, question answers, and 'Explain this' use this language. Shell commands, SQL, and config files keep their own format. Existing lectures don't change.",
    dailyMinutes: "Daily study time",
    dailyMinutesHint: "When remaining lectures drop below two weeks at this pace, Today suggests picking the next course.",
    dailyOption: (m: number) => `${m} min a day`,
    labOs: "Lab environment",
    pretest: "Prediction questions before lectures",
    saved: "Saved",
    masteryTarget: "Mastery target",
    masteryOption: (level: number, label: string) => `Level ${level} · ${label}`,
    reviewIntervals: "Review intervals (days)",
    reviewMinutes: "Daily review time",
    minutes: (m: number) => `${m} min`,
    adaptiveIntervals: "Adjust review intervals automatically",
    reviewGrader: "Review grading",
    sectionReview: "Review",
    deviceHint: "Applies to this device only.",
    aboutVersion: "Version",
    aboutDataDir: "Data folder",
    intervalsCount: (max: number) => `Enter 1 to ${max} intervals.`,
    intervalsInteger: "Intervals must be whole numbers of days, 1 or more.",
    intervalsIncreasing: "Each interval must be longer than the last.",
  },
});

export const LAB_OS_LABELS = defineMessages<Record<LabOS, string>>({
  ko: { macos: "macOS", linux: "Linux", none: "쓰지 않음" },
  en: { macos: "macOS", linux: "Linux", none: "None" },
});

/** 언어 선택 — 어느 언어로 보고 있어도 찾을 수 있게 라벨·선택지는 두 언어에서 같다. */
export const LANGUAGE_LABEL = "언어 / Language";

/** 언어 이름은 그 언어로(어느 화면 언어에서도 같다). */
export const LOCALE_NAMES = { ko: "한국어", en: "English" } as const;

/** 설정 > 복습 · 읽기 구역의 W5a 칸(ReviewSettingsFields · ReadingSettingsFields). */
export const studyMessages = defineMessages({
  ko: {
    memoryModel: "복습 간격 방식",
    memoryModelHint: "기억 모델은 답할 때마다 목표별로 잊히는 속도를 배워 간격을 정해요. 기록이 적을 때는 상자 간격과 섞어요.",
    modelFsrs: "기억 모델(FSRS)",
    modelLadder: "상자 간격만",
    retention: "목표 유지율",
    retentionHint: "복습할 때 기억하고 있을 확률. 높이면 복습이 잦아지고, 낮추면 줄어요.",
    retentionOption: (p: number) => `${p}%${p === 90 ? " (기본)" : ""}`,
    restDays: "쉬는 요일",
    restDaysHint: "쉬는 날에는 오늘 목표를 띄우지 않고 알림도 보내지 않아요. 복습은 그대로 기다려요.",
    weekday: (d: number) => ["일", "월", "화", "수", "목", "금", "토"][d] ?? "",
    reminder: "복습 알림",
    reminderHint: "복습할 것이 있으면 이 시각에 하루 한 번 맥 알림을 보내요(앱이 켜져 있을 때).",
    reminderOff: "끔",
    reminderAt: (h: number) => `${h}시`,
    reminderWitems: "Witems 에서는 알림 대신 '강의' 탭의 숫자로 알려요.",
    fontSize: "강의 글자 크기",
    fontSm: "작게",
    fontMd: "보통",
    fontLg: "크게",
    lineWidth: "줄 폭",
    widthNarrow: "좁게",
    widthNormal: "보통",
    widthWide: "넓게",
    shortcuts: "복습 단축키",
    shortcutsHint: "Space 답 보기 · 1·2·3 채점 · ⌘/Ctrl+K 검색",
  },
  en: {
    memoryModel: "Review intervals",
    memoryModelHint: "The memory model learns how fast each objective fades from your answers. With little history it blends in the box intervals.",
    modelFsrs: "Memory model (FSRS)",
    modelLadder: "Box intervals only",
    retention: "Target retention",
    retentionHint: "How likely you still remember at review time. Higher means more frequent reviews.",
    retentionOption: (p: number) => `${p}%${p === 90 ? " (default)" : ""}`,
    restDays: "Rest days",
    restDaysHint: "On rest days there is no daily goal and no reminder. Reviews simply wait.",
    weekday: (d: number) => ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"][d] ?? "",
    reminder: "Review reminder",
    reminderHint: "Once a day at this hour, a Mac notification when something is due (while the app runs).",
    reminderOff: "Off",
    reminderAt: (h: number) => `${h}:00`,
    reminderWitems: "Inside Witems the count on the Lectures tab tells you instead.",
    fontSize: "Lecture text size",
    fontSm: "Small",
    fontMd: "Normal",
    fontLg: "Large",
    lineWidth: "Line width",
    widthNarrow: "Narrow",
    widthNormal: "Normal",
    widthWide: "Wide",
    shortcuts: "Review shortcuts",
    shortcutsHint: "Space show · 1·2·3 grade · ⌘/Ctrl+K search",
  },
});
