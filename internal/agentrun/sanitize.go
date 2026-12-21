package agentrun

import (
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strings"
)

type Sanitizer struct{ r *strings.Replacer }

// NewSanitizer takes (path, placeholder) pairs. A path is replaced under its
// symlink-resolved name too, and longer paths win over their prefixes, so a
// workdir inside the home directory reads <workdir>, not <home>/...
//
// An agent may also name a directory by its slug, the path with every
// character that is not a letter or a digit turned into a dash (Claude Code
// stores large tool outputs under such a name), so the slug is replaced too.
// A pair whose first element is not an absolute path is a word, replaced as
// it stands: the user's name, which a file listing prints as the owner.
func NewSanitizer(pairs ...[2]string) Sanitizer {
	var all [][2]string
	for _, p := range pairs {
		if p[0] == "" {
			continue
		}
		if !filepath.IsAbs(p[0]) {
			all = append(all, p)
			continue
		}
		names := []string{p[0]}
		if abs, err := filepath.Abs(p[0]); err == nil && abs != p[0] {
			names = append(names, abs)
		}
		if real, err := filepath.EvalSymlinks(p[0]); err == nil && real != p[0] {
			names = append(names, real)
		}
		for _, name := range names {
			all = append(all, [2]string{name, p[1]})
			if slug := pathSlug(name); len(slug) >= minSlug {
				all = append(all, [2]string{slug, p[1]})
			}
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return len(all[i][0]) > len(all[j][0]) })
	var args []string
	for _, p := range all {
		args = append(args, p[0], p[1])
	}
	return Sanitizer{strings.NewReplacer(args...)}
}

// minSlug keeps the slug of a very short path, which ordinary text could
// contain, out of the replacements.
const minSlug = 10

func pathSlug(path string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, path)
}

func (s Sanitizer) String(v string) string { return s.r.Replace(v) }
func (s Sanitizer) Bytes(v []byte) []byte  { return []byte(s.r.Replace(string(v))) }

func homeDir() string {
	h, _ := os.UserHomeDir()
	return h
}

// userName is the account's name, or empty when it is too short to replace
// without touching ordinary text.
func userName() string {
	u, err := user.Current()
	if err != nil || len(u.Username) < 4 {
		return ""
	}
	return u.Username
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
