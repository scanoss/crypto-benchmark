package agentscore

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

// VerifyInventories checks each recorded digest before scoring. A directory
// left by an older scan must not supply a different inventory for the report.
func VerifyInventories(runs []Run, dir string) error {
	digests := map[string]string{}
	for _, r := range runs {
		ref := r.Record.Inventory
		if ref == nil {
			continue
		}
		entry := r.Key().Entry
		digest, ok := digests[entry]
		if !ok {
			data, err := os.ReadFile(filepath.Join(dir, entry+".json"))
			if err != nil {
				return fmt.Errorf("inventory for %s: %w", entry, err)
			}
			digest = fmt.Sprintf("%x", sha256.Sum256(data))
			digests[entry] = digest
		}
		if digest != ref.SHA256 {
			return fmt.Errorf("inventory for %s differs from the file served to the agent in %v", entry, r.Key())
		}
	}
	return nil
}
