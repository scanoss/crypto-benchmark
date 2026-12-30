package agentscore

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/scanoss/crypto-benchmark/internal/suitee"
)

func TestVerifyInventories(t *testing.T) {
	dir := t.TempDir()
	data := []byte("{}")
	r := Run{Record: suitee.Record{RunKey: suitee.RunKey{Entry: "one"}}}
	if err := VerifyInventories([]Run{r}, dir); err != nil {
		t.Fatal(err)
	}
	r.Record.Inventory = &suitee.InventoryRef{SHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
	if err := VerifyInventories([]Run{r}, dir); err == nil {
		t.Fatal("missing inventory passed")
	}
	if err := os.WriteFile(filepath.Join(dir, "one.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := VerifyInventories([]Run{r, r}, dir); err != nil {
		t.Fatal(err)
	}
	other := r
	other.Record.Inventory = &suitee.InventoryRef{SHA256: "wrong"}
	if err := VerifyInventories([]Run{r, other}, dir); err == nil {
		t.Fatal("mixed inventories passed")
	}
}
