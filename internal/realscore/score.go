package realscore

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/scanoss/crypto-benchmark/internal/agentscore"
	"github.com/scanoss/crypto-benchmark/internal/corpus"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

// place is where a claim points: a file of one dependency.
type place struct{ module, file string }

var purl = regexp.MustCompile(`^pkg:[a-z]+/`)

// component resolves a claim's component to a module of the entry. rest is
// what follows the module's name: the directory of a package inside it.
func (e *sourceIndex) component(c string) (module, rest string, ok bool) {
	c = strings.TrimPrefix(purl.ReplaceAllString(strings.TrimSpace(c), ""), "deps/")
	c, _, _ = strings.Cut(c, "?")
	c = strings.ReplaceAll(c, "%2F", "/")
	if i := strings.LastIndex(c, "@"); i > 0 {
		_, tail, _ := strings.Cut(c[i+1:], "/")
		c = strings.TrimSuffix(c[:i]+"/"+tail, "/")
	}
	if e.Language == corpus.Java {
		if p := strings.Split(c, ":"); len(p) > 2 { // group:artifact:version
			c = p[0] + ":" + p[1]
		}
	}
	name := e.normal(c)
	for end := len(name); end > 0; end = strings.LastIndex(name[:end], "/") {
		if m, found := e.modules[name[:end]]; found {
			return m, strings.TrimPrefix(c[end:], "/"), true
		}
	}
	if e.Language == corpus.Java && !strings.ContainsAny(c, "/:") { // the artifact alone
		var hits []string
		for n, m := range e.modules {
			if strings.HasSuffix(n, "/"+name) {
				hits = append(hits, m)
			}
		}
		if len(hits) == 1 {
			return hits[0], "", true
		}
	}
	return "", "", false
}

func (e *sourceIndex) holds(module, file string) bool { return slices.Contains(e.files[file], module) }

// Go archives can report the path below the module host, for example
// a/sub@v2/c.go inside x.org/a/sub@v2. Check the full prefix against
// the indexed source directory. Never match an arbitrary suffix or basename.
func (e *sourceIndex) goArchiveFile(module, component, file string) (string, bool) {
	if e.Language != corpus.Go {
		return "", false
	}
	archive := e.archives[e.normal(module)]
	_, version, ok := strings.Cut(archive, "@")
	if !ok {
		return "", false
	}
	name := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(component), "pkg:golang/"), "deps/")
	name, _, _ = strings.Cut(name, "?")
	name = strings.ReplaceAll(name, "%2F", "/")
	name, supplied, pinned := strings.Cut(name, "@")
	if !strings.EqualFold(name, module) || (pinned && supplied != version) {
		return "", false
	}
	// The API can lowercase the module. Versions and file names retain case.
	_, prefix, ok := strings.Cut(module, "/")
	dir, tail, hasVersion := strings.Cut(file, "@")
	if !ok || !hasVersion || !strings.EqualFold(dir, prefix) {
		return "", false
	}
	rel, ok := strings.CutPrefix(tail, version+"/")
	return rel, ok && e.holds(module, rel)
}

// locate finds the dependency file a claim names.
func (e *sourceIndex) locate(c suitee.Claim) (place, bool) {
	file := strings.TrimPrefix(c.File, "deps/")
	if i := strings.Index(file, "site-packages/"); i >= 0 {
		file = file[i+len("site-packages/"):]
	}
	if file == "" || strings.HasPrefix(file, "app/") {
		return place{}, false
	}
	if strings.Contains(file, "@") { // <module>@<version>/<file>
		if m, rest, ok := e.component(file); ok && e.holds(m, rest) {
			return place{m, rest}, true
		}
	}
	if c.Component != "" {
		if m, rest, ok := e.component(c.Component); ok {
			for _, f := range []string{file, path.Join(rest, file)} {
				if e.holds(m, f) {
					return place{m, f}, true
				}
			}
			if source, ok := e.goArchiveFile(m, c.Component, file); ok {
				return place{m, source}, true
			}
			// The path repeats the module's name.
			if m2, rest, ok := e.component(file); ok && m2 == m && e.holds(m, rest) {
				return place{m, rest}, true
			}
			return place{}, false
		}
	}
	if m, rest, ok := e.component(file); ok && e.holds(m, rest) {
		return place{m, rest}, true
	}
	// The original scorer also took this path when a named component
	// failed to resolve. The audit disables only that case.
	if ms := e.files[file]; len(ms) == 1 && (c.Component == "" || !e.rejectUnresolvedNames) {
		return place{ms[0], file}, true
	}
	return place{}, false
}

// Python and Java cryptographic libraries: their own code is not in the key.
var cryptoLibrary = regexp.MustCompile(`(?i)^(cryptography|pycryptodomex?|pycrypto|pynacl|rsa|ecdsa|pyopenssl|org\.bouncycastle:.*|org\.conscrypt:.*|com\.google\.crypto\.tink:.*|software\.amazon\.cryptools:.*|net\.i2p\.crypto:.*)$`)

func (e *Entry) ignored(p place) bool {
	if e.Language != corpus.Go {
		return cryptoLibrary.MatchString(p.module)
	}
	dir := path.Dir(p.file)
	if dir == "." {
		dir = ""
	}
	return !e.packages[strings.TrimSuffix(p.module+"/"+dir, "/")]
}

func overlap(c suitee.Claim, from, to int) bool {
	return c.Start > 0 && c.End-c.Start < suitee.MaxClaimSpan && c.Start <= to && from <= c.End
}

func share(a, b agentscore.FamilySet) bool {
	for f := range a {
		if b[f] {
			return true
		}
	}
	return false
}

// Hit is what a run's answer says about one item.
type Hit struct {
	Named, NamedRight bool // a claim has its module, file and algorithm family; with the right verdict
	Exact, ExactRight bool // its lines overlap too
}

type Score struct {
	Hits                            []Hit // by item
	Claims, Supported, InCryptoFile int   // of the claims that are not ignored
	Unsupported, Ignored, Unlocated int
}

// Score matches the claims of one answer to the items, one to one. Claims with
// the right verdict are taken first.
func (e *Entry) Score(claims []suitee.Claim) Score {
	s := Score{Hits: make([]Hit, len(e.Items))}
	places := make([]place, len(claims))
	fams := make([]agentscore.FamilySet, len(claims))
	for i, c := range claims {
		if strings.HasPrefix(c.File, "app/") {
			s.Ignored++
			continue
		}
		p, ok := e.locate(c)
		switch {
		case !ok:
			s.Unlocated++
			s.Claims++
			s.Unsupported++
			continue
		case e.ignored(p):
			s.Ignored++
			continue
		}
		places[i], fams[i] = p, agentscore.Families(c.Algorithm)
		s.Claims++
		spans := e.calls[p.module+"\n"+p.file]
		if len(spans) > 0 {
			s.InCryptoFile++
		}
		if slices.ContainsFunc(spans, func(x span) bool { return overlap(c, x.from, x.to) }) {
			s.Supported++
		} else {
			s.Unsupported++
		}
	}
	// Claims on an item's lines are assigned first, so exact is a part of named.
	used := make([]bool, len(claims))
	assign := func(ok func(Item, suitee.Claim) bool, set func(*Hit, bool)) {
		for _, right := range []bool{true, false} {
			for i, it := range e.Items {
				for j, c := range claims {
					if s.Hits[i].Named || used[j] || places[j] != (place{it.Module, it.File}) || !share(fams[j], it.families) ||
						(c.Verdict == it.Label) != right || !ok(it, c) {
						continue
					}
					used[j] = true
					set(&s.Hits[i], right)
				}
			}
		}
	}
	assign(func(it Item, c suitee.Claim) bool { return overlap(c, it.Lines[0], it.Lines[1]) },
		func(h *Hit, right bool) { *h = Hit{true, right, true, right} })
	assign(func(it Item, c suitee.Claim) bool { return !e.onOpenSite(c, it) },
		func(h *Hit, right bool) { h.Named, h.NamedRight = true, right })
	return s
}

// onOpenSite reports whether c, a claim in it's file, points at an
// undetermined site: such a claim is about that use and not about it.
func (e *Entry) onOpenSite(c suitee.Claim, it Item) bool {
	return slices.ContainsFunc(e.open, func(o Item) bool {
		return o.Module == it.Module && o.File == it.File && overlap(c, o.Lines[0], o.Lines[1])
	})
}
