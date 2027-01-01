package curriculum

import (
	"testing"

	seed "github.com/forgen-team/punisher/curriculum"
)

func TestTasksMatchAcrossLocales(t *testing.T) {
	tasks, err := LoadTasks(seed.Tasks)
	if err != nil {
		t.Fatal(err)
	}
	for _, area := range Areas {
		ko, en := tasks["ko"][area], tasks["en"][area]
		if len(ko) == 0 || len(ko) != len(en) {
			t.Errorf("%s: %d Korean tasks, %d English", area, len(ko), len(en))
			continue
		}
		for i := range ko {
			if ko[i].Key != en[i].Key || ko[i].Depth != en[i].Depth || len(ko[i].Steps) != len(en[i].Steps) || len(ko[i].Done) != len(en[i].Done) {
				t.Errorf("%s/%s: the English task differs", area, ko[i].Key)
			}
		}
	}
}
