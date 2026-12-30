package agentscore

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/frame"
	"github.com/scanoss/crypto-benchmark/internal/groundtruth"
	"github.com/scanoss/crypto-benchmark/internal/prediction"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// LineTolerance is the tolerance of the candidate match: the claimed lines
// and the asset's must share a line. It is the value of score.LineTolerance.
const LineTolerance = 0

// Outcome is what scoring decided about one claim.
type Outcome string

const (
	// Matched: assigned to an expected asset. Counts as supported.
	Matched Outcome = "matched"
	// Duplicate: a candidate only for assets another claim took. Counts as neither.
	Duplicate Outcome = "duplicate"
	// SupportedNear: within NearLines of an expected or accepted asset.
	SupportedNear Outcome = "supported_near"
	// UnsupportedRule: no usable location, a location that does not exist, or
	// (deps) nothing in the key near it.
	UnsupportedRule Outcome = "unsupported_rule"
	// Ignored: outside the track's frame. Counts as neither.
	Ignored Outcome = "ignored"
	// Pending: a repo claim waiting for an adjudication verdict.
	PendingOutcome Outcome = "pending"
	// AdjudicatedSupported: the claimed lines hold the use itself.
	AdjudicatedSupported Outcome = "adjudicated_supported"
	// AdjudicatedIndirect: they hold a direct call to a project function whose
	// body performs the use. Headline precision counts it as supported, the
	// strict figure as unsupported.
	AdjudicatedIndirect    Outcome = "adjudicated_supported_indirect"
	AdjudicatedUnsupported Outcome = "adjudicated_unsupported"
)

// Outcomes lists every outcome, in the order reports print them.
var Outcomes = []Outcome{Matched, SupportedNear, AdjudicatedSupported, AdjudicatedIndirect, UnsupportedRule, AdjudicatedUnsupported, Duplicate, Ignored, PendingOutcome}

// supports maps an outcome to its place in precision: +1 supported, -1
// unsupported, 0 neither.
var supports = map[Outcome]int{
	Matched: 1, SupportedNear: 1, AdjudicatedSupported: 1, AdjudicatedIndirect: 1,
	UnsupportedRule: -1, AdjudicatedUnsupported: -1,
}

// ScoredClaim is a claim and what scoring decided about it.
type ScoredClaim struct {
	Claim   suitee.Claim
	Outcome Outcome
	Reason  string
	Asset   string // id of the matched item, or of the nearest item for supported_near
}

// RunScore is the score of one run. The json tags are the names runs.jsonl uses.
type RunScore struct {
	Claims             int  `json:"claims"`
	ItemsExpected      int  `json:"items_expected"`
	ItemsFound         int  `json:"items_found"`
	ItemsFoundNear     int  `json:"items_found_near"`
	FilesExpected      int  `json:"files_expected"`
	FilesFound         int  `json:"files_found"`
	Supported          int  `json:"supported"`
	SupportedIndirect  int  `json:"supported_indirect"`
	Unsupported        int  `json:"unsupported"`
	Duplicates         int  `json:"duplicates"`
	Ignored            int  `json:"ignored"`
	Pending            int  `json:"pending"`
	SupportedOutsideKy int  `json:"supported_outside_key"`
	VerdictLabelled    int  `json:"verdict_labelled"`
	VerdictScored      int  `json:"verdict_scored"`
	VerdictCorrect     int  `json:"verdict_correct"`
	FalseReachable     int  `json:"false_reachable"`
	ReachExpected      int  `json:"reach_expected"`
	ReachHit           int  `json:"reach_hit"`
	UnreachExpected    int  `json:"unreach_expected"`
	AnswerBlock        bool `json:"answer_block"`

	// Details, for reports.
	Scored []ScoredClaim `json:"-"`
	Found  []string      `json:"-"` // ids of the items matched
	Near   []string      `json:"-"` // ids of the items found in the near-recall view, matched ones included
}

// Recall is items_found over items_expected.
func (s RunScore) Recall() Ratio { return Ratio{s.ItemsFound, s.ItemsExpected} }

// RecallNear is items_found_near over items_expected.
func (s RunScore) RecallNear() Ratio { return Ratio{s.ItemsFoundNear, s.ItemsExpected} }

// ClaimPrecision is supported over supported plus unsupported.
func (s RunScore) ClaimPrecision() Ratio {
	return Ratio{s.Supported, s.Supported + s.Unsupported}
}

// StrictPrecision counts supported_indirect claims as unsupported.
func (s RunScore) StrictPrecision() Ratio {
	return Ratio{s.Supported - s.SupportedIndirect, s.Supported + s.Unsupported}
}

// FilesRecall is files_found over files_expected: recall against the
// files-scope ground truth, restricted to the files it covers.
func (s RunScore) FilesRecall() Ratio { return Ratio{s.FilesFound, s.FilesExpected} }

// VerdictAccuracy is verdict_correct over the matched labelled assets.
func (s RunScore) VerdictAccuracy() Ratio { return Ratio{s.VerdictCorrect, s.VerdictScored} }

// VerdictAccuracyAll is verdict_correct over every expected labelled asset,
// an unmatched one counting as wrong.
func (s RunScore) VerdictAccuracyAll() Ratio { return Ratio{s.VerdictCorrect, s.VerdictLabelled} }

// RunInput is everything ScoreRun reads.
type RunInput struct {
	Track    string
	Language corpus.Language // repo: the frame's language
	Key      Key
	Claims   []suitee.Claim
	// AnswerBlock is false when the answer held no parsable block.
	AnswerBlock bool
	// FileLines reports a file's line count in the checkout, and whether it
	// exists. Nil for deps: its files are not checked.
	FileLines func(path string) (lines int, exists bool)
	// Components are the deps ground truth's scope.components.
	Components   []string
	Adjudication Table
	// FilesKey, with FilesScope, is the tool-independent recall view: the key
	// of the files-scope ground truth and the files it covers. Zero for deps.
	FilesKey   Key
	FilesScope []string
}

// itemInfo is an item with what matching needs of it, computed once.
type itemInfo struct {
	Item
	file   string
	ranges []groundtruth.Lines
	pkg    string // deps: package name of the asset's component
	fams   FamilySet
}

func newItemInfo(it Item) itemInfo {
	a := it.Asset
	return itemInfo{
		Item:   it,
		file:   prediction.NormalizePath(a.File),
		ranges: append([]groundtruth.Lines{a.Lines}, a.Anchors...),
		pkg:    packageName(componentOf(a)),
		fams:   assetFamilies(a),
	}
}

func componentOf(a groundtruth.Asset) string {
	if d, ok := a.Origin.(groundtruth.Dependency); ok {
		return d.Component
	}
	return ""
}

// packageName is the last path segment of a package URL before its version:
// libb for pkg:golang/example.com/cbench/depth3/libb@v1.0.0.
func packageName(purl string) string {
	if i := strings.IndexAny(purl, "?#"); i >= 0 {
		purl = purl[:i]
	}
	if i := strings.LastIndex(purl, "/"); i >= 0 {
		purl = purl[i+1:]
	}
	if i := strings.Index(purl, "@"); i >= 0 {
		purl = purl[:i]
	}
	return strings.ToLower(purl)
}

// claimState tracks one claim through the steps of "Suite E scoring".
type claimState struct {
	ScoredClaim
	idx  int
	fams FamilySet // families of the claimed algorithm
	live bool      // valid, in frame and existing: takes part in matching
}

type scorer struct {
	in       RunInput
	question string
	items    []itemInfo
	// pathPkgs is, for deps, the packages that hold an asset at each path.
	pathPkgs map[string]map[string]bool
	st       []*claimState
}

func newScorer(in RunInput, key Key, claims []suitee.Claim) *scorer {
	s := &scorer{in: in, question: key.Question, pathPkgs: map[string]map[string]bool{}}
	for _, it := range key.Items {
		info := newItemInfo(it)
		s.items = append(s.items, info)
		if s.pathPkgs[info.file] == nil {
			s.pathPkgs[info.file] = map[string]bool{}
		}
		s.pathPkgs[info.file][info.pkg] = true
	}
	for i, c := range claims {
		s.st = append(s.st, &claimState{
			ScoredClaim: ScoredClaim{Claim: c},
			idx:         i,
			fams:        Families(c.Algorithm),
		})
	}
	s.validate()
	return s
}

// ScoreRun scores one run against its key, following "Suite E scoring" step
// by step.
func ScoreRun(in RunInput) RunScore {
	s := newScorer(in, in.Key, in.Claims)
	matched := s.assign()
	nearFound := s.nearRecall(matched)
	s.support(matched)
	rs := s.tally(matched, nearFound)
	if len(in.FilesKey.Items) > 0 {
		rs.FilesExpected, rs.FilesFound = filesRecall(in)
	}
	return rs
}

// filesRecall scores the claims in the files-scope ground truth's files
// against its key: tool-independent recall, with no labels and no support
// rules.
func filesRecall(in RunInput) (expected, found int) {
	covered := map[string]bool{}
	for _, f := range in.FilesScope {
		covered[prediction.NormalizePath(f)] = true
	}
	var claims []suitee.Claim
	for _, c := range in.Claims {
		if covered[c.File] {
			claims = append(claims, c)
		}
	}
	s := newScorer(in, in.FilesKey, claims)
	matched := s.assign()
	for _, it := range s.items {
		if it.Class == Expected {
			expected++
		}
	}
	return expected, len(matched)
}

// validate decides, per claim, validity, frame and existence.
func (s *scorer) validate() {
	for _, c := range s.st {
		cl := c.Claim
		switch {
		case cl.File == "":
			c.Outcome, c.Reason = UnsupportedRule, "no file"
		case cl.Start < 1 || cl.End < cl.Start:
			c.Outcome, c.Reason = UnsupportedRule, "no usable lines"
		case cl.End-cl.Start+1 > suitee.MaxClaimSpan:
			c.Outcome, c.Reason = UnsupportedRule, fmt.Sprintf("%d lines is wider than %d", cl.End-cl.Start+1, suitee.MaxClaimSpan)
		case !s.inFrame(cl):
			c.Outcome, c.Reason = Ignored, "outside the frame"
		case s.in.FileLines != nil:
			n, exists := s.in.FileLines(cl.File)
			switch {
			case !exists:
				c.Outcome, c.Reason = UnsupportedRule, "file does not exist"
			case cl.End > n:
				c.Outcome, c.Reason = UnsupportedRule, fmt.Sprintf("line %d is past the end of the file (%d lines)", cl.End, n)
			default:
				c.live = true
			}
		default:
			c.live = true
		}
	}
}

func (s *scorer) inFrame(c suitee.Claim) bool {
	if s.in.Track == suitee.TrackRepo {
		return frame.InScope(s.in.Language, c.File)
	}
	if componentInScope(c.Component, s.in.Components) {
		return true
	}
	for _, it := range s.items {
		if s.byPathAlone(it, c) {
			return true
		}
	}
	return false
}

// byPathAlone: a deps claim that names its component in another way than
// the key does (a Python import name for a distribution, say) still points
// at the asset's file when only one package of the key holds an asset at
// that path. The path must have a directory: a bare index.js is in every
// package. A claim with no component is the application's own code.
func (s *scorer) byPathAlone(it itemInfo, c suitee.Claim) bool {
	return strings.TrimSpace(c.Component) != "" && strings.Contains(it.file, "/") &&
		pathMatches(it.file, c.File) && len(s.pathPkgs[it.file]) == 1
}

// componentInScope: a claim's component names a scope component by its
// package URL or by its package name. An empty component is the
// application's own code, which a deps answer does not cover.
func componentInScope(component string, scope []string) bool {
	component = strings.ToLower(strings.TrimSpace(component))
	if component == "" {
		return false
	}
	if len(scope) == 0 {
		return true
	}
	for _, s := range scope {
		if strings.Contains(component, packageName(s)) || packageName(component) == packageName(s) {
			return true
		}
	}
	return false
}

// sameFile is the file test of the candidate match and of near support.
func (s *scorer) sameFile(it itemInfo, c suitee.Claim) bool {
	if fileMatches(s.in.Track, it.file, it.pkg, c.File, c.Component) {
		return true
	}
	return s.in.Track == suitee.TrackDeps && s.byPathAlone(it, c)
}

// fileMatches: in repo the paths are equal. In deps the claimed path equals
// the asset's or ends with it at a directory boundary, and the lowercased
// component and path of the claim contain the asset's package name, which is
// what tells two files of one name apart.
func fileMatches(track, assetFile, assetPkg, file, component string) bool {
	if track == suitee.TrackRepo {
		return assetFile == file
	}
	return pathMatches(assetFile, file) && assetPkg != "" && strings.Contains(strings.ToLower(component+" "+file), assetPkg)
}

func pathMatches(assetFile, file string) bool {
	return file == assetFile || strings.HasSuffix(file, "/"+assetFile)
}

// distance is the number of lines between the claim and the nearest of the
// item's ranges, 0 when they overlap.
func distance(c suitee.Claim, it itemInfo) int {
	best := -1
	for _, r := range it.ranges {
		d := max(0, c.Start-r.End, r.Start-c.End)
		if best < 0 || d < best {
			best = d
		}
	}
	return best
}

// agrees: the claimed algorithm and the item's share a family the question is
// about. An accepted item has no algorithm requirement.
func (s *scorer) agrees(c *claimState, it itemInfo) bool {
	return it.Class == Accepted || Agree(s.question, c.fams, it.fams)
}

type pair struct {
	item, claim int
}

// assign matches live claims to expected items one to one. A claim is a
// candidate for an item in the same file, on overlapping lines, whose
// algorithm agrees; candidates are taken in the order of asset id, then claim
// position. Claims left that were candidates for a taken item become
// duplicates. It returns the matched claim of each item, by item index.
func (s *scorer) assign() map[int]int {
	var cands []pair
	for ji, it := range s.items {
		if it.Class != Expected {
			continue
		}
		for _, c := range s.st {
			if c.live && s.sameFile(it, c.Claim) && distance(c.Claim, it) <= LineTolerance && s.agrees(c, it) {
				cands = append(cands, pair{ji, c.idx})
			}
		}
	}
	slices.SortFunc(cands, func(a, b pair) int {
		return cmp.Or(
			cmp.Compare(s.items[a.item].Asset.ID, s.items[b.item].Asset.ID),
			cmp.Compare(a.claim, b.claim),
		)
	})
	matched := map[int]int{}
	taken := map[int]bool{}
	for _, p := range cands {
		if _, done := matched[p.item]; done || taken[p.claim] {
			continue
		}
		matched[p.item], taken[p.claim] = p.claim, true
		c := s.st[p.claim]
		c.Outcome, c.Asset = Matched, s.items[p.item].Asset.ID
	}
	candidate := map[int]bool{}
	for _, p := range cands {
		candidate[p.claim] = true
	}
	for _, c := range s.st {
		if c.live && c.Outcome == "" && candidate[c.idx] {
			c.Outcome, c.Reason = Duplicate, "every asset it could match is taken"
		}
	}
	return matched
}

// nearRecall finds the expected items not matched that an unmatched claim in
// their file lies within NearLines of, one to one. Duplicates are unmatched
// claims too. It returns the item indices found this way.
func (s *scorer) nearRecall(matched map[int]int) []int {
	type near struct {
		pair
		d int
	}
	var cands []near
	for ji, it := range s.items {
		if _, found := matched[ji]; found || it.Class != Expected {
			continue
		}
		for _, c := range s.st {
			if !c.live || c.Outcome == Matched {
				continue
			}
			if d := distance(c.Claim, it); s.sameFile(it, c.Claim) && d <= suitee.NearLines && s.agrees(c, it) {
				cands = append(cands, near{pair{ji, c.idx}, d})
			}
		}
	}
	slices.SortFunc(cands, func(a, b near) int {
		return cmp.Or(
			cmp.Compare(a.d, b.d),
			cmp.Compare(s.items[a.item].Asset.ID, s.items[b.item].Asset.ID),
			cmp.Compare(a.claim, b.claim),
		)
	})
	var found []int
	items, claims := map[int]bool{}, map[int]bool{}
	for _, c := range cands {
		if items[c.item] || claims[c.claim] {
			continue
		}
		items[c.item], claims[c.claim] = true, true
		found = append(found, c.item)
	}
	return found
}

// support decides what is left: near support, the exhaustive rule of deps,
// then the adjudication table for repo claims.
func (s *scorer) support(matched map[int]int) {
	for _, c := range s.st {
		if !c.live || c.Outcome != "" {
			continue
		}
		if it, d, ok := s.nearest(c); ok {
			c.Outcome, c.Asset = SupportedNear, it.Asset.ID
			c.Reason = fmt.Sprintf("%d lines from %s asset %s", d, it.Class, it.Asset.ID)
			continue
		}
		if s.in.Track == suitee.TrackDeps {
			c.Outcome, c.Reason = UnsupportedRule, "no asset of the dependencies' ground truth within reach"
			continue
		}
		row, ok := s.in.Adjudication.Lookup(s.in.Key.Entry, s.in.Key.Question, c.Claim)
		switch {
		case !ok:
			c.Outcome, c.Reason = PendingOutcome, "waiting for an adjudication verdict"
		case row.Verdict == VerdictSupported:
			c.Outcome, c.Reason = AdjudicatedSupported, row.Reason
		case row.Verdict == VerdictIndirect:
			c.Outcome, c.Reason = AdjudicatedIndirect, row.Reason
		default:
			c.Outcome, c.Reason = AdjudicatedUnsupported, row.Reason
		}
	}
}

// nearest finds the expected item whose algorithm agrees, or the accepted
// item, in the claim's file within NearLines. An expected item wins over an
// accepted one at equal distance, so a claim near both is not counted as
// outside the key.
func (s *scorer) nearest(cs *claimState) (itemInfo, int, bool) {
	c := cs.Claim
	var best itemInfo
	bestD, found := 0, false
	for _, it := range s.items {
		if !s.sameFile(it, c) || !s.agrees(cs, it) {
			continue
		}
		d := distance(c, it)
		if d > suitee.NearLines {
			continue
		}
		if !found || d < bestD || (d == bestD && it.Class > best.Class) {
			best, bestD, found = it, d, true
		}
	}
	return best, bestD, found
}

func (s *scorer) tally(matched map[int]int, nearFound []int) RunScore {
	rs := RunScore{Claims: len(s.st), AnswerBlock: s.in.AnswerBlock}
	for _, c := range s.st {
		rs.Scored = append(rs.Scored, c.ScoredClaim)
		switch c.Outcome {
		case Duplicate:
			rs.Duplicates++
		case Ignored:
			rs.Ignored++
		case PendingOutcome:
			rs.Pending++
		}
		switch supports[c.Outcome] {
		case 1:
			rs.Supported++
			if c.Outcome == AdjudicatedIndirect {
				rs.SupportedIndirect++
			}
		case -1:
			rs.Unsupported++
		}
		outside := c.Outcome == AdjudicatedSupported || c.Outcome == AdjudicatedIndirect
		if c.Outcome == SupportedNear {
			for _, it := range s.items {
				if it.Asset.ID == c.Asset {
					outside = it.Class == Accepted
				}
			}
		}
		if outside {
			rs.SupportedOutsideKy++
		}
	}
	for ji, it := range s.items {
		if it.Class != Expected {
			continue
		}
		rs.ItemsExpected++
		labelled := it.Label != "" && it.Label != LabelUnclear && it.Label != LabelUndetermined
		if labelled {
			rs.VerdictLabelled++
		}
		k, isKnown := it.Asset.Reachability.(groundtruth.Known)
		if s.in.Track == suitee.TrackDeps && isKnown {
			if k.Reachable {
				rs.ReachExpected++
			} else {
				rs.UnreachExpected++
			}
		}
		ci, found := matched[ji]
		if !found {
			continue
		}
		rs.ItemsFound++
		rs.Found = append(rs.Found, it.Asset.ID)
		verdict := s.st[ci].Claim.Verdict
		if labelled {
			rs.VerdictScored++
			if verdict == it.Label {
				rs.VerdictCorrect++
			}
		}
		if s.in.Track == suitee.TrackDeps && isKnown && verdict == LabelReachable {
			if k.Reachable {
				rs.ReachHit++
			} else {
				rs.FalseReachable++
			}
		}
	}
	rs.Near = slices.Clone(rs.Found)
	for _, ji := range nearFound {
		rs.Near = append(rs.Near, s.items[ji].Asset.ID)
	}
	rs.ItemsFoundNear = len(rs.Near)
	slices.Sort(rs.Found)
	slices.Sort(rs.Near)
	return rs
}
