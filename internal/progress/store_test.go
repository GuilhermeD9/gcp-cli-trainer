package progress

import (
	"path/filepath"
	"testing"
	"time"

	"gcp-cli-trainer/internal/challenge"
)

func TestStorePersistenceAndSmartQueue(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "progress.json")

	st, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

	c1, _ := challenge.FindByID("cfg-01")
	c2, _ := challenge.FindByID("iam-01")
	c3, _ := challenge.FindByID("gce-01")
	c4, _ := challenge.FindByID("gke-01")

	// c1: mastered (2 clean solves)
	st.RecordCorrect(c1.ID, true, now.Add(-2*time.Hour))
	st.RecordCorrect(c1.ID, true, now.Add(-1*time.Hour))

	// c2: struggling (2 wrong attempts)
	st.RecordWrong(c2.ID, now.Add(-10*time.Minute))
	st.RecordWrong(c2.ID, now.Add(-5*time.Minute))

	// c3: due review (solved once 6 hours ago, 4h interval elapsed)
	st.RecordCorrect(c3.ID, true, now.Add(-6*time.Hour))

	// c4: never practiced

	if err := st.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	reloaded, err := Load(path)
	if err != nil {
		t.Fatalf("Reload failed: %v", err)
	}

	queue := reloaded.SmartQueue([]challenge.Challenge{c1, c2, c3, c4}, now)
	wantOrder := []string{c2.ID, c3.ID, c4.ID, c1.ID}
	for i, want := range wantOrder {
		if queue[i].ID != want {
			t.Fatalf("position %d: got %s, want %s (full order: %s, %s, %s, %s)",
				i, queue[i].ID, want, queue[0].ID, queue[1].ID, queue[2].ID, queue[3].ID)
		}
	}

	sum := reloaded.Summarize([]challenge.Challenge{c1, c2, c3, c4}, now)
	if sum.Mastered != 1 || sum.Practiced != 3 || sum.Due != 2 {
		t.Errorf("unexpected summary: %+v", sum)
	}
}
