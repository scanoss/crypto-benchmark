package agentrun

import (
	"fmt"
	"slices"

	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// Filter narrows a plan; an empty list keeps everything.
type Filter struct {
	Tracks, Entries, Questions, Arms []string
	Repetitions                      int // 0: the protocol's
}

type Plan []suitee.RunKey

func keep(list []string, id string) bool { return len(list) == 0 || slices.Contains(list, id) }

// BuildPlan lists the runs of the chosen tracks, entries, questions, arms and
// repetitions. Within a repetition an entry's questions run one after the
// other and the arms rotate by the repetition index, so that no arm is always
// first when a time-dependent condition (a rate limit, a cold cache) matters.
func BuildPlan(p suitee.Protocol, f Filter) (Plan, error) {
	for _, c := range []struct {
		kind string
		ids  []string
		ok   func(string) bool
	}{
		{"track", f.Tracks, func(id string) bool { _, ok := p.Track(id); return ok }},
		{"question", f.Questions, func(id string) bool { _, ok := p.Question(id); return ok }},
		{"arm", f.Arms, func(id string) bool { _, ok := p.Arm(id); return ok }},
		{"entry", f.Entries, func(id string) bool {
			for _, t := range p.Tracks {
				if slices.Contains(t.Entries, id) {
					return true
				}
			}
			return false
		}},
	} {
		for _, id := range c.ids {
			if !c.ok(id) {
				return nil, fmt.Errorf("unknown %s %q", c.kind, id)
			}
		}
	}
	reps := f.Repetitions
	if reps == 0 {
		reps = p.Repetitions
	}
	var arms []suitee.Arm
	for _, a := range p.Arms {
		if keep(f.Arms, a.ID) {
			arms = append(arms, a)
		}
	}
	var plan Plan
	for _, t := range p.Tracks {
		if !keep(f.Tracks, t.ID) {
			continue
		}
		for rep := 1; rep <= reps; rep++ {
			for _, entry := range t.Entries {
				if !keep(f.Entries, entry) {
					continue
				}
				for _, q := range t.Questions {
					if !keep(f.Questions, q) {
						continue
					}
					for i := range arms {
						a := arms[(i+rep-1)%len(arms)]
						plan = append(plan, suitee.RunKey{Track: t.ID, Entry: entry, Question: q, Arm: a.ID, Repetition: rep})
					}
				}
			}
		}
	}
	if len(plan) == 0 {
		return nil, fmt.Errorf("the filters select no run")
	}
	return plan, nil
}
