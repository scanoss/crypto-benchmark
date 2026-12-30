package agentscore

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// JudgeMeta is judge.json: what adjudicated the run set. A run set is
// adjudicated by one configuration.
type JudgeMeta struct {
	Model        string `json:"model"`
	Effort       string `json:"effort"`
	PromptSHA256 string `json:"prompt_sha256"`
}

// JudgeOptions are the flags of agent-judge.
type JudgeOptions struct {
	Model, Effort string
	Parallel      int
	DryRun        bool
}

// JudgeSummary says what a JudgeRunSet call found and did.
type JudgeSummary struct {
	Groups, Claims int // pending, to adjudicate
	SampleClaims   int // ground-truth sample claims to judge
	Judged         int
	Failed         []Group
	AlreadyDecided int // table rows before the call
}

func (s JudgeSummary) String() string {
	return fmt.Sprintf("%d pending claims in %d groups, %d ground-truth sample claims to judge", s.Claims, s.Groups, s.SampleClaims)
}

// JudgeRunSet adjudicates every pending claim of a run set and judges the
// ground-truth agreement sample, then writes adjudication.tsv,
// judge-agreement.tsv and judge.json. It is safe to rerun: claims already in
// the table, and sample claims already judged, are skipped.
func JudgeRunSet(ctx context.Context, env *Env, rs RunSet, adj Adjudicator, in JudgeInput, opts JudgeOptions) (JudgeSummary, error) {
	var sum JudgeSummary
	tablePath := filepath.Join(rs.Dir, AdjudicationFile)
	table, err := ReadTable(tablePath)
	if err != nil {
		return sum, err
	}
	sum.AlreadyDecided = table.Len()
	env.Table = table
	results, err := env.ScoreAll(rs)
	if err != nil {
		return sum, err
	}
	agreePath := filepath.Join(rs.Dir, AgreementFile)
	agree, err := ReadAgreement(agreePath)
	if err != nil {
		return sum, err
	}

	pending := Pending(results)
	for _, g := range pending {
		sum.Claims += len(g.Claims)
	}
	sum.Groups = len(pending)

	judged := map[claimKey]bool{}
	for _, r := range agree {
		if r.Sample == SampleGroundTruth && r.Judge != "" {
			judged[r.key()] = true
		}
	}
	var repoResults []RunResult
	for _, res := range results {
		if res.Run.Record.Track == suitee.TrackRepo {
			repoResults = append(repoResults, res)
		}
	}
	sample := GroundTruthClaims(rs.ID, repoResults, SampleSize)
	toJudge := map[claimKey]GroupClaim{}
	for _, g := range pending {
		for _, c := range g.Claims {
			toJudge[keyOf(g.Entry, g.Question, suitee.Claim{File: g.File, Start: c.Start, End: c.End, Algorithm: c.Algorithm})] = c
		}
	}
	for k, c := range sample {
		if !judged[k] {
			toJudge[k] = c
			sum.SampleClaims++
		}
	}
	groups := groupClaims(toJudge)
	if opts.DryRun {
		return sum, nil
	}
	if len(groups) == 0 {
		return sum, writeJudgeOutputs(rs, table, agree, nil, opts, in, false)
	}

	meta := JudgeMeta{Model: opts.Model, Effort: opts.Effort, PromptSHA256: in.PromptSHA256()}
	if err := checkJudgeMeta(rs.Dir, meta, table.Len() > 0); err != nil {
		return sum, err
	}
	res := Judge(ctx, groups, adj, opts.Parallel, in)
	sum.Failed = res.Failed
	var newAgree []AgreementRow
	for _, v := range res.Verdicts {
		sum.Judged++
		if v.Claim.Sample {
			newAgree = append(newAgree, AgreementRow{
				Sample: SampleGroundTruth, Entry: v.Group.Entry, Question: v.Group.Question, File: v.Group.File,
				Start: v.Claim.Start, End: v.Claim.End, Algorithm: v.Claim.Algorithm,
				Reference: VerdictSupported, Judge: v.Result, Reason: v.Reason,
			})
			continue
		}
		table.Set(Row{v.Group.Entry, v.Group.Question, v.Group.File, v.Claim.Start, v.Claim.End, v.Claim.Algorithm, v.Result, v.Reason})
	}
	if err := ctx.Err(); err != nil {
		return sum, err
	}
	return sum, writeJudgeOutputs(rs, table, agree, newAgree, opts, in, true)
}

func checkJudgeMeta(dir string, meta JudgeMeta, haveRows bool) error {
	data, err := os.ReadFile(filepath.Join(dir, JudgeMetaFile))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var old JudgeMeta
	if err := json.Unmarshal(data, &old); err != nil {
		return fmt.Errorf("agentscore: %s: %w", JudgeMetaFile, err)
	}
	if haveRows && old != meta {
		return fmt.Errorf("agentscore: %s was adjudicated with model %q, effort %q, prompt %.12s; this call has model %q, effort %q, prompt %.12s. Use one configuration per run set",
			dir, old.Model, old.Effort, old.PromptSHA256, meta.Model, meta.Effort, meta.PromptSHA256)
	}
	return nil
}

// writeJudgeOutputs writes the table, the sample file and the metadata. The
// second sample is drawn from the final table; rows a person already filled
// stay.
func writeJudgeOutputs(rs RunSet, table Table, old, fresh []AgreementRow, opts JudgeOptions, in JudgeInput, writeMeta bool) error {
	if err := table.Write(filepath.Join(rs.Dir, AdjudicationFile)); err != nil {
		return err
	}
	rows := map[[2]any]AgreementRow{}
	put := func(r AgreementRow) { rows[[2]any{r.Sample, r.key()}] = r }
	for _, r := range old {
		put(r)
	}
	for _, r := range fresh {
		if prev, ok := rows[[2]any{r.Sample, r.key()}]; ok {
			r.Second, r.Human = prev.Second, prev.Human
		}
		put(r)
	}
	pickedSecond := map[claimKey]bool{}
	for _, r := range SecondSample(rs.ID, table, SampleSize/2) {
		pickedSecond[r.key()] = true
		if prev, ok := rows[[2]any{r.Sample, r.key()}]; ok {
			r.Second, r.Human = prev.Second, prev.Human
		}
		put(r)
	}
	for id, r := range rows {
		if r.Sample != SampleSecond {
			continue
		}
		if t, ok := table.rows[r.key()]; ok {
			r.Judge, r.Reason = t.Verdict, t.Reason
			rows[id] = r
		}
		if !pickedSecond[r.key()] && r.Second == "" && r.Human == "" {
			delete(rows, id)
		}
	}
	out := make([]AgreementRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, r)
	}
	if err := WriteAgreement(filepath.Join(rs.Dir, AgreementFile), out); err != nil {
		return err
	}
	if !writeMeta {
		return nil
	}
	meta, err := json.MarshalIndent(JudgeMeta{Model: opts.Model, Effort: opts.Effort, PromptSHA256: in.PromptSHA256()}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(rs.Dir, JudgeMetaFile), append(meta, '\n'), 0o644)
}
