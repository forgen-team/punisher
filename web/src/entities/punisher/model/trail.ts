import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { punisherApi, punisherKeys, punisherQueryDefaults } from "@/src/shared/api/punisher";
import { invalidateLearningState } from "./concepts";

/** 앱을 닫기 전에 파고들던 길(없으면 null). */
export function useCurrentTrail() {
  return useQuery({ queryKey: punisherKeys.trail(), queryFn: () => punisherApi.getTrail(), ...punisherQueryDefaults, refetchOnMount: "always" });
}

/** 파고든 길의 한 강의로 돌아간다 — 한 단계든 처음까지든. */
export function useReturnTo() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ from, to }: { from: string; to: string }) => punisherApi.returnTo(from, to),
    // 새로 읽기를 기다리지 않는다 — 기다리면 그만큼 늦게 돌아간다.
    onSuccess: () => { void invalidateLearningState(queryClient); },
  });
}

/** 코스별 기록. */
export function useCourseHistory() {
  return useQuery({ queryKey: punisherKeys.courseHistory(), queryFn: () => punisherApi.listCourseHistory(), ...punisherQueryDefaults, refetchOnMount: "always" });
}

/** 강의 하나를 어떻게 공부했는지. */
export function useConceptRecord(conceptId: string) {
  return useQuery({
    queryKey: punisherKeys.conceptRecord(conceptId),
    queryFn: () => punisherApi.getConceptRecord(conceptId),
    enabled: Boolean(conceptId),
    ...punisherQueryDefaults,
    refetchOnMount: "always",
  });
}

/** 실무 과제에 해 본 내용을 적고 완료로 표시한다. */
export function useSaveCourseTask(courseId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ key, note, done }: { key: string; note: string; done: boolean }) => punisherApi.saveCourseTask(courseId, key, { note, done }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: punisherKeys.course(courseId) }),
  });
}
