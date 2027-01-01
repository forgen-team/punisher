package curriculum

import (
	"fmt"
	"io/fs"
)

// AuthoredOrder is each concept's position in its seed file: the order the
// curriculum author teaches in, used to break ties inside a course.
func AuthoredOrder(fsys fs.FS) (map[string]int, error) {
	names, err := fs.Glob(fsys, "*.yaml")
	if err != nil {
		return nil, fmt.Errorf("list curriculum files: %w", err)
	}
	out := map[string]int{}
	for _, name := range names {
		file, err := decodeFile(fsys, name)
		if err != nil {
			return nil, err
		}
		for i, c := range file.Concepts {
			out[c.ID] = i
		}
	}
	return out, nil
}

// areaOutcomes: what the learner can do after finishing an area's course.
var areaOutcomes = map[string][2]string{
	AreaFoundations:         {"작은 웹 프로그램이 어떻게 돌아가는지 읽고 오류의 실마리를 찾을 수 있어요", "Read how a small web program works and find clues in its errors"},
	"data-structures":       {"데이터 양과 쓰임에 맞는 자료구조를 고르고 그 비용을 설명할 수 있어요", "Choose data structures that fit the data and explain their cost"},
	"computer-architecture": {"코드가 하드웨어에서 느려지는 이유를 짚고 측정으로 확인할 수 있어요", "Explain why code is slow on real hardware and confirm it by measuring"},
	"os":                    {"느려지거나 죽는 서버의 원인을 지표와 로그로 좁힐 수 있어요", "Use metrics and logs to narrow down why a server slows or dies"},
	"network-web":           {"요청이 어디에서 막히고 느려지는지 단계별로 진단할 수 있어요", "Diagnose step by step where a request fails or slows down"},
	"database":              {"느린 쿼리와 동시성 문제를 진단하고 스키마를 안전하게 바꿀 수 있어요", "Diagnose slow queries and concurrency bugs and change schemas safely"},
	"distributed":           {"일부가 실패해도 데이터가 어긋나지 않는 구조를 설계할 수 있어요", "Design systems whose data stays correct when parts fail"},
	"infra-ops":             {"서비스를 안전하게 배포하고 장애를 관측해 복구할 수 있어요", "Deploy services safely, observe failures and recover from them"},
	"security-design":       {"위협을 먼저 찾아 막고 바꾸기 쉬운 경계를 설계할 수 있어요", "Find and block threats early and design boundaries that are easy to change"},
	"ai-llm":                {"LLM의 원리를 알고 검색·도구를 붙인 기능을 평가하며 운영할 수 있어요", "Understand how LLMs work and build, evaluate and run features with retrieval and tools"},
}

// AreaOutcomeIn is the outcome line of an area's course in the locale.
func AreaOutcomeIn(area, locale string) string {
	if locale == "en" {
		return areaOutcomes[area][1]
	}
	return areaOutcomes[area][0]
}
