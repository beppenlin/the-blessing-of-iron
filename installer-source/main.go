// Ferrum Reclamation — reversible cumulative infantry installer.
package main

import (
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const catalogueSHA = "788e2550ef6c96818a9b69184fb498011bdd791b373d0cea7f8574220c413a4f"

type meshAsset struct{ level, filename, native, modded string }

var meshAssets = []meshAsset{
	{"LOD0", "439d32b70a82cfc5df28961e46c86322.bundle", "2bb97dd42cb9022f06f0c082c5eb2a474d421eefd84d8bf1c870d97425494cec", "9b2a205f8c0ff1a9a9c8889831477c91287553dac6a2a130e315f4fd2d10c28f"},
	{"LOD1", "e44458fb0cc6b4933aa1d08b73346e24.bundle", "37d09703dd9b34d61f0d320ff76f9f330165f9962d3d80c3d831a4672b8f7e2b", "b43bcca14f16e2e24e826d8a993ad5c99c4375f136f915e644c0ce551bb86025"},
	{"LOD2", "4b9394dde30957e08ad8512923ccc6de.bundle", "a799d68c965860feb4d46f51b7cc95845fa2ccc69369b3d436b9c5b372d97929", "43f01ef566057051fb9d8c48c9c0122981ce7cf2c63f6bbd64f344f83be33df6"},
	{"LOD3", "afbf0bd2d6ff7273654920eda65b5cb8.bundle", "508dc0a09d338755f540fcaaf58ee57f52b2893289cc1d705bd3f85c8a1116d4", "0157dcc67bc246185b80b1d0e25cdb68a329f5595e0f86ebce3fde2bc235c079"},
	{"LOD4", "122e7c32307a6d15860247e00ac38c91.bundle", "12ae775b6ccdaa34bd9434a37a8f271e5c21f754cfbc7d8f8f0b6178b7ab9ae4", "d509efa73fa18d340b6f15042b8143d03e0330152af0cfaaa3d7abba94695203"},
	{"LOD5", "679c1773fe5832dae1e100048ed2922a.bundle", "a527b0236a1987a3128fb8b4af5fbbf36ebf77bcc347860ff7e364cfdc11ecdc", "51a098f363c2cca355d12f9453d57bed61375fc10aae9ec100f16d53cbb4fa1f"},
}

var rc1Assets = map[string]string{
	"LOD0": "2fc73ac438e61ebca1d6dd09febf984d680ad2e9e7a44694e26412ba66cfa342",
	"LOD1": "639fe807d8bc9473bcf2974c6de17a523fbd8ba4d956decc6ca15b8fedb0f1a3",
	"LOD3": "9780457e9a45dd1f4ade8dac1fbd24008574d9d77522df8e8130930bfcf35572",
	"LOD4": "4d8bff50b2c200be6d369a54f3511006568ef3e4b0f13f2c6aefddc9096945d1",
	"LOD5": "1ddf688641870dc7c90337e86269dba009e1c27fc4cd4d8b1f095d546cb81f5b",
}

var rc3Assets = map[string]string{
	"LOD0": "344d89cd460630c3f7d01e9dcc835bafccc7150e643cd35349947bb0a8f7db9c",
	"LOD1": "5eb2edf592b94f157367ded7875e7a7584933ecfad1395975fd9355b5b639879",
	"LOD2": "28aaeedb0c5d410ab002dd7573b5a033ba83d8820ca6909036a238f9aeeb4e7b",
	"LOD3": "de76d0857a6f019b574c40be31b63f3f006015aa1f19c917071be564282f4a22",
	"LOD4": "d12a97ca966064d269c4ae3d9924fd33e7b6b1156ca7ae372964a033ca2580c7",
	"LOD5": "492d650fa4a76f13eb0fb3478b8a2820dc336e52fa669bac0bbe6acfc8ff0181",
}

var rc4Assets = map[string]string{
	"LOD0": "95fa18e3f86b5b0549510b7d098334701d138bb92f3e09f60740318f5eec84c7",
	"LOD1": "f9c8fa484d741d34311917c9432a7c0865e3133b66b0054c5b148ebe10271275",
	"LOD2": "738590d3b05ba06b056efd85ae5d78a7b8245a61b5612fa3fc23279eb990bb6a",
	"LOD3": "b61e583e1bb4f0896f93f530c713860debffe32b4492287e8d5a0937caae605d",
	"LOD4": "a70a323da7d108fc7b930943bbf0aa7b6a78599508eb703d17d58d1b9f39ddf0",
	"LOD5": "9e1c67dbf2bc590fdb9720d91d4042f76dbca2819a68547806a2465fff6b9296",
}

func fileSHA(path string) (string, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !fi.Mode().IsRegular() {
		return "", fmt.Errorf("expected a regular file at %s", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !os.SameFile(fi, opened) {
		return "", fmt.Errorf("file changed while opening %s", path)
	}
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func requireSHA(path, want string) error {
	actual, err := fileSHA(path)
	if err != nil {
		return err
	}
	if actual != want {
		return fmt.Errorf("%s has SHA-256 %s, expected %s", path, actual, want)
	}
	return nil
}

func exactDirectory(path string, create bool) error {
	if create {
		if err := os.Mkdir(path, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("expected a real directory at %s", path)
	}
	return nil
}

func filesClosed() error {
	running, err := gameRunning()
	if err != nil {
		return err
	}
	if running {
		return errors.New("Dawn of War IV is running. Exit the game normally, then retry.")
	}
	return nil
}

func inspectAssets(base string) ([]string, error) {
	if err := requireSHA(filepath.Join(base, "catalog_base.bin"), catalogueSHA); err != nil {
		return nil, fmt.Errorf("unsupported game catalogue: %w", err)
	}
	state := make([]string, len(meshAssets))
	for i, a := range meshAssets {
		h, err := fileSHA(filepath.Join(base, a.filename))
		if err != nil {
			return nil, err
		}
		if h != a.native && h != a.modded && h != rc1Assets[a.level] && h != rc3Assets[a.level] && h != rc4Assets[a.level] {
			return nil, fmt.Errorf("Unrecognized %s bundle, SHA-256 %s. Restore this file to the supported original before using this package.", a.level, h)
		}
		state[i] = h
	}
	return state, nil
}

func printStatus(state []string) {
	n := 0
	old := 0
	prior := 0
	continuity := 0
	for i, a := range meshAssets {
		label := "Original"
		if state[i] == a.modded {
			label = "Installed"
			n++
		} else if state[i] == rc1Assets[a.level] {
			label = "RC1 (upgrade available)"
			old++
		} else if state[i] == rc3Assets[a.level] {
			label = "RC2/RC3 (upgrade available)"
			prior++
		} else if state[i] == rc4Assets[a.level] {
			label = "RC4 (upgrade available)"
			continuity++
		}
		fmt.Printf("  %s   %s\n", a.level, label)
	}
	summary := "Mixed (recognized files)"
	if n == 0 && old == 0 && prior == 0 && continuity == 0 {
		summary = "Original"
	} else if n == 0 && prior == 0 && continuity == 0 && old == len(rc1Assets) {
		summary = "RC1 (upgrade available)"
	} else if n == 0 && prior == len(meshAssets) {
		summary = "RC2/RC3 (upgrade available)"
	} else if n == 0 && continuity == len(meshAssets) {
		summary = "RC4 (upgrade available)"
	} else if n == len(meshAssets) {
		summary = "Installed"
	}
	fmt.Printf("State: %s (%d of %d modded bundles)\n", summary, n, len(meshAssets))
}

func copyExact(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	closeErr := out.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(dst)
	}
	return err
}

func ensureBackup(src, dst, native, current string, install bool) error {
	err := requireSHA(dst, native)
	if err == nil {
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("cannot use backup: %w", err)
	}
	if current != native {
		return fmt.Errorf("verified native backup missing for %s; recover its original file from the same game build", filepath.Base(src))
	}
	if !install {
		return nil
	}
	// A backup becomes visible only after it is complete and verified.
	temp, err := os.CreateTemp(filepath.Dir(dst), ".backup-")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	in, err := os.Open(src)
	if err != nil {
		temp.Close()
		return err
	}
	_, err = io.Copy(temp, in)
	in.Close()
	if err == nil {
		err = temp.Sync()
	}
	closeErr := temp.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := requireSHA(name, native); err != nil {
		return err
	}
	return os.Rename(name, dst)
}

type plannedAsset struct {
	asset                            meshAsset
	before, after, live, undo, stage string
}

func prepare(work, base, backup, patchDir string, state []string, install bool) ([]plannedAsset, error) {
	var result []plannedAsset
	for i, a := range meshAssets {
		desired := a.native
		if install {
			desired = a.modded
		}
		if state[i] == desired {
			continue
		}
		live := filepath.Join(base, a.filename)
		item := plannedAsset{a, state[i], desired, live, filepath.Join(work, a.level+".undo"), filepath.Join(work, a.level+".new")}
		mode, err := os.Stat(live)
		if err != nil {
			return nil, err
		}
		// Preserve rollback bytes on the target filesystem, with a copy fallback.
		if err := os.Link(live, item.undo); err != nil {
			if err := copyExact(live, item.undo, mode.Mode().Perm()); err != nil {
				return nil, err
			}
		}
		if err := requireSHA(item.undo, item.before); err != nil {
			return nil, err
		}
		orig := filepath.Join(backup, a.filename)
		fmt.Printf("Preparing %s ...\n", a.level)
		if install {
			patch := filepath.Join(patchDir, a.level+".fdelta")
			if err := requireSHA(patch, patchHashes[a.level]); err != nil {
				return nil, fmt.Errorf("patch check failed: %w", err)
			}
			if err := applyDelta(orig, patch, item.stage); err != nil {
				return nil, fmt.Errorf("building %s: %w", a.level, err)
			}
		} else if err := copyExact(orig, item.stage, mode.Mode().Perm()); err != nil {
			return nil, err
		}
		if err := requireSHA(item.stage, desired); err != nil {
			return nil, err
		}
		if err := os.Chmod(item.stage, mode.Mode().Perm()); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, nil
}

// The private staging directory is reused after a process interruption. Only exact,
// known scratch names can be removed, after locking and recognizing every live target.
func clearWorkspace(work string) error {
	if err := exactDirectory(work, true); err != nil {
		return err
	}
	allowed := map[string]bool{}
	for _, a := range meshAssets {
		allowed[a.level+".undo"] = true
		allowed[a.level+".new"] = true
	}
	entries, err := os.ReadDir(work)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !allowed[e.Name()] || !e.Type().IsRegular() {
			return fmt.Errorf("unexpected entry in the installer staging directory: %s", e.Name())
		}
	}
	for _, e := range entries {
		if err := os.Remove(filepath.Join(work, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func restorePrevious(done []plannedAsset) error {
	var first error
	for i := len(done) - 1; i >= 0; i-- {
		it := done[i]
		err := requireSHA(it.live, it.after)
		if err == nil {
			err = requireSHA(it.undo, it.before)
		}
		if err == nil {
			err = os.Rename(it.undo, it.live)
		}
		if err == nil {
			err = requireSHA(it.live, it.before)
		}
		if err != nil && first == nil {
			first = err
		}
	}
	return first
}

type incompleteRollback struct{ cause error }

func (e incompleteRollback) Error() string { return e.cause.Error() }
func (e incompleteRollback) Unwrap() error { return e.cause }

func applyPrepared(items []plannedAsset, check, validateResult func() error) error {
	done := make([]plannedAsset, 0, len(items))
	rollback := func(cause error) error {
		if err := restorePrevious(done); err != nil {
			return incompleteRollback{fmt.Errorf("%v; rollback needs attention: %w. Keep the backups and staging directory, then run status", cause, err)}
		}
		return cause
	}
	for _, it := range items {
		if err := check(); err != nil {
			return rollback(err)
		}
		if err := requireSHA(it.live, it.before); err != nil {
			return rollback(err)
		}
		if err := os.Rename(it.stage, it.live); err != nil {
			return rollback(err)
		}
		done = append(done, it)
		if err := requireSHA(it.live, it.after); err != nil {
			return rollback(err)
		}
	}
	if err := validateResult(); err != nil {
		return rollback(err)
	}
	return nil
}

func installOrRestore(game, base string, install bool) error {
	if err := filesClosed(); err != nil {
		return err
	}
	if err := steamReady(game); err != nil {
		return err
	}
	if _, err := inspectAssets(base); err != nil {
		return err
	}
	root := filepath.Join(game, "FerrumReclamation-Backup")
	// Native bundle bytes are unchanged on 27144697 (depot-verified).
	// Reuse the original build-27088309 recovery directory, with per-file hash checks.
	backup := filepath.Join(root, "27088309")
	if err := exactDirectory(root, true); err != nil {
		return err
	}
	if err := exactDirectory(backup, true); err != nil {
		return err
	}
	lockpath := filepath.Join(root, "installer.lock")
	if fi, e := os.Lstat(lockpath); e == nil && !fi.Mode().IsRegular() {
		return fmt.Errorf("unexpected install lock file %s", lockpath)
	} else if e != nil && !errors.Is(e, os.ErrNotExist) {
		return e
	}
	lock, err := acquireInstallerLock(lockpath)
	if err != nil {
		return err
	}
	defer lock.Close()
	state, err := inspectAssets(base)
	if err != nil {
		return err
	}
	for i, a := range meshAssets {
		if err := ensureBackup(filepath.Join(base, a.filename), filepath.Join(backup, a.filename), a.native, state[i], install); err != nil {
			return err
		}
	}
	work := filepath.Join(base, ".ferrum-reclamation-27088309-work")
	if err := clearWorkspace(work); err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup && clearWorkspace(work) == nil {
			os.Remove(work)
		}
	}()
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	items, err := prepare(work, base, backup, filepath.Join(filepath.Dir(exe), "patches"), state, install)
	if err != nil {
		return err
	}
	check := func() error {
		if err := filesClosed(); err != nil {
			return err
		}
		if _, err := findGameDir(game); err != nil {
			return err
		}
		if err := steamReady(game); err != nil {
			return err
		}
		return requireSHA(filepath.Join(base, "catalog_base.bin"), catalogueSHA)
	}
	if err := check(); err != nil {
		return err
	}
	var final []string
	validate := func() error {
		var err error
		final, err = inspectAssets(base)
		if err != nil {
			return err
		}
		for i, a := range meshAssets {
			expected := a.native
			if install {
				expected = a.modded
			}
			if final[i] != expected {
				return fmt.Errorf("%s changed during final verification", a.level)
			}
		}
		return nil
	}
	if err := applyPrepared(items, check, validate); err != nil {
		var incomplete incompleteRollback
		cleanup = !errors.As(err, &incomplete)
		return err
	}
	printStatus(final)
	fmt.Printf("Recovery directory: %s\n", backup)
	return nil
}

func run(args []string) error {
	const usage = "Usage: FerrumReclamation status|install|restore [--game-dir PATH]"
	if len(args) == 0 {
		return errors.New(usage)
	}
	action := args[0]
	if action == "--help" || action == "-h" || action == "help" {
		fmt.Println(usage)
		return nil
	}
	if action != "status" && action != "install" && action != "restore" {
		return errors.New(usage)
	}
	cli := flag.NewFlagSet(action, flag.ContinueOnError)
	explicit := cli.String("game-dir", "", "path to the DawnOfWar4 game directory")
	if err := cli.Parse(args[1:]); err != nil {
		return err
	}
	if cli.NArg() != 0 {
		return errors.New(usage)
	}
	game, err := findGameDir(*explicit)
	if err != nil {
		return err
	}
	addressables := filepath.Join(game, "Addressables")
	base := filepath.Join(addressables, "Base")
	for _, dir := range []string{addressables, base} {
		if err := exactDirectory(dir, false); err != nil {
			return err
		}
	}
	fmt.Printf("Dawn of War IV build 27144697\nGame: %s\n", game)
	if action == "status" {
		state, err := inspectAssets(base)
		if err == nil {
			printStatus(state)
		}
		return err
	}
	return installOrRestore(game, base, action == "install")
}

func main() {
	if len(os.Args) == 1 {
		menu()
		return
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Ferrum Reclamation:", err)
		os.Exit(1)
	}
}
