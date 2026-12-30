package history

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type DomainScore struct {
	Domain string `json:"domain"`
	Earned int    `json:"earned"`
	Total  int    `json:"total"`
}

type Attempt struct {
	ID              string        `json:"id"`
	BankID          string        `json:"bankId"`
	Certification   string        `json:"certification"`
	Mode            string        `json:"mode"`
	Seed            string        `json:"seed"`
	Date            time.Time     `json:"date"`
	ElapsedSeconds  int           `json:"elapsedSeconds"`
	Percent         int           `json:"percent"`
	PassingScore    int           `json:"passingScore"`
	Passed          bool          `json:"passed"`
	Domains         []DomainScore `json:"domains"`
	FailedIDs       []string      `json:"failedIds,omitempty"`
}

type Store struct {
	mu       sync.Mutex
	path     string
	attempts []Attempt
}

func Open(path string) (*Store, error) {
	s := &Store{path: path, attempts: []Attempt{}}
	if path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(raw, &s.attempts)
		}
	}
	if s.attempts == nil {
		s.attempts = []Attempt{}
	}
	return s, nil
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.attempts, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func newID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return "att-" + hex.EncodeToString(b[:])
}

func (s *Store) Record(a Attempt) (Attempt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a.ID == "" {
		a.ID = newID()
	}
	if a.Date.IsZero() {
		a.Date = time.Now().UTC()
	}
	s.attempts = append(s.attempts, a)
	if err := s.saveLocked(); err != nil {
		return Attempt{}, err
	}
	return a, nil
}

func (s *Store) List() []Attempt {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make([]Attempt, len(s.attempts))
	copy(cp, s.attempts)
	sort.Slice(cp, func(i, j int) bool { return cp[i].Date.After(cp[j].Date) })
	return cp
}

// WeakBoost returns extra draw weights (0..0.75) for domains where historical accuracy < 80%.
func (s *Store) WeakBoost(bankID string) map[string]float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	type agg struct{ earned, total int }
	by := map[string]agg{}
	for _, a := range s.attempts {
		if bankID != "" && a.BankID != bankID {
			continue
		}
		for _, d := range a.Domains {
			cur := by[d.Domain]
			cur.earned += d.Earned
			cur.total += d.Total
			by[d.Domain] = cur
		}
	}
	out := map[string]float64{}
	for dom, a := range by {
		if a.total == 0 {
			continue
		}
		acc := float64(a.earned) / float64(a.total)
		if acc < 0.8 {
			out[dom] = (0.8 - acc) // up to +80% boost
		}
	}
	return out
}

// MergeImport adds unseen attempts without deleting existing ones.
func (s *Store) MergeImport(incoming []Attempt) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	seen := map[string]bool{}
	for _, a := range s.attempts {
		seen[a.ID] = true
	}
	added := 0
	for _, a := range incoming {
		if a.ID == "" || seen[a.ID] {
			continue
		}
		seen[a.ID] = true
		s.attempts = append(s.attempts, a)
		added++
	}
	if added > 0 {
		if err := s.saveLocked(); err != nil {
			return 0, err
		}
	}
	return added, nil
}

type BankReadiness struct {
	BankID        string `json:"bankId"`
	Certification string `json:"certification"`
	Attempts      int    `json:"attempts"`
	PassedCount   int    `json:"passedCount"`
	BestPercent   int    `json:"bestPercent"`
	RecentAvg     int    `json:"recentAvg"`
	PassingScore  int    `json:"passingScore"`
	Ready         bool   `json:"ready"`
	TrendDelta    int    `json:"trendDelta"` // latest - previous attempt percent
}

type TrendPoint struct {
	ID            string    `json:"id"`
	BankID        string    `json:"bankId"`
	Certification string    `json:"certification"`
	Date          time.Time `json:"date"`
	Percent       int       `json:"percent"`
	Passed        bool      `json:"passed"`
}

type Analytics struct {
	TotalAttempts int             `json:"totalAttempts"`
	PassRate      int             `json:"passRate"`
	CurrentStreak int             `json:"currentStreak"`
	BestStreak    int             `json:"bestStreak"`
	Trend         []TrendPoint    `json:"trend"`
	ByBank        []BankReadiness `json:"byBank"`
	WeakestDomain string          `json:"weakestDomain,omitempty"`
	WeakestPct    int             `json:"weakestPct"`
	RecommendBank string          `json:"recommendBank,omitempty"`
}

// ComputeAnalytics calculates readiness scores, pass streaks, and score trends from full exam/training/mastery attempts.
// Micro-drill sprint attempts ("sprint") are excluded so partial 3-lab sprints do not unlock full-bank readiness or certificates.
func (s *Store) ComputeAnalytics(passingByBank map[string]int) Analytics {
	s.mu.Lock()
	defer s.mu.Unlock()

	an := Analytics{
		Trend:  []TrendPoint{},
		ByBank: []BankReadiness{},
	}
	sorted := make([]Attempt, 0, len(s.attempts))
	for _, a := range s.attempts {
		if a.Mode == "sprint" {
			continue
		}
		sorted = append(sorted, a)
	}
	an.TotalAttempts = len(sorted)
	if len(sorted) == 0 {
		return an
	}

	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Date.Before(sorted[j].Date) })

	passedTotal := 0
	curStreak, bestStreak := 0, 0
	type domAgg struct{ earned, total int }
	doms := map[string]domAgg{}
	byBank := map[string][]Attempt{}

	for _, a := range sorted {
		if a.Passed {
			passedTotal++
			curStreak++
			if curStreak > bestStreak {
				bestStreak = curStreak
			}
		} else {
			curStreak = 0
		}
		an.Trend = append(an.Trend, TrendPoint{
			ID:            a.ID,
			BankID:        a.BankID,
			Certification: a.Certification,
			Date:          a.Date,
			Percent:       a.Percent,
			Passed:        a.Passed,
		})
		byBank[a.BankID] = append(byBank[a.BankID], a)
		for _, d := range a.Domains {
			cur := doms[d.Domain]
			cur.earned += d.Earned
			cur.total += d.Total
			doms[d.Domain] = cur
		}
	}

	an.PassRate = passedTotal * 100 / len(sorted)
	an.CurrentStreak = curStreak
	an.BestStreak = bestStreak

	for bid, list := range byBank {
		passCount, best := 0, 0
		for _, a := range list {
			if a.Passed {
				passCount++
			}
			if a.Percent > best {
				best = a.Percent
			}
		}
		recent := list
		if len(recent) > 3 {
			recent = recent[len(recent)-3:]
		}
		sum := 0
		for _, a := range recent {
			sum += a.Percent
		}
		recentAvg := sum / len(recent)
		delta := 0
		if len(list) >= 2 {
			delta = list[len(list)-1].Percent - list[len(list)-2].Percent
		}
		passMark := passingByBank[bid]
		if passMark == 0 {
			passMark = list[len(list)-1].PassingScore
		}
		an.ByBank = append(an.ByBank, BankReadiness{
			BankID:        bid,
			Certification: list[len(list)-1].Certification,
			Attempts:      len(list),
			PassedCount:   passCount,
			BestPercent:   best,
			RecentAvg:     recentAvg,
			PassingScore:  passMark,
			Ready:         recentAvg >= passMark && passCount > 0,
			TrendDelta:    delta,
		})
	}
	sort.Slice(an.ByBank, func(i, j int) bool {
		if an.ByBank[i].RecentAvg != an.ByBank[j].RecentAvg {
			return an.ByBank[i].RecentAvg < an.ByBank[j].RecentAvg
		}
		return an.ByBank[i].BankID < an.ByBank[j].BankID
	})
	if len(an.ByBank) > 0 {
		an.RecommendBank = an.ByBank[0].BankID
	}

	worstPct := 101
	for dom, agg := range doms {
		if agg.total == 0 {
			continue
		}
		p := agg.earned * 100 / agg.total
		if p < worstPct {
			worstPct = p
			an.WeakestDomain = dom
			an.WeakestPct = p
		}
	}
	return an
}

func (s *Store) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attempts = []Attempt{}
	return s.saveLocked()
}
