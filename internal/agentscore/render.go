package agentscore

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// ReportInput is everything score.md is generated from.
type ReportInput struct {
	RunSet    RunSet
	Results   []RunResult
	Protocol  suitee.Protocol
	Manifest  corpus.Manifest
	Items     []ItemRow
	Scans     map[string]float64 // entry -> seconds of the inventory scan
	Agreement []AgreementStat
	Judge     *JudgeMeta
}

// summary is what the report says about one group of runs (an arm over a
// question, a track or the whole run set).
type summary struct {
	Runs                                    int
	Found, Expected                         int
	NearFound                               int
	FilesFound, FilesExpected               int
	Supported, Unsupported, SupportedIndir  int
	VerdictCorrect, VerdictScored, VerdictL int

	Recall, Precision, FilesRecall Dist
	RunsWithoutClaims              int
	Cost, Seconds, SecondsScan     Dist
	ToolCalls, Tokens              Dist
	ClaimsPerRun, Span             Dist
	Duplicates, Ignored, Pending   int
}

func (s summary) pooledRecall() Ratio    { return Ratio{s.Found, s.Expected} }
func (s summary) pooledNear() Ratio      { return Ratio{s.NearFound, s.Expected} }
func (s summary) pooledFiles() Ratio     { return Ratio{s.FilesFound, s.FilesExpected} }
func (s summary) pooledPrecision() Ratio { return Ratio{s.Supported, s.Supported + s.Unsupported} }
func (s summary) strictPrecision() Ratio {
	return Ratio{s.Supported - s.SupportedIndir, s.Supported + s.Unsupported}
}

func summarize(runs []RunResult, scans map[string]float64, withScan bool) summary {
	var s summary
	var recall, precision, files, cost, secs, secsScan, calls, tokens, claims, span []float64
	for _, res := range runs {
		sc, rec := res.Score, res.Run.Record
		s.Runs++
		s.Found += sc.ItemsFound
		s.Expected += sc.ItemsExpected
		s.NearFound += sc.ItemsFoundNear
		s.FilesFound += sc.FilesFound
		s.FilesExpected += sc.FilesExpected
		s.Supported += sc.Supported
		s.Unsupported += sc.Unsupported
		s.SupportedIndir += sc.SupportedIndirect
		s.VerdictCorrect += sc.VerdictCorrect
		s.VerdictScored += sc.VerdictScored
		s.VerdictL += sc.VerdictLabelled
		s.Duplicates += sc.Duplicates
		s.Ignored += sc.Ignored
		s.Pending += sc.Pending
		if v, ok := sc.Recall().Value(); ok {
			recall = append(recall, v)
		}
		if v, ok := sc.ClaimPrecision().Value(); ok {
			precision = append(precision, v)
		} else {
			s.RunsWithoutClaims++
		}
		if v, ok := sc.FilesRecall().Value(); ok {
			files = append(files, v)
		}
		cost = append(cost, rec.CostUSD)
		secs = append(secs, rec.Seconds)
		if scan, ok := scans[rec.Entry]; withScan && ok {
			secsScan = append(secsScan, rec.Seconds+scan)
		}
		calls = append(calls, float64(toolCallsTotal(rec)))
		tokens = append(tokens, float64(tokensTotal(rec)))
		claims = append(claims, float64(sc.Claims))
		for _, c := range sc.Scored {
			if c.Claim.Start > 0 {
				span = append(span, float64(c.Claim.End-c.Claim.Start+1))
			}
		}
	}
	s.Recall, s.Precision, s.FilesRecall = NewDist(recall), NewDist(precision), NewDist(files)
	s.Cost, s.Seconds, s.SecondsScan = NewDist(cost), NewDist(secs), NewDist(secsScan)
	s.ToolCalls, s.Tokens = NewDist(calls), NewDist(tokens)
	s.ClaimsPerRun, s.Span = NewDist(claims), NewDist(span)
	return s
}

type md struct{ b strings.Builder }

func (m *md) line(format string, args ...any) { fmt.Fprintf(&m.b, format+"\n", args...) }
func (m *md) blank()                          { m.b.WriteString("\n") }
func (m *md) h(level int, text string) {
	m.line("%s %s", strings.Repeat("#", level), text)
	m.blank()
}

func (m *md) table(header []string, rows [][]string) {
	m.line("| %s |", strings.Join(header, " | "))
	m.line("|%s", strings.Repeat("---|", len(header)))
	for _, r := range rows {
		m.line("| %s |", strings.Join(r, " | "))
	}
	m.blank()
}

type reporter struct {
	in   ReportInput
	arms []suitee.Arm
	md   md
}

func (r *reporter) armIDs() []string {
	ids := make([]string, len(r.arms))
	for i, a := range r.arms {
		ids[i] = a.ID
	}
	return ids
}

func (r *reporter) runsOf(filter func(suitee.RunKey) bool) []RunResult {
	var out []RunResult
	for _, res := range r.in.Results {
		if filter(res.Run.Key()) {
			out = append(out, res)
		}
	}
	return out
}

func (r *reporter) armRuns(runs []RunResult, arm string) []RunResult {
	var out []RunResult
	for _, res := range runs {
		if res.Run.Key().Arm == arm {
			out = append(out, res)
		}
	}
	return out
}

// Render generates score.md. It is deterministic: same inputs, same bytes.
func Render(in ReportInput) string {
	r := &reporter{in: in}
	r.arms = armsOf(in)
	m := &r.md
	m.h(1, "Suite E score")
	m.line("Run set `%s`: %d runs scored, %d run directories without run.json skipped.", in.RunSet.ID, len(in.Results), in.RunSet.Incomplete)
	m.blank()
	r.header()
	for _, t := range in.Protocol.Tracks {
		runs := r.runsOf(func(k suitee.RunKey) bool { return k.Track == t.ID })
		if len(runs) == 0 {
			continue
		}
		m.h(2, "Track "+t.ID)
		for _, q := range t.Questions {
			qruns := r.runsOf(func(k suitee.RunKey) bool { return k.Track == t.ID && k.Question == q })
			if len(qruns) == 0 {
				continue
			}
			m.h(3, "Question "+q)
			r.comparison(qruns)
		}
		m.h(3, "All questions of track "+t.ID)
		r.comparison(runs)
		if t.ID == suitee.TrackDeps {
			r.pairs(runs)
		}
	}
	r.health()
	r.contamination()
	r.claimStats()
	r.misses()
	r.agreement()
	r.toolCalls()
	return m.b.String()
}

func armsOf(in ReportInput) []suitee.Arm {
	used := map[string]bool{}
	for _, res := range in.Results {
		used[res.Run.Key().Arm] = true
	}
	var arms []suitee.Arm
	for _, a := range in.Protocol.Arms {
		if used[a.ID] {
			arms = append(arms, a)
			delete(used, a.ID)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(used)) {
		arms = append(arms, suitee.Arm{ID: id})
	}
	return arms
}

func (r *reporter) header() {
	m := &r.md
	models := map[string]bool{}
	agents := map[string]bool{}
	for _, res := range r.in.Results {
		rec := res.Run.Record
		models[strings.TrimSpace(rec.Model+" "+rec.Effort)] = true
		agents[strings.TrimSpace(rec.Agent+" "+rec.AgentVersion)] = true
	}
	m.line("Agent: %s. Model and effort: %s.", joinSorted(agents), joinSorted(models))
	if j := r.in.Judge; j != nil {
		m.line("Adjudicator: model `%s`, effort `%s`, prompt sha256 `%s`.", orNone(j.Model), orNone(j.Effort), j.PromptSHA256)
	}
	var pending int
	for _, res := range r.in.Results {
		pending += res.Score.Pending
	}
	if pending > 0 {
		m.blank()
		m.line("**%d claims are pending adjudication**: precision is computed without them. Run `cbench agent-judge` and score again.", pending)
	}
	m.blank()
	m.line("Medians are over runs, with the range in brackets. Recall counts runs with expected items; claim precision counts runs with at least one supported or unsupported claim. Pooled figures add the counts of all runs first. Claim precision counts a claim an adjudicator found indirectly supported as supported; the strict figure counts it as unsupported.")
	m.blank()
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

func joinSorted(set map[string]bool) string {
	return strings.Join(slices.Sorted(maps.Keys(set)), ", ")
}

// comparison prints the accuracy and effort tables of a group of runs, then
// the differences and the paired view against arm A.
func (r *reporter) comparison(runs []RunResult) {
	m := &r.md
	sums := map[string]summary{}
	var acc, eff [][]string
	for _, a := range r.arms {
		ar := r.armRuns(runs, a.ID)
		if len(ar) == 0 {
			continue
		}
		s := summarize(ar, r.in.Scans, a.Inventory)
		sums[a.ID] = s
		acc = append(acc, []string{
			a.ID, strconv.Itoa(s.Runs),
			fmt.Sprintf("%d/%d", s.Found, s.Expected), fmtRatio(s.pooledRecall()), fmtDist(s.Recall, 3),
			fmt.Sprintf("%d/%d", s.Supported, s.Supported+s.Unsupported), fmtRatio(s.pooledPrecision()), fmtDist(s.Precision, 3),
			fmtRatio(s.strictPrecision()), strconv.Itoa(s.RunsWithoutClaims),
			fmtRatio(s.pooledNear()), fmtRatio(s.pooledFiles()), fmtDist(s.FilesRecall, 3),
			fmtRatio(Ratio{s.VerdictCorrect, s.VerdictScored}), fmtRatio(Ratio{s.VerdictCorrect, s.VerdictL}),
		})
		scan := "n/a"
		if a.Inventory {
			scan = fmtDist(s.SecondsScan, 1)
		}
		eff = append(eff, []string{a.ID, fmtDist(s.Cost, 3), fmtDist(s.Seconds, 1), scan, fmtDist(s.ToolCalls, 1), fmtDist(s.Tokens, 0)})
	}
	m.table([]string{"Arm", "Runs", "Found/expected", "Recall pooled", "Recall median [min, max]",
		"Supported/scored", "Precision pooled", "Precision median [min, max]", "Strict precision pooled", "Runs without claims",
		"Near recall pooled", "Files recall pooled", "Files recall median [min, max]",
		"Verdict accuracy, matched", "Verdict accuracy, all labelled"}, acc)
	m.table([]string{"Arm", "Cost USD", "Seconds", "Seconds + scan", "Tool calls", "Tokens"}, eff)
	r.deltas(sums)
	r.paired(runs)
}

type metric struct {
	name   string
	dec    int
	median func(summary) (float64, bool)
	pooled func(summary) (float64, bool)
}

var deltaMetrics = []metric{
	{"recall", 3, func(s summary) (float64, bool) { return s.Recall.Median, s.Recall.ok() }, func(s summary) (float64, bool) { return s.pooledRecall().Value() }},
	{"claim precision", 3, func(s summary) (float64, bool) { return s.Precision.Median, s.Precision.ok() }, func(s summary) (float64, bool) { return s.pooledPrecision().Value() }},
	{"cost USD", 3, func(s summary) (float64, bool) { return s.Cost.Median, s.Cost.ok() }, nil},
	{"seconds", 1, func(s summary) (float64, bool) { return s.Seconds.Median, s.Seconds.ok() }, nil},
	{"tool calls", 1, func(s summary) (float64, bool) { return s.ToolCalls.Median, s.ToolCalls.ok() }, nil},
	{"tokens", 0, func(s summary) (float64, bool) { return s.Tokens.Median, s.Tokens.ok() }, nil},
}

// deltas prints B - A and C - A of the medians, and of the pooled values
// where the metric has one.
func (r *reporter) deltas(sums map[string]summary) {
	base, ok := sums["A"]
	if !ok {
		return
	}
	header := []string{"Difference"}
	for _, mt := range deltaMetrics {
		header = append(header, mt.name+" (median)")
		if mt.pooled != nil {
			header = append(header, mt.name+" (pooled)")
		}
	}
	var rows [][]string
	for _, id := range []string{"B", "C"} {
		s, ok := sums[id]
		if !ok {
			continue
		}
		row := []string{id + " - A"}
		for _, mt := range deltaMetrics {
			a, okA := mt.median(base)
			b, okB := mt.median(s)
			row = append(row, fmtDelta(a, b, okA, okB, mt.dec))
			if mt.pooled != nil {
				a, okA := mt.pooled(base)
				b, okB := mt.pooled(s)
				row = append(row, fmtDelta(a, b, okA, okB, mt.dec))
			}
		}
		rows = append(rows, row)
	}
	if len(rows) > 0 {
		r.md.table(header, rows)
	}
}

// cellValues returns, per entry and question, the median over the
// repetitions of an arm of a per-run value.
func cellValues(runs []RunResult, arm string, value func(RunScore) (float64, bool)) map[[2]string]float64 {
	by := map[[2]string][]float64{}
	for _, res := range runs {
		k := res.Run.Key()
		if k.Arm != arm {
			continue
		}
		if v, ok := value(res.Score); ok {
			id := [2]string{k.Entry, k.Question}
			by[id] = append(by[id], v)
		}
	}
	out := map[[2]string]float64{}
	for id, vs := range by {
		out[id] = NewDist(vs).Median
	}
	return out
}

// paired prints, per arm against A, over the entry and question cells the
// two arms share, how many cells the arm scores higher, equal and lower.
func (r *reporter) paired(runs []RunResult) {
	views := []struct {
		name  string
		value func(RunScore) (float64, bool)
	}{
		{"recall", func(s RunScore) (float64, bool) { return s.Recall().Value() }},
		{"claim precision", func(s RunScore) (float64, bool) { return s.ClaimPrecision().Value() }},
	}
	var rows [][]string
	for _, id := range []string{"B", "C"} {
		row := []string{id + " vs A"}
		anyCell := false
		for _, v := range views {
			a, b := cellValues(runs, "A", v.value), cellValues(runs, id, v.value)
			var hi, eq, lo int
			for cell, av := range a {
				bv, ok := b[cell]
				switch {
				case !ok:
				case approxEqual(av, bv):
					eq++
				case bv > av:
					hi++
				default:
					lo++
				}
			}
			anyCell = anyCell || hi+eq+lo > 0
			row = append(row, strconv.Itoa(hi), strconv.Itoa(eq), strconv.Itoa(lo))
		}
		if anyCell {
			rows = append(rows, row)
		}
	}
	if len(rows) > 0 {
		r.md.line("Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):")
		r.md.blank()
		r.md.table([]string{"Arms", "Recall higher", "equal", "lower", "Precision higher", "equal", "lower"}, rows)
	}
}

// pairs prints the suite B pair rule per arm: a pair is right in a repetition
// when every reachable asset of the reachable variant is claimed reachable
// and no unreachable asset of the unreachable variant is.
func (r *reporter) pairs(runs []RunResult) {
	type cell struct {
		entry, arm string
		rep        int
	}
	by := map[cell]RunScore{}
	for _, res := range runs {
		k := res.Run.Key()
		by[cell{k.Entry, k.Arm, k.Repetition}] = res.Score
	}
	var rows [][]string
	for _, a := range r.arms {
		right, scored := 0, 0
		var falseReach, unreach int
		for _, res := range r.armRuns(runs, a.ID) {
			falseReach += res.Score.FalseReachable
			unreach += res.Score.UnreachExpected
		}
		for _, e := range r.in.Manifest.Entries {
			if e.Pair == nil || e.Pair.Variant != corpus.Reachable {
				continue
			}
			for rep := 1; rep <= max(r.in.Protocol.Repetitions, maxRep(runs)); rep++ {
				rv, ok1 := by[cell{e.ID, a.ID, rep}]
				uv, ok2 := by[cell{e.Pair.Partner, a.ID, rep}]
				if !ok1 || !ok2 || rv.ReachExpected == 0 || uv.UnreachExpected == 0 {
					continue
				}
				scored++
				if rv.ReachHit == rv.ReachExpected && uv.FalseReachable == 0 {
					right++
				}
			}
		}
		if len(r.armRuns(runs, a.ID)) == 0 {
			continue
		}
		rows = append(rows, []string{a.ID, fmt.Sprintf("%d/%d", right, scored), fmtRatio(Ratio{right, scored}),
			fmt.Sprintf("%d/%d", falseReach, unreach), fmtRatio(Ratio{falseReach, unreach})})
	}
	r.md.line("Pairs: right pairs over scored pairs, per arm and repetition. False reachable: unreachable assets claimed reachable.")
	r.md.blank()
	r.md.table([]string{"Arm", "Pairs right", "Share", "False reachable", "Share"}, rows)
}

func maxRep(runs []RunResult) int {
	n := 0
	for _, res := range runs {
		n = max(n, res.Run.Key().Repetition)
	}
	return n
}

// health prints run status and hygiene counts per arm.
func (r *reporter) health() {
	m := &r.md
	m.h(2, "Run health")
	var rows [][]string
	for _, a := range r.arms {
		ar := r.armRuns(r.in.Results, a.ID)
		status := map[string]int{}
		var noBlock, net, outside, dirty, denied int
		for _, res := range ar {
			rec := res.Run.Record
			status[rec.Status]++
			if !res.Score.AnswerBlock {
				noBlock++
			}
			net += rec.NetworkCalls
			outside += rec.OutsideCalls
			denied += rec.Denials
			if rec.WorkdirDirty {
				dirty++
			}
		}
		var parts []string
		for _, s := range slices.Sorted(maps.Keys(status)) {
			parts = append(parts, fmt.Sprintf("%s %d", s, status[s]))
		}
		rows = append(rows, []string{a.ID, strconv.Itoa(len(ar)), strings.Join(parts, ", "), strconv.Itoa(noBlock), strconv.Itoa(net), strconv.Itoa(outside), strconv.Itoa(dirty), strconv.Itoa(denied)})
	}
	m.table([]string{"Arm", "Runs", "By status", "no_answer_block", "Network commands", "Outside-path calls", "Dirty workdirs", "Permission denials"}, rows)
}

// contamination lists the runs that called the network or a path outside
// their root. They stay in every score.
func (r *reporter) contamination() {
	m := &r.md
	m.h(2, "Runs with network commands or outside-path calls")
	var rows [][]string
	counts := map[string][2]int{}
	for _, res := range r.in.Results {
		rec := res.Run.Record
		if rec.NetworkCalls == 0 && rec.OutsideCalls == 0 {
			continue
		}
		c := counts[rec.Arm]
		if rec.NetworkCalls > 0 {
			c[0]++
		}
		if rec.OutsideCalls > 0 {
			c[1]++
		}
		counts[rec.Arm] = c
		rows = append(rows, []string{rec.RunKey.Dir(), strconv.Itoa(rec.NetworkCalls), strconv.Itoa(rec.OutsideCalls)})
	}
	var perArm [][]string
	for _, a := range r.arms {
		perArm = append(perArm, []string{a.ID, strconv.Itoa(counts[a.ID][0]), strconv.Itoa(counts[a.ID][1])})
	}
	m.line("These runs are kept in every score; they are listed so a reader can judge them.")
	m.blank()
	m.table([]string{"Arm", "Runs with network commands", "Runs with outside-path calls"}, perArm)
	if len(rows) == 0 {
		m.line("None.")
		m.blank()
		return
	}
	m.table([]string{"Run", "Network commands", "Outside-path calls"}, rows)
}

func (r *reporter) claimStats() {
	m := &r.md
	m.h(2, "Claims")
	header := []string{"Arm", "Claims"}
	for _, o := range Outcomes {
		header = append(header, string(o))
	}
	header = append(header, "Claims per run median [min, max]", "Claim span median [min, max]", "Supported outside key")
	var rows [][]string
	for _, a := range r.arms {
		ar := r.armRuns(r.in.Results, a.ID)
		counts := map[Outcome]int{}
		total, outside := 0, 0
		for _, res := range ar {
			total += res.Score.Claims
			outside += res.Score.SupportedOutsideKy
			for _, c := range res.Score.Scored {
				counts[c.Outcome]++
			}
		}
		s := summarize(ar, nil, false)
		row := []string{a.ID, strconv.Itoa(total)}
		for _, o := range Outcomes {
			row = append(row, strconv.Itoa(counts[o]))
		}
		row = append(row, fmtDist(s.ClaimsPerRun, 1), fmtDist(s.Span, 1), strconv.Itoa(outside))
		rows = append(rows, row)
	}
	m.table(header, rows)
}

// misses groups the expected items found in no run of an arm by cause.
func (r *reporter) misses() {
	m := &r.md
	m.h(2, "Misses by cause")
	m.line("An item is a miss for an arm when no run of the arm matched it. \"Near\" counts the misses that a claim came within %d lines of in at least one run.", suitee.NearLines)
	m.blank()
	var rows [][]string
	for _, a := range r.arms {
		type tally struct{ n, near int }
		causes := map[string]*tally{}
		order := []string{"not in the inventory", "in the inventory, not claimed", "inventory file missing"}
		if !a.Inventory {
			order = []string{"not claimed"}
		}
		for _, c := range order {
			causes[c] = &tally{}
		}
		total := 0
		for _, it := range r.in.Items {
			ac := it.ByArm[a.ID]
			if ac.Runs == 0 || ac.Found > 0 {
				continue
			}
			total++
			cause := "not claimed"
			if a.Inventory {
				switch {
				case it.InInventory == nil:
					cause = "inventory file missing"
				case !*it.InInventory:
					cause = "not in the inventory"
				default:
					cause = "in the inventory, not claimed"
				}
			}
			causes[cause].n++
			if ac.Near > 0 {
				causes[cause].near++
			}
		}
		for _, c := range order {
			rows = append(rows, []string{a.ID, c, strconv.Itoa(causes[c].n), strconv.Itoa(causes[c].near)})
		}
		rows = append(rows, []string{a.ID, "all misses", strconv.Itoa(total), ""})
	}
	m.table([]string{"Arm", "Cause", "Items", "Near"}, rows)
}

func (r *reporter) agreement() {
	m := &r.md
	m.h(2, "Adjudicator agreement")
	if len(r.in.Agreement) == 0 {
		m.line("No agreement sample yet. Run `cbench agent-judge`.")
		m.blank()
		return
	}
	pair := func(p Pairing) string {
		if p.N == 0 {
			return "n/a"
		}
		return fmt.Sprintf("%d/%d (%s)", p.Agree, p.N, fmtRatio(Ratio{p.Agree, p.N}))
	}
	var rows [][]string
	for _, s := range r.in.Agreement {
		rows = append(rows, []string{s.Sample, strconv.Itoa(s.Rows), pair(s.Reference), pair(s.Second), pair(s.Human)})
	}
	m.line("Judge verdicts supported and supported_indirect count as one.")
	m.blank()
	m.table([]string{"Sample", "Claims", "Judge vs ground truth", "Judge vs second reviewer", "Judge vs human"}, rows)
}

func (r *reporter) toolCalls() {
	m := &r.md
	m.h(2, "Tool calls by tool")
	names := map[string]bool{}
	per := map[string]map[string]int{}
	for _, res := range r.in.Results {
		rec := res.Run.Record
		if per[rec.Arm] == nil {
			per[rec.Arm] = map[string]int{}
		}
		for t, n := range rec.ToolCalls {
			names[t] = true
			per[rec.Arm][t] += n
		}
	}
	header := append([]string{"Arm"}, slices.Sorted(maps.Keys(names))...)
	var rows [][]string
	for _, a := range r.arms {
		row := []string{a.ID}
		for _, t := range header[1:] {
			row = append(row, strconv.Itoa(per[a.ID][t]))
		}
		rows = append(rows, row)
	}
	m.table(header, rows)
}
