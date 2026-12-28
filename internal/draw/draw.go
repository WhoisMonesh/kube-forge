package draw

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"

	"kube-forge/internal/bank"
)

var seedPattern = regexp.MustCompile(`^[0-9a-f]{6}$`)

// MintSeed generates a 6-character lowercase hex seed.
func MintSeed() (string, error) {
	var b [3]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func ValidateSeed(seed string) error {
	if !seedPattern.MatchString(seed) {
		return fmt.Errorf("seed %q must be 6 lowercase hex characters", seed)
	}
	return nil
}

// rng is a deterministic SHA-256 counter stream so Go toolchain upgrades never alter draws.
type rng struct {
	key     [32]byte
	counter uint64
}

func newRNG(seed string) *rng {
	return &rng{key: sha256.Sum256([]byte("kube-forge-draw:" + seed))}
}

func (r *rng) uint64() uint64 {
	var buf [40]byte
	copy(buf[:32], r.key[:])
	binary.BigEndian.PutUint64(buf[32:], r.counter)
	r.counter++
	sum := sha256.Sum256(buf[:])
	return binary.BigEndian.Uint64(sum[:8])
}

func (r *rng) shuffle(items []bank.Question) {
	for i := len(items) - 1; i > 0; i-- {
		j := int(r.uint64() % uint64(i+1))
		items[i], items[j] = items[j], items[i]
	}
}

type Options struct {
	Seed         string
	DomainFilter []string
	// WeakBoost maps domain -> extra relative weight (e.g. from attempt history).
	WeakBoost map[string]float64
}

type Result struct {
	Seed        string
	PoolDigest  string
	QuestionIDs []string
	Params      map[string]map[string]string
}

// Draw performs a deterministic stratified draw respecting domainWeights (plus optional weak-domain boost).
func Draw(b *bank.Bank, opts Options) (Result, error) {
	seed := opts.Seed
	if seed == "" {
		var err error
		seed, err = MintSeed()
		if err != nil {
			return Result{}, err
		}
	} else if err := ValidateSeed(seed); err != nil {
		return Result{}, err
	}

	filter := make(map[string]bool, len(opts.DomainFilter))
	for _, d := range opts.DomainFilter {
		filter[d] = true
	}

	byDomain := map[string][]bank.Question{}
	domainOrder := []string{}
	for _, q := range b.Questions {
		if len(filter) > 0 && !filter[q.Domain] {
			continue
		}
		if _, exists := byDomain[q.Domain]; !exists {
			domainOrder = append(domainOrder, q.Domain)
		}
		byDomain[q.Domain] = append(byDomain[q.Domain], q)
	}
	if len(domainOrder) == 0 {
		return Result{}, errors.New("draw: no questions match the selected domains")
	}
	sort.Strings(domainOrder)

	totalAvail := 0
	for _, d := range domainOrder {
		totalAvail += len(byDomain[d])
	}
	target := b.ExamLength
	if target <= 0 || target > totalAvail || len(filter) > 0 && target > totalAvail {
		target = totalAvail
	}

	r := newRNG(seed)
	for _, d := range domainOrder {
		r.shuffle(byDomain[d])
	}

	// Compute quotas using largest-remainder rounding.
	weights := make([]float64, len(domainOrder))
	sumW := 0.0
	for i, d := range domainOrder {
		w := float64(b.DomainWeights[d])
		if w <= 0 {
			w = float64(len(byDomain[d]))
		}
		if boost := opts.WeakBoost[d]; boost > 0 {
			w *= (1.0 + boost)
		}
		weights[i] = w
		sumW += w
	}

	quotas := make([]int, len(domainOrder))
	type remEntry struct {
		idx  int
		frac float64
	}
	rems := make([]remEntry, len(domainOrder))
	assigned := 0
	for i, d := range domainOrder {
		exact := (weights[i] / sumW) * float64(target)
		q := int(math.Floor(exact))
		if q > len(byDomain[d]) {
			q = len(byDomain[d])
		}
		quotas[i] = q
		assigned += q
		rems[i] = remEntry{idx: i, frac: exact - math.Floor(exact)}
	}
	sort.Slice(rems, func(i, j int) bool {
		if rems[i].frac == rems[j].frac {
			return rems[i].idx < rems[j].idx
		}
		return rems[i].frac > rems[j].frac
	})
	for assigned < target {
		progressed := false
		for _, re := range rems {
			if assigned >= target {
				break
			}
			d := domainOrder[re.idx]
			if quotas[re.idx] < len(byDomain[d]) {
				quotas[re.idx]++
				assigned++
				progressed = true
			}
		}
		if !progressed {
			break
		}
	}

	var picked []bank.Question
	for i, d := range domainOrder {
		picked = append(picked, byDomain[d][:quotas[i]]...)
	}
	r.shuffle(picked)

	ids := make([]string, len(picked))
	params := make(map[string]map[string]string, len(picked))
	for i, q := range picked {
		ids[i] = q.ID
		params[q.ID] = bank.ResolveParams(seed, q)
	}
	return Result{
		Seed:        seed,
		PoolDigest:  b.PoolDigest(),
		QuestionIDs: ids,
		Params:      params,
	}, nil
}
