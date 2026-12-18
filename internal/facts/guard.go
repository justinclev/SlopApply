package facts

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Guard compares a bank about to be saved with the one on disk and lists
// every change that would lose or alter something the user already has:
// a removed fact, a changed confirmed fact, or a confirmed fact set back to
// unconfirmed. Adding facts, and editing facts that are still unconfirmed, is
// always allowed. A save that lists problems must not go ahead unless the user
// asked for that exact change.
func Guard(old, next Bank) []string {
	nowByID := map[string]Fact{}
	for _, f := range next.Facts {
		nowByID[f.ID] = f
	}
	var ps []string
	for _, o := range old.Facts {
		n, ok := nowByID[o.ID]
		switch {
		case !ok:
			ps = append(ps, fmt.Sprintf("%s would be removed from the fact bank.", o.ID))
		case o.Confirmed && !n.Confirmed:
			ps = append(ps, fmt.Sprintf("%s is confirmed, and this change would unconfirm it.", o.ID))
		case o.Confirmed && !sameApartFromNewCategory(o, n):
			ps = append(ps, fmt.Sprintf("%s is confirmed, and this change would alter it.", o.ID))
		}
	}
	return ps
}

// Backup copies the saved fact bank into backups/ before it is replaced, so
// an earlier version can always be recovered. It does nothing if there is no
// saved bank yet. It returns the path written.
func Backup(dir string) (string, error) {
	src := filepath.Join(dir, FileName)
	in, err := os.Open(src)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer in.Close()
	bdir := filepath.Join(dir, "backups")
	if err := os.MkdirAll(bdir, 0o700); err != nil {
		return "", err
	}
	dst := filepath.Join(bdir, "facts-"+time.Now().UTC().Format("20060102-150405.000000")+".yaml")
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return "", err
	}
	return dst, out.Close()
}

// sameApartFromNewCategory is true if the facts are identical, or differ only
// in a category being set where there was none. A category is layout, not a
// claim, so giving a skill one is not a change to what it says.
func sameApartFromNewCategory(old, next Fact) bool {
	if old.Category == "" {
		next.Category = ""
	}
	return next == old
}
