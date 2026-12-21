package agentscore

import (
	"github.com/scanoss/crypto-benchmark/internal/groundtruth"
	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

type assetOpt func(*groundtruth.Asset)

func alg(name string, primitive groundtruth.Primitive) assetOpt {
	return func(a *groundtruth.Asset) { a.Algorithm, a.Primitive = name, primitive }
}

func params(p groundtruth.Parameters) assetOpt {
	return func(a *groundtruth.Asset) { a.Parameters = p }
}

func material(m groundtruth.MaterialType) assetOpt {
	return func(a *groundtruth.Asset) { a.MaterialType = m }
}

func anchor(start, end int) assetOpt {
	return func(a *groundtruth.Asset) { a.Anchors = append(a.Anchors, groundtruth.Lines{Start: start, End: end}) }
}

func dep(component string, reachable bool) assetOpt {
	return func(a *groundtruth.Asset) {
		a.Origin = groundtruth.Dependency{Component: component}
		a.Reachability = groundtruth.Known{Reachable: reachable, Depth: 2, Distance: 2}
	}
}

func asset(id, file string, start, end int, typ groundtruth.AssetType, opts ...assetOpt) groundtruth.Asset {
	a := groundtruth.Asset{
		ID: id, File: file, Lines: groundtruth.Lines{Start: start, End: end}, Type: typ,
		Origin: groundtruth.Project{}, Reachability: groundtruth.Unknown{},
	}
	for _, o := range opts {
		o(&a)
	}
	return a
}

func algAsset(id, file string, start, end int, name string, opts ...assetOpt) groundtruth.Asset {
	return asset(id, file, start, end, groundtruth.Algorithm, append([]assetOpt{alg(name, "")}, opts...)...)
}

func gtFile(entry string, assets ...groundtruth.Asset) groundtruth.File {
	return groundtruth.File{Entry: entry, Scope: groundtruth.Scope{Kind: groundtruth.Pool}, Assets: assets}
}

func claim(file string, start, end int, algorithm string) suitee.Claim {
	return suitee.Claim{File: file, Start: start, End: end, Algorithm: algorithm}
}

func withVerdict(c suitee.Claim, v string) suitee.Claim { c.Verdict = v; return c }

func mustKey(t interface {
	Helper()
	Fatal(...any)
}, track, question string, gt groundtruth.File, labels Labels) Key {
	t.Helper()
	k, err := BuildKey(track, question, gt, labels)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func itemIDs(items []Item) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.Asset.ID)
	}
	return out
}

func classOf(k Key, id string) Class {
	for _, it := range k.Items {
		if it.Asset.ID == id {
			return it.Class
		}
	}
	return Neither
}

func paramsHash(h string) groundtruth.Parameters { return groundtruth.Parameters{Hash: h} }

func keysOf[M ~map[string]bool](m M) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}
