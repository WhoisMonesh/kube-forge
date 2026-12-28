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
}

type Store struct {
	mu       sync.Mutex
	path     string
	attempts []Attempt
}

func Open(path string) (*Store, error) {
	s := &Store{path: path}
	if path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(raw, &s.attempts)
		}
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

func (s *Store) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attempts = nil
	return s.saveLocked()
}
