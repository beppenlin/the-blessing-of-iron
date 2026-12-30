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

// The backup namespace identifies stock bytes and stays fixed on compatible hotfixes.
const referenceBuild = "27447005"
const catalogueSHA = "801d14ffbcd79f026d674a36d74070871fe2d971ea0d26e85564c9c37f769681"
const catalogueVersionSHA = "725dc488a45ed4ea412bbfef77fd6b4490590a997cbfe7579a4dc164f05d3e66"

const painterFilename = "0c13b65c4922bf6fd75c900b87bd82dd.bundle"

type meshAsset struct{ level, filename, native, modded string }

var meshAssets = []meshAsset{
	{"LOD0", "439d32b70a82cfc5df28961e46c86322.bundle", "2bb97dd42cb9022f06f0c082c5eb2a474d421eefd84d8bf1c870d97425494cec", "09623eca138c4763500ea58ff8238f3006104b1044d4e5f725f3241612f77a5d"},
	{"LOD1", "e44458fb0cc6b4933aa1d08b73346e24.bundle", "37d09703dd9b34d61f0d320ff76f9f330165f9962d3d80c3d831a4672b8f7e2b", "a4bde3a2a725323f1131a645d021594327de10c2956c8d1a21b045edf8fa2c86"},
	{"LOD2", "4b9394dde30957e08ad8512923ccc6de.bundle", "a799d68c965860feb4d46f51b7cc95845fa2ccc69369b3d436b9c5b372d97929", "dcad06b5eb444792b9c55b8e194960e8974b0123f6ab4457a29797a8ab564322"},
	{"LOD3", "afbf0bd2d6ff7273654920eda65b5cb8.bundle", "508dc0a09d338755f540fcaaf58ee57f52b2893289cc1d705bd3f85c8a1116d4", "93e2b58ee8cef39fbc9e7db4b19c27df1747091ba8c665a586336119bd151600"},
	{"LOD4", "122e7c32307a6d15860247e00ac38c91.bundle", "12ae775b6ccdaa34bd9434a37a8f271e5c21f754cfbc7d8f8f0b6178b7ab9ae4", "8d427e5fee3e2ce14e12cae8b7a2c4da5ab651eb9bb546257710944ee8d8bb7c"},
	{"LOD5", "679c1773fe5832dae1e100048ed2922a.bundle", "a527b0236a1987a3128fb8b4af5fbbf36ebf77bcc347860ff7e364cfdc11ecdc", "e4480f849521e07375074259bd35f8d1ffdd37b8fd0a54197f30ead0ce0b24b9"},
	{"GorgonNear", "736ccc4ce9a25378f09ff279cbab993a.bundle", "fbe7bd019ab1c6f87b52a3d83076dc8c0f4120ff808ade615c42b4ebc4810eec", "fb33891721549e962c217a2102f12818df429389f03b8b77c132143e25889936"},
	{"GorgonFar", "b7d7e42ce965b001a1a74e07d79a84f5.bundle", "d835b66f9df18cc7a3e075bb4c304a9678887f288d068df5f078803c88d3d14c", "0921321e614c540c27c308271387dfc20ae52193bbc322108982583d9261f099"},
	{"GorgonPainter", painterFilename, "11d96ed5b66c1aef729ff41da93417826bed1b3b076f0820c59b889e6d479244", "9504b6b29fa56711996f0c7f0c2c1bd8d1b322c2ad8368b63b49081491a6af2b"},
}

// The six shared v1.1.0 and v1.1.1-rc1 models can be upgraded with verified originals.
var beforeGripFix = map[string]string{
	"LOD0": "3f8efa72965b8178c62a191579e23bb71c85ca9f7dbe58ee3f98215023d5fa40",
	"LOD1": "34b31cdb55c3249c88150435e93e126fbf714867f26bc9a1fdffafca3ff1518a",
	"LOD2": "5bd7f3e65811b028bcdbe94bf780fb05c01cd6c4618d861ce361f2c4a743fa81",
	"LOD3": "4ea2a452c3b76ae3497ba5b5364cd4a2d66c1aea7178e9e7d4815380ceac2e0e",
	"LOD4": "a17705cd8c8a57cdfdd6694de5d84633c864b6a98d0e4441a3939397b6233f9c",
	"LOD5": "147c28a6888fe46e9b5a561ada95029202c538e60082a0162437cb9f4c890df1",
}

// Private RC2 used the fitted hand with the original Assault orientation.
var beforeAngleFix = map[string]string{
	"LOD0": "242147030bde23d31964cc5ae7da8e26f845137396a6be00ac7eed7cf31b35e8",
	"LOD1": "ecedfdab453a9862ae19c60859edd83eae02f18269159047b60edc7c7d07023f",
	"LOD2": "29ce9415b7a9a85c210251d591b900b8e4adfdd274fa96fbaf165fb58024a486",
	"LOD3": "b4ef40cfdc475b117c198fb13966a705b87c86e70b5bff4cbb030df6e2d8cc2a",
	"LOD4": "d8a9e6eba45cbc0315eb4fc3fa2fbf6dadfb5be14a0282dada21d1d061b9d0fe",
	"LOD5": "31f60d5446d94a32b68c61f3174e16cc6d59386722cad2f8173cbbf4d514ef85",
}

var v100Assets = map[string]string{
	"LOD0": "64f0e71e0cca69726edbfb13740171d6c3fd43970f81dd1f19f185c56ae32811",
	"LOD1": "50efb34f425e643fc691ab367a358045828826cf312b43adc1650f506dbfe469",
	"LOD2": "d527f0f7e55dfb5d3f13d50d15c023fdeac19ed5c89d6b585905a33499b85ecb",
	"LOD3": "8c8ecd84e89106e9560acdd9281b7be965eb9c9f62dfce4429087cd8d5c7e356",
	"LOD4": "b5bb946902e44256acf531a78dc5f40021d9dcce0655288156ce52e8bb95e4b3",
	"LOD5": "0ee979e7241023f5e4adeaf5d595642c51bb2dc9c6e6e4a57fa2ead8349b58d3",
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

var rc5Assets = map[string]string{
	"LOD0": "9b2a205f8c0ff1a9a9c8889831477c91287553dac6a2a130e315f4fd2d10c28f",
	"LOD1": "b43bcca14f16e2e24e826d8a993ad5c99c4375f136f915e644c0ce551bb86025",
	"LOD2": "43f01ef566057051fb9d8c48c9c0122981ce7cf2c63f6bbd64f344f83be33df6",
	"LOD3": "0157dcc67bc246185b80b1d0e25cdb68a329f5595e0f86ebce3fde2bc235c079",
	"LOD4": "d509efa73fa18d340b6f15042b8143d03e0330152af0cfaaa3d7abba94695203",
	"LOD5": "51a098f363c2cca355d12f9453d57bed61375fc10aae9ec100f16d53cbb4fa1f",
}

var rc6Assets = map[string]string{
	"LOD0": "596b244bc8a34a6c2dd1e0b85795d470e1632a53dae798a3c7fb8628fe618d0f",
	"LOD1": "0245a7d0749aacae3a67d64f2765c31b0e7427ba94abc331a906805bde703dcc",
	"LOD2": "444b32f1b232d2af08efacd47fb683c399c8a452787b4f6e4fab4c1c5a7f8d83",
	"LOD3": "1193e3d6aedbe3daefdae531f334a1ae5d070ed601070329fd594fa82c894e2e",
	"LOD4": "cd29d93116c365a2a72cb3b00fbc37cc30833e94c21d2baa95bf92ae8fc12fd4",
	"LOD5": "14c5a1f02ed7b496f0a85a3bfa2d7f284f9f6c997e25fc101173c11ad3719fc8",
}

var rc7Assets = map[string]string{
	"LOD0": "33bc79a7c6cd412b304b8a33a233546bc1e96debea6a976c3397366f9c41ac23",
	"LOD1": "389b4da89463735c0d0d53d244a817afc0b34b8fa3714b1fccccf2954c50378b",
	"LOD2": "022d7d24d6e14747279b9f217b5b0a5f265d8d0b860ad4c0e5d10c981292c0fe",
	"LOD3": "d53d7e2f0714c7864b8de3dfcb05a78a7cc8b46c0d7e94ad34734db2d026855f",
	"LOD4": "5b8650dfd237cbfbc083e770c69f07a9232a0af4b190bcbcbf4166f06438b05b",
	"LOD5": "5d548597aa24ef41889bba009cf218bf88131ce0f43f10058e1821bcf595092e",
}

var rc8Assets = map[string]string{
	"LOD0": "bc623de564751b7e07ce2c1744e8398fb1d2c5f13e1ead1d3af2594af2dbbb58",
	"LOD1": "8f12607e0f25ee844a5079c5fea461fe7be9c17d41f0441164b9b95ca8e508f1",
	"LOD2": "90ebeb00aa539c8dbdc18b1f46b5e0ca892c49242e9d01fdbb0800b49640d36d",
	"LOD3": "bc7f421ce39e79c1dbf21c51144db9930ab5c0f3fa2550292c86fb445fcfa69b",
	"LOD4": "bde52fbc49d7dbcba989656c0df1989189c0e292a0576fc5cf86a9994ca6ae06",
	"LOD5": "064dacb7999f45e632f321f79eab185a9afdaeaad090e034bab92a5b34b39b5f",
}

var rc9Assets = map[string]string{
	"LOD0": "15a31274e6c55820d70f96cc4cf85ff07236592cc0d3e55a93c4d74413626910",
	"LOD1": "dbcdc7eb876cf8096d7adac4693a37263a130f24f6ad3c533ac0e5be24527c3f",
	"LOD2": "069994a2344a5a4ebed3e87b6dd3719bfd480bde91ac02127b561108b86519c0",
	"LOD3": "ff9748cca159c7ef69572148062f9030f1f9c603b294195273bb2623cc25d293",
	"LOD4": "dff7f4483c8750f663111af5da1bb4aeb5742c0ac8766c9c6bb7b368e48b6a59",
	"LOD5": "0a82daaf81be22907c8b33e0eede0eb5fbdab80c4ec6abafde0d430eae9f3b7c",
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

// A newer build may share Patch 2's complete data. Never accept a new
// catalogue or a different build in the middle of a transaction.
func checkBase(base, build string) error {
	game := filepath.Dir(filepath.Dir(base))
	if err := steamReady(game, build); err != nil {
		return err
	}
	for _, dir := range []string{filepath.Dir(base), base} {
		if err := exactDirectory(dir, false); err != nil {
			return err
		}
	}
	if err := requireSHA(filepath.Join(base, "catalog_base.bin"), catalogueSHA); err != nil {
		return fmt.Errorf("unsupported game catalogue. Check for an updated installer: %w", err)
	}
	if err := requireSHA(filepath.Join(base, "catalog_base.hash"), catalogueVersionSHA); err != nil {
		return fmt.Errorf("unsupported game catalogue hash. Check for an updated installer: %w", err)
	}
	return nil
}

func inspectAssets(base, build string) ([]string, error) {
	if err := checkBase(base, build); err != nil {
		return nil, err
	}
	state := make([]string, len(meshAssets))
	for i, a := range meshAssets {
		h, err := fileSHA(filepath.Join(base, a.filename))
		if err != nil {
			return nil, err
		}
		if h != a.native && h != a.modded && h != beforeAngleFix[a.level] && h != beforeGripFix[a.level] && h != v100Assets[a.level] && h != rc1Assets[a.level] && h != rc3Assets[a.level] && h != rc4Assets[a.level] && h != rc5Assets[a.level] && h != rc6Assets[a.level] && h != rc7Assets[a.level] && h != rc8Assets[a.level] && h != rc9Assets[a.level] {
			return nil, fmt.Errorf("Unrecognized %s bundle, SHA-256 %s. Restore this file to the supported original before using this package.", a.level, h)
		}
		state[i] = h
	}
	if err := checkBase(base, build); err != nil {
		return nil, err
	}
	return state, nil
}

func printStatus(state []string) {
	installed, original, predecessor, previousMeshes, rc2Meshes := 0, 0, 0, 0, 0
	for i, a := range meshAssets {
		label := "Earlier recognized release"
		switch {
		case state[i] == a.native:
			label = "Original"
			original++
			if _, ok := v100Assets[a.level]; !ok {
				predecessor++
			}
		case state[i] == a.modded:
			label = "Installed"
			installed++
		case state[i] == beforeAngleFix[a.level]:
			label = "RC2 model (upgrade available)"
			rc2Meshes++
		case state[i] == beforeGripFix[a.level]:
			label = "Earlier model (upgrade available)"
			previousMeshes++
		case state[i] == v100Assets[a.level]:
			label = "v1.0.0 (upgrade available)"
			predecessor++
		}
		fmt.Printf("  %s   %s\n", a.level, label)
	}
	summary := "Mixed (recognized files)"
	switch {
	case installed == len(meshAssets):
		summary = "Installed"
	case original == len(meshAssets):
		summary = "Original"
	case rc2Meshes == len(beforeAngleFix) && installed+rc2Meshes == len(meshAssets):
		summary = "v1.1.1-rc2 (upgrade available)"
	case previousMeshes == len(beforeGripFix) && installed+previousMeshes == len(meshAssets):
		summary = "v1.1.1-rc1 (upgrade available)"
	case predecessor == len(meshAssets):
		summary = "v1.0.0 (upgrade available)"
	}
	fmt.Printf("State: %s (%d of %d modded bundles)\n", summary, installed, len(meshAssets))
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
	if current == native {
		if !install {
			return nil
		}
	} else {
		// After a Steam update some files can remain modded. Import a
		// legacy original only for a byte-identical Patch 2 stock file.
		// The old Painter bundle is never a valid recovery source.
		legacy := filepath.Join(filepath.Dir(filepath.Dir(dst)), "27088309")
		name := filepath.Base(src)
		if name == painterFilename || exactDirectory(legacy, false) != nil {
			return fmt.Errorf("verified native backup missing for %s. Verify the game files in Steam", name)
		}
		src = filepath.Join(legacy, name)
		if err := requireSHA(src, native); err != nil {
			return fmt.Errorf("verified native backup missing or invalid for %s. Verify the game files in Steam: %w", name, err)
		}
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

func installOrRestore(game, base, build string, install bool) error {
	if err := filesClosed(); err != nil {
		return err
	}
	if _, err := inspectAssets(base, build); err != nil {
		return err
	}
	root := filepath.Join(game, "FerrumReclamation-Backup")
	// Keep the old 27088309 recovery set untouched, including its Painter.
	backup := filepath.Join(root, referenceBuild)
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
	state, err := inspectAssets(base, build)
	if err != nil {
		return err
	}
	for i, a := range meshAssets {
		if err := ensureBackup(filepath.Join(base, a.filename), filepath.Join(backup, a.filename), a.native, state[i], install); err != nil {
			return err
		}
	}
	work := filepath.Join(base, ".ferrum-reclamation-27447005-v111-work")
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
		return checkBase(base, build)
	}
	if err := check(); err != nil {
		return err
	}
	var final []string
	validate := func() error {
		if err := filesClosed(); err != nil {
			return err
		}
		var err error
		final, err = inspectAssets(base, build)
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
	attrs, err := appState(game)
	if err != nil {
		return err
	}
	build := attrs["buildid"]
	fmt.Printf("Dawn of War IV build %s\nGame: %s\n", build, game)
	if build != referenceBuild {
		fmt.Printf("Warning: newer Steam build. Gameplay untested. Checking for exact build %s data.\n", referenceBuild)
	}
	if action == "status" {
		state, err := inspectAssets(base, build)
		if err == nil {
			printStatus(state)
		}
		return err
	}
	return installOrRestore(game, base, build, action == "install")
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
