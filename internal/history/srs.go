package history

import (
	"sort"
	"time"
)

// SRS intervals (days) progressing chronologically with consecutive successful reviews.
var srsIntervalsDays = []int{1, 3, 7, 14, 30}

type SRSItem struct {
	BankID       string    `json:"bankId"`
	QuestionID   string    `json:"questionId"`
	Streak       int       `json:"streak"`
	IntervalDays int       `json:"intervalDays"`
	LastSeenAt   time.Time `json:"lastSeenAt"`
	DueAt        time.Time `json:"dueAt"`
	DueNow       bool      `json:"dueNow"`
}

// ComputeDueSRS computes chronological streak-based spaced repetition items (1d -> 3d -> 7d -> 14d -> 30d)
// from attempt history and recorded failedIds.
func (s *Store) ComputeDueSRS(now time.Time) []SRSItem {
	s.mu.Lock()
	attempts := make([]Attempt, len(s.attempts))
	copy(attempts, s.attempts)
	s.mu.Unlock()

	if len(attempts) == 0 {
		return []SRSItem{}
	}
	sort.Slice(attempts, func(i, j int) bool { return attempts[i].Date.Before(attempts[j].Date) })

	type state struct {
		bankID   string
		qid      string
		streak   int
		lastSeen time.Time
		failed   bool
	}
	// Track every failed question chronologically; if a later passing attempt in the same bank
	// omits that question from failedIds, advance its streak by 1 interval step.
	states := map[string]*state{}
	for _, a := range attempts {
		failedSet := map[string]bool{}
		for _, fid := range a.FailedIDs {
			failedSet[fid] = true
			key := a.BankID + ":" + fid
			st, ok := states[key]
			if !ok {
				st = &state{bankID: a.BankID, qid: fid}
				states[key] = st
			}
			st.streak = 0
			st.lastSeen = a.Date
			st.failed = true
		}
		for key, st := range states {
			if st.bankID != a.BankID || failedSet[st.qid] {
				continue
			}
			if a.Passed && a.Date.After(st.lastSeen) {
				st.streak++
				st.lastSeen = a.Date
				st.failed = false
			}
			_ = key
		}
	}

	out := make([]SRSItem, 0, len(states))
	for _, st := range states {
		idx := st.streak
		if idx >= len(srsIntervalsDays) {
			idx = len(srsIntervalsDays) - 1
		}
		interval := srsIntervalsDays[idx]
		dueAt := st.lastSeen.Add(time.Duration(interval) * 24 * time.Hour)
		out = append(out, SRSItem{
			BankID:       st.bankID,
			QuestionID:   st.qid,
			Streak:       st.streak,
			IntervalDays: interval,
			LastSeenAt:   st.lastSeen,
			DueAt:        dueAt,
			DueNow:       !dueAt.After(now),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].DueNow != out[j].DueNow {
			return out[i].DueNow
		}
		return out[i].DueAt.Before(out[j].DueAt)
	})
	return out
}
