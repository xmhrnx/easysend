package transfer

import (
	"easysend/internal/diag"
	"encoding/json"
	"os"
	"path/filepath"
)

const historyLimit = 300

// save writes the finished transfers to the history file. Saves run one
// at a time and replace the file whole, so a crash or two transfers
// finishing at once can't leave it half written (which loses the
// history: NewRegistry skips a file it can't read).
func (r *Registry) save() {
	r.saveMu.Lock()
	defer r.saveMu.Unlock()
	list := r.List()
	var keep []Transfer
	for _, t := range list {
		if t.Status.Finished() {
			keep = append(keep, t)
		}
	}
	if len(keep) > historyLimit {
		keep = keep[:historyLimit]
	}
	if err := writeFile(r.path, keep); err != nil {
		diag.Logf("history: %v", err)
	}
}

func writeFile(path string, list []Transfer) error {
	data, err := json.Marshal(list)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
