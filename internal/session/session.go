package session

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

const (
	StateIdle    = "idle"
	StateRunning = "running"
	StateEnded   = "ended"

	ModeTraining = "training"
	ModeMastery  = "mastery"
	ModeExam     = "exam"
	ModeSprint   = "sprint"

	FocusGapCap = 90 * time.Second
)

func ValidMode(mode string) bool {
	return mode == ModeTraining || mode == ModeMastery || mode == ModeExam || mode == ModeSprint
}

func HelpAllowed(mode string) bool {
	return mode == ModeTraining || mode == ModeSprint
}

func GradesPerTask(mode string) bool {
	return mode == ModeTraining || mode == ModeSprint
}

// Recorded reports whether completed attempts in the given mode are saved to Progress history.
func Recorded(mode string) bool {
	return ValidMode(mode)
}

// Expired reports whether a timed running session has reached 0:00.
func (s State) Expired(now time.Time) bool {
	if s.Status != StateRunning || s.DurationSeconds <= 0 || s.StartedAt.IsZero() {
		return false
	}
	return now.Sub(s.StartedAt) >= time.Duration(s.DurationSeconds)*time.Second
}

// RemainingSeconds returns seconds left for a timed running session (-1 if untimed/not running).
func (s State) RemainingSeconds(now time.Time) int {
	if s.Status != StateRunning || s.DurationSeconds <= 0 || s.StartedAt.IsZero() {
		return -1
	}
	rem := s.DurationSeconds - int(now.Sub(s.StartedAt).Seconds())
	if rem < 0 {
		return 0
	}
	return rem
}

type State struct {
	Status          string                       `json:"state"`
	BankID          string                       `json:"bankId,omitempty"`
	Mode            string                       `json:"mode,omitempty"`
	Seed            string                       `json:"seed,omitempty"`
	RetryOfSeed     string                       `json:"retryOfSeed,omitempty"`
	PoolDigest      string                       `json:"poolDigest,omitempty"`
	DomainFilter    []string                     `json:"domainFilter,omitempty"`
	QuestionIDs     []string                     `json:"questionIds,omitempty"`
	Params          map[string]map[string]string `json:"params,omitempty"`
	Answers         map[string][]int             `json:"answers,omitempty"`
	StartedAt       time.Time                    `json:"startedAt,omitempty"`
	EndedAt         time.Time                    `json:"endedAt,omitempty"`
	DurationSeconds int                          `json:"durationSeconds"`
	TimeSpent       map[string]int               `json:"timeSpent,omitempty"`
	// Unpersisted live focus tracking (so downtime is never billed).
	lastFocusQ  string
	lastFocusAt time.Time
}

type Manager struct {
	mu      sync.Mutex
	path    string
	now     func() time.Time
	state   State
	results any
}

func NewManager(path string, now func() time.Time) (*Manager, error) {
	if now == nil {
		now = time.Now
	}
	m := &Manager{
		path: path,
		now:  now,
		state: State{
			Status:    StateIdle,
			Answers:   map[string][]int{},
			TimeSpent: map[string]int{},
			Params:    map[string]map[string]string{},
		},
	}
	if path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			var s State
			if json.Unmarshal(raw, &s) == nil && s.Status != "" {
				if s.Answers == nil {
					s.Answers = map[string][]int{}
				}
				if s.TimeSpent == nil {
					s.TimeSpent = map[string]int{}
				}
				if s.Params == nil {
					s.Params = map[string]map[string]string{}
				}
				m.state = s
			}
		}
	}
	return m, nil
}

func (m *Manager) saveLocked() error {
	if m.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(m.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m.state, "", "  ")
	if err != nil {
		return err
	}
	tmp := m.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, m.path)
}

func (m *Manager) Snapshot() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := m.state
	cp.QuestionIDs = slices.Clone(m.state.QuestionIDs)
	cp.DomainFilter = slices.Clone(m.state.DomainFilter)
	cp.Answers = make(map[string][]int, len(m.state.Answers))
	for k, v := range m.state.Answers {
		cp.Answers[k] = slices.Clone(v)
	}
	cp.TimeSpent = make(map[string]int, len(m.state.TimeSpent))
	for k, v := range m.state.TimeSpent {
		cp.TimeSpent[k] = v
	}
	cp.Params = make(map[string]map[string]string, len(m.state.Params))
	for qid, pm := range m.state.Params {
		nm := make(map[string]string, len(pm))
		for k, v := range pm {
			nm[k] = v
		}
		cp.Params[qid] = nm
	}
	return cp
}

func (m *Manager) Start(bankID, mode, seed, poolDigest string, domainFilter, qids []string, params map[string]map[string]string, dur time.Duration) (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state.Status == StateRunning {
		return State{}, errors.New("a session is already running")
	}
	if !ValidMode(mode) {
		return State{}, errors.New("invalid mode")
	}
	durSec := int(dur.Seconds())
	if mode == ModeTraining {
		durSec = 0
	}
	m.state = State{
		Status:          StateRunning,
		BankID:          bankID,
		Mode:            mode,
		Seed:            seed,
		PoolDigest:      poolDigest,
		DomainFilter:    slices.Clone(domainFilter),
		QuestionIDs:     slices.Clone(qids),
		Params:          params,
		Answers:         map[string][]int{},
		StartedAt:       m.now().UTC(),
		DurationSeconds: durSec,
		TimeSpent:       map[string]int{},
	}
	m.results = nil
	if err := m.saveLocked(); err != nil {
		return State{}, err
	}
	return m.state, nil
}

// SetRetryOfSeed records the previous attempt seed when running a retry-failed session.
func (m *Manager) SetRetryOfSeed(prevSeed string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state.RetryOfSeed = prevSeed
	return m.saveLocked()
}

func (m *Manager) SetAnswer(qid string, selected []int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state.Status != StateRunning {
		return errors.New("no session running")
	}
	if m.state.Expired(m.now()) {
		return errors.New("session time has expired")
	}
	if !slices.Contains(m.state.QuestionIDs, qid) {
		return errors.New("question not in active attempt")
	}
	if len(selected) == 0 {
		delete(m.state.Answers, qid)
	} else {
		cp := slices.Clone(selected)
		slices.Sort(cp)
		m.state.Answers[qid] = cp
	}
	return m.saveLocked()
}

func (m *Manager) Focus(qid string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state.Status != StateRunning {
		return errors.New("no session running")
	}
	if m.state.Expired(m.now()) {
		return errors.New("session time has expired")
	}
	if !slices.Contains(m.state.QuestionIDs, qid) {
		return errors.New("question not in active attempt")
	}
	now := m.now()
	if m.state.lastFocusQ != "" && !m.state.lastFocusAt.IsZero() {
		gap := now.Sub(m.state.lastFocusAt)
		if gap > FocusGapCap {
			gap = FocusGapCap
		}
		if gap > 0 {
			m.state.TimeSpent[m.state.lastFocusQ] += int(gap.Seconds())
		}
	}
	m.state.lastFocusQ = qid
	m.state.lastFocusAt = now
	return m.saveLocked()
}

func (m *Manager) End() (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state.Status != StateRunning {
		return State{}, errors.New("no session running")
	}
	now := m.now()
	if m.state.lastFocusQ != "" && !m.state.lastFocusAt.IsZero() {
		gap := now.Sub(m.state.lastFocusAt)
		if gap > FocusGapCap {
			gap = FocusGapCap
		}
		if gap > 0 {
			m.state.TimeSpent[m.state.lastFocusQ] += int(gap.Seconds())
		}
	}
	m.state.lastFocusQ = ""
	m.state.lastFocusAt = time.Time{}
	m.state.Status = StateEnded
	m.state.EndedAt = now.UTC()
	if err := m.saveLocked(); err != nil {
		return State{}, err
	}
	return m.state, nil
}

func (m *Manager) SetResults(r any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.results = r
}

func (m *Manager) Results() any {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.results
}

func (m *Manager) Reset() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state = State{
		Status:    StateIdle,
		Answers:   map[string][]int{},
		TimeSpent: map[string]int{},
		Params:    map[string]map[string]string{},
	}
	m.results = nil
	return m.saveLocked()
}
