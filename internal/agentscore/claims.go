package agentscore

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/prediction"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// workdirPlaceholder replaces the absolute path of the run's working
// directory in what agent-run records.
const workdirPlaceholder = "<workdir>"

var fenceLine = regexp.MustCompile("^\\s*```\\s*([A-Za-z0-9_-]*)\\s*$")

// fencedBlocks returns the bodies of the fenced code blocks of text, in
// order. A block opened and never closed runs to the end of the text.
func fencedBlocks(text string) []string {
	var blocks []string
	var cur []string
	open := false
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		m := fenceLine.FindStringSubmatch(line)
		switch {
		case m == nil && open:
			cur = append(cur, line)
		case m == nil:
		case open:
			blocks = append(blocks, strings.Join(cur, "\n"))
			open = false
		default:
			open, cur = true, nil
		}
	}
	if open {
		blocks = append(blocks, strings.Join(cur, "\n"))
	}
	return blocks
}

// ParseAnswer reads the claims of an agent's answer: the last fenced block
// that holds a JSON object with a "claims" array, else the last such object
// in the text. ok is false when there is none.
func ParseAnswer(answer string) (claims []suitee.Claim, ok bool) {
	blocks := fencedBlocks(answer)
	for i := len(blocks) - 1; i >= 0; i-- {
		if c, ok := decodeObject(blocks[i], "claims", decodeClaims); ok {
			return c, true
		}
	}
	objs := topLevelObjects(answer)
	for i := len(objs) - 1; i >= 0; i-- {
		if c, ok := decodeObject(objs[i], "claims", decodeClaims); ok {
			return c, true
		}
	}
	return nil, false
}

// decodeObject decodes text as one JSON object and hands the raw value of
// key, which must be an array, to f.
func decodeObject[T any](text, key string, f func([]json.RawMessage) T) (T, bool) {
	var zero T
	var obj map[string]json.RawMessage
	if err := json.NewDecoder(strings.NewReader(strings.TrimSpace(text))).Decode(&obj); err != nil {
		return zero, false
	}
	var items []json.RawMessage
	if err := json.Unmarshal(obj[key], &items); err != nil {
		return zero, false
	}
	return f(items), true
}

// topLevelObjects returns every JSON object in text that is not inside
// another one, by balancing braces outside strings.
func topLevelObjects(text string) []string {
	var out []string
	depth, start := 0, -1
	inStr, esc := false, false
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case inStr && esc:
			esc = false
		case inStr && c == '\\':
			esc = true
		case inStr && c == '"':
			inStr = false
		case inStr:
		case c == '"' && depth > 0:
			inStr = true
		case c == '{':
			if depth == 0 {
				start = i
			}
			depth++
		case c == '}' && depth > 0:
			depth--
			if depth == 0 {
				out = append(out, text[start:i+1])
			}
		}
	}
	return out
}

func decodeClaims(items []json.RawMessage) []suitee.Claim {
	claims := []suitee.Claim{}
	for _, raw := range items {
		var m map[string]json.RawMessage
		if err := json.Unmarshal(raw, &m); err != nil {
			continue
		}
		c := suitee.Claim{
			Component: strings.TrimSpace(textField(m["component"])),
			File:      normalizeClaimFile(textField(m["file"])),
			Algorithm: strings.TrimSpace(textField(m["algorithm"])),
			What:      strings.TrimSpace(textField(m["what"])),
			Verdict:   strings.ToLower(strings.TrimSpace(textField(m["verdict"]))),
		}
		c.Start, c.End = claimLines(m)
		if c.File == "" {
			c.Start, c.End = 0, 0
		}
		claims = append(claims, c)
	}
	return claims
}

func textField(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}

// claimLines reads the line range from whichever fields the agent used.
func claimLines(m map[string]json.RawMessage) (start, end int) {
	if raw, ok := m["lines"]; ok {
		if s, e, ok := linesOf(raw); ok {
			return s, e
		}
	}
	if raw, ok := m["line"]; ok {
		if s, e, ok := linesOf(raw); ok {
			return s, e
		}
	}
	s, sok := intOf(m["start_line"])
	e, eok := intOf(m["end_line"])
	switch {
	case sok && eok:
		return validRange(s, e)
	case sok:
		return validRange(s, s)
	case eok:
		return validRange(e, e)
	}
	return 0, 0
}

func validRange(s, e int) (int, int) {
	if s < 1 || e < s {
		return 0, 0
	}
	return s, e
}

var digits = regexp.MustCompile(`\d+`)

// linesOf reads [a, b], [a], a number, or a string such as "12-14".
func linesOf(raw json.RawMessage) (start, end int, ok bool) {
	var nums []int
	var arr []json.RawMessage
	var str string
	switch {
	case json.Unmarshal(raw, &arr) == nil:
		for _, el := range arr {
			n, ok := intOf(el)
			if !ok {
				return 0, 0, false
			}
			nums = append(nums, n)
		}
	case json.Unmarshal(raw, &str) == nil:
		for _, d := range digits.FindAllString(str, -1) {
			n, _ := strconv.Atoi(d)
			nums = append(nums, n)
		}
	default:
		n, ok := intOf(raw)
		if !ok {
			return 0, 0, false
		}
		nums = []int{n}
	}
	switch len(nums) {
	case 1:
		start, end = validRange(nums[0], nums[0])
	case 2:
		start, end = validRange(nums[0], nums[1])
	default:
		return 0, 0, false
	}
	return start, end, start != 0
}

// intOf reads a JSON number or a numeric string as an integer.
func intOf(raw json.RawMessage) (int, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return 0, false
	}
	var f float64
	if json.Unmarshal(raw, &f) == nil {
		return int(math.Round(f)), !math.IsNaN(f) && !math.IsInf(f, 0)
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		n, err := strconv.Atoi(strings.TrimSpace(s))
		return n, err == nil
	}
	return 0, false
}

// normalizeClaimFile turns the path an agent wrote into a path relative to
// the project (or dependency) root. A path that is absolute or leaves the
// root after cleaning has no location, and comes back empty.
func normalizeClaimFile(p string) string {
	p = strings.TrimSpace(strings.ReplaceAll(p, `\`, "/"))
	p = strings.TrimPrefix(p, "./")
	if rest, ok := strings.CutPrefix(p, workdirPlaceholder+"/"); ok {
		p = rest
	} else if p == workdirPlaceholder {
		p = ""
	}
	if p == "" {
		return ""
	}
	p = prediction.NormalizePath(p)
	if p == "." || p == ".." || strings.HasPrefix(p, "/") || strings.HasPrefix(p, "../") || winDrive.MatchString(p) {
		return ""
	}
	return p
}

var winDrive = regexp.MustCompile(`^[A-Za-z]:/`)

func fmtClaim(c suitee.Claim) string {
	return fmt.Sprintf("%s:%d-%d", c.File, c.Start, c.End)
}
