import { defineMessages } from "@/src/shared/i18n";
import { unit } from "@/src/shared/i18n/format";

export const messages = defineMessages({
  ko: {
    title: "파고든 길",
    levels: (n: number) => `${n}단계`,
    here: "지금 여기",
    back: "돌아가기",
    backTo: (name: string) => `${name}, 읽던 곳으로 돌아가기`,
    hidden: (n: number) => `사이의 강의 ${unit(n, "item")} 보기`,
    place: (course: string, n: number) => `${course} ${n}강`,
    oneUp: (name: string) => `${name}, 한 단계 돌아가기`,
    toStart: (name: string) => `처음 강의 ${name}, 읽던 곳으로`,
    only: (name: string) => `${name}, 읽던 곳으로`,
    returned: (n: number, names: string) => `강의 ${n}편을 보고 왔어요 · ${names}`,
    failed: "돌아가지 못했어요",
    resumeTitle: "파고들던 길",
    resume: "여기서 이어서 듣기",
  },
  en: {
    title: "Your trail",
    levels: (n: number) => (n === 1 ? "1 level" : `${n} levels`),
    here: "You are here",
    back: "Go back",
    backTo: (name: string) => `Back to where you left ${name}`,
    hidden: (n: number) => (n === 1 ? "Show 1 lecture in between" : `Show ${n} lectures in between`),
    place: (course: string, n: number) => `${course}, lecture ${n}`,
    oneUp: (name: string) => `One step back: ${name}`,
    toStart: (name: string) => `Back to the first lecture: ${name}`,
    only: (name: string) => `Back to ${name}`,
    returned: (n: number, names: string) => (n === 1 ? `Back from 1 lecture · ${names}` : `Back from ${n} lectures · ${names}`),
    failed: "Couldn't go back",
    resumeTitle: "Where you were digging",
    resume: "Continue from here",
  },
});
