package scan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Cached is a whole-atlas snapshot. Per-project invalidation is not possible
// cheaply — a directory's mtime does not change when a nested file is edited,
// so proving a project is unchanged costs the same walk as rescanning it.
// A timestamped snapshot with an explicit refresh is the honest trade.
type Cached struct {
	Root      string    `json:"root"`
	ScannedAt time.Time `json:"scannedAt"`
	Projects  []Project `json:"projects"`
}

// Age reports how stale the snapshot is.
func (c Cached) Age() time.Duration { return time.Since(c.ScannedAt) }

func cachePath(root string) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(dir, "heft", hex.EncodeToString(sum[:8])+".json"), nil
}

// Load returns the cached scan for root, or ok=false if there is none.
func Load(root string) (Cached, bool) {
	path, err := cachePath(root)
	if err != nil {
		return Cached{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Cached{}, false
	}
	var c Cached
	if json.Unmarshal(data, &c) != nil || c.Root != root || len(c.Projects) == 0 {
		return Cached{}, false
	}
	return c, true
}

// Save writes the snapshot. A cache write failure is never fatal: the tool
// works without it, just slower.
func Save(root string, projects []Project) {
	path, err := cachePath(root)
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(path), 0o755) != nil {
		return
	}
	data, err := json.Marshal(Cached{Root: root, ScannedAt: time.Now(), Projects: projects})
	if err != nil {
		return
	}
	os.WriteFile(path, data, 0o644)
}
