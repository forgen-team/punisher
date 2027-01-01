import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { punisherApi, punisherKeys, punisherQueryDefaults } from "@/src/shared/api/punisher";
import { invalidateLearningState } from "./concepts";

/** 코스 목록(내가 만든 코스 먼저). 강의를 읽고 돌아오면 진도가 맞아야 해서 화면을 열 때마다 새로 받는다. */
export function useCourses() {
  return useQuery({ queryKey: punisherKeys.courses(), queryFn: () => punisherApi.listCourses(), ...punisherQueryDefaults, refetchOnMount: "always" });
}

/** 코스 하나의 강의 목차. */
export function useCourse(id: string) {
  return useQuery({
    queryKey: punisherKeys.course(id),
    queryFn: () => punisherApi.getCourse(id),
    enabled: Boolean(id),
    ...punisherQueryDefaults,
    refetchOnMount: "always",
  });
}

/** '지금 이 코스로 바꾸기' — 오늘 추천과 다음 강의도 그 코스로 바뀐다. */
export function useSelectCourse() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (courseId: string) => punisherApi.selectCourse(courseId),
    onSuccess: () => invalidateLearningState(queryClient),
  });
}
