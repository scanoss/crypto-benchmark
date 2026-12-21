package agentrun

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Sanitizer struct{ r *strings.Replacer }

// NewSanitizer takes (path, placeholder) pairs. A path is replaced under its
// symlink-resolved name too, and longer paths win over their prefixes, so a
// workdir inside the home directory reads <workdir>, not <home>/...
func NewSanitizer(pairs ...[2]string) Sanitizer {
	var all [][2]string
	for _, p := range pairs {
		if p[0] == "" {
			continue
		}
		all = append(all, p)
		if abs, err := filepath.Abs(p[0]); err == nil && abs != p[0] {
			all = append(all, [2]string{abs, p[1]})
		}
		if real, err := filepath.EvalSymlinks(p[0]); err == nil && real != p[0] {
			all = append(all, [2]string{real, p[1]})
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return len(all[i][0]) > len(all[j][0]) })
	var args []string
	for _, p := range all {
		args = append(args, p[0], p[1])
	}
	return Sanitizer{strings.NewReplacer(args...)}
}

func (s Sanitizer) String(v string) string { return s.r.Replace(v) }
func (s Sanitizer) Bytes(v []byte) []byte  { return []byte(s.r.Replace(string(v))) }

func homeDir() string {
	h, _ := os.UserHomeDir()
	return h
}

// ShellQuote joins argv into one line a shell reads back as the same words.
func ShellQuote(argv []string) string {
	q := make([]string, len(argv))
	for i, a := range argv {
		q[i] = quote(a)
	}
	return strings.Join(q, " ")
}

func quote(a string) string {
	if a != "" && strings.Trim(a, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_./:=@%+,-") == "" {
		return a
	}
	return "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
}
