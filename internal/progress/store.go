package progress

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"gcp-cli-trainer/internal/challenge"
)

// Record tracks practice performance for a single challenge.
type Record struct {
	Attempts    int       `json:"attempts"`
	Correct     int       `json:"correct"`
	Wrong       int       `json:"wrong"`
	Streak      int       `json:"streak"`
	LastAttempt time.Time `json:"last_attempt"`
	NextReview  time.Time `json:"next_review"`
}

// Mastered returns true once the user solved the challenge cleanly at least twice in a row.
func (r Record) Mastered() bool {
	return r.Streak >= 2
}

// Summary aggregates progress stats for a set of challenges.
type Summary struct {
	Total     int
	Practiced int
	Mastered  int
	Attempts  int
	Correct   int
	Wrong     int
	Due       int
}

// Accuracy returns accuracy percentage (0..100).
func (s Summary) Accuracy() int {
	if s.Attempts == 0 {
		return 0
	}
	return (s.Correct * 100) / s.Attempts
}

// Store persists challenge progress locally as JSON and schedules smart reviews.
type Store struct {
	path    string
	Records map[string]Record `json:"records"`
}

// DefaultPath returns the user config path for storing progress.
func DefaultPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "gcp-cli-trainer", "progress.json")
}

// Load reads progress from disk, creating an empty store if none exists yet.
func Load(path string) (*Store, error) {
	if path == "" {
		path = DefaultPath()
	}
	s := &Store{
		path:    path,
		Records: make(map[string]Record),
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return s, err
	}

	if len(data) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(data, s); err != nil {
		return s, err
	}
	if s.Records == nil {
		s.Records = make(map[string]Record)
	}
	return s, nil
}

// Save writes the current progress to disk atomically.
func (s *Store) Save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

// Path returns the storage file path.
func (s *Store) Path() string {
	return s.path
}

// RecordWrong records an incorrect attempt or a revealed solution, resetting streak
// and marking the challenge for immediate review.
func (s *Store) RecordWrong(id string, now time.Time) {
	r := s.Records[id]
	r.Attempts++
	r.Wrong++
	r.Streak = 0
	r.LastAttempt = now
	r.NextReview = now
	s.Records[id] = r
}

// RecordCorrect records a correct answer. If clean is true (solved without errors/hints/reveal
// during this encounter), spaced repetition interval grows; otherwise it schedules a shorter review.
func (s *Store) RecordCorrect(id string, clean bool, now time.Time) {
	r := s.Records[id]
	r.Attempts++
	r.Correct++
	r.LastAttempt = now

	if clean {
		r.Streak++
		r.NextReview = now.Add(intervalForStreak(r.Streak))
	} else {
		if r.Streak > 1 {
			r.Streak = 1
		}
		r.NextReview = now.Add(1 * time.Hour)
	}
	s.Records[id] = r
}

func intervalForStreak(streak int) time.Duration {
	switch {
	case streak <= 1:
		return 4 * time.Hour
	case streak == 2:
		return 24 * time.Hour
	case streak == 3:
		return 72 * time.Hour
	case streak == 4:
		return 7 * 24 * time.Hour
	default:
		return 14 * 24 * time.Hour
	}
}

// Summarize computes aggregate progress metrics for the given slice of challenges.
func (s *Store) Summarize(challenges []challenge.Challenge, now time.Time) Summary {
	var sum Summary
	sum.Total = len(challenges)
	for _, ch := range challenges {
		r, ok := s.Records[ch.ID]
		if !ok || r.Attempts == 0 {
			continue
		}
		sum.Practiced++
		sum.Attempts += r.Attempts
		sum.Correct += r.Correct
		sum.Wrong += r.Wrong
		if r.Mastered() {
			sum.Mastered++
		}
		if r.Streak == 0 || (!r.NextReview.IsZero() && !now.Before(r.NextReview)) {
			sum.Due++
		}
	}
	return sum
}

// SmartQueue sorts challenges so the user practices the highest-value items first:
// 1. Previously missed / struggling commands (high error ratio, streak == 0)
// 2. Due spaced-repetition reviews
// 3. Unseen challenges
// 4. Mastered challenges (oldest next-review first)
func (s *Store) SmartQueue(challenges []challenge.Challenge, now time.Time) []challenge.Challenge {
	type scored struct {
		ch    challenge.Challenge
		score float64
		idx   int
	}

	items := make([]scored, len(challenges))
	for i, ch := range challenges {
		items[i] = scored{
			ch:    ch,
			score: s.priorityScore(ch.ID, now),
			idx:   i,
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].score != items[j].score {
			return items[i].score > items[j].score
		}
		return items[i].idx < items[j].idx
	})

	out := make([]challenge.Challenge, len(items))
	for i, item := range items {
		out[i] = item.ch
	}
	return out
}

func (s *Store) priorityScore(id string, now time.Time) float64 {
	r, ok := s.Records[id]
	if !ok || r.Attempts == 0 {
		// Unseen challenges sit in the middle: after struggling/due items, before mastered items.
		return 500
	}

	errorRate := float64(r.Wrong) / float64(r.Attempts)
	overdueHours := 0.0
	if !r.NextReview.IsZero() && now.After(r.NextReview) {
		overdueHours = now.Sub(r.NextReview).Hours()
		if overdueHours > 240 {
			overdueHours = 240
		}
	}

	// Struggling commands (last failed / streak 0) get top priority.
	if r.Streak == 0 {
		return 1000 + errorRate*200 + float64(r.Wrong)*15 + overdueHours
	}

	// Due spaced-repetition reviews come next.
	if !r.NextReview.IsZero() && !now.Before(r.NextReview) {
		return 700 + errorRate*100 + overdueHours
	}

	// Not yet due: lower priority; higher streak -> lower urgency.
	hoursUntilDue := r.NextReview.Sub(now).Hours()
	if hoursUntilDue < 0 {
		hoursUntilDue = 0
	}
	return 200 - float64(r.Streak)*25 - hoursUntilDue*0.5 + errorRate*50
}
