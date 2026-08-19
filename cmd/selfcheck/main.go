package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	selfCheck := flag.Bool(`self-check`, false, `run offline self-check`)
	dataDir := flag.String(`data-dir`, `./hwj-data`, `data directory to check`)
	flag.Parse()
	_ = selfCheck

	ok, errMsg := check(*dataDir)
	result := map[string]any{
		`ok`:         ok,
		`service`:    `hwj-macgo-0021`,
		`data_dir`:   *dataDir,
		`checked_at`: time.Now(),
	}
	if !ok {
		result[`error`] = errMsg
	}
	_ = json.NewEncoder(os.Stdout).Encode(result)
	if !ok {
		os.Exit(1)
	}
}

func check(dataDir string) (bool, string) {
	if dataDir == `` {
		return false, `data directory is empty`
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return false, fmt.Sprintf(`create data dir: %v`, err)
	}
	probe := filepath.Join(dataDir, `.selfcheck`)
	if err := os.WriteFile(probe, []byte(`ok`), 0o600); err != nil {
		return false, fmt.Sprintf(`write probe: %v`, err)
	}
	if err := os.Remove(probe); err != nil {
		return false, fmt.Sprintf(`remove probe: %v`, err)
	}
	return true, ``
}
