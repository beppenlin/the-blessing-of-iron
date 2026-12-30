package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Steam's text KeyValues files contain quoted strings, braces and line comments.
func valveTokens(data []byte) ([]string, error) {
	s := strings.TrimPrefix(string(data), "\uFEFF")
	var tokens []string
	for i := 0; i < len(s); {
		switch s[i] {
		case ' ', '\r', '\t', '\n':
			i++
		case '{', '}':
			tokens = append(tokens, s[i:i+1])
			i++
		case '/':
			if i+1 >= len(s) || s[i+1] != '/' {
				return nil, errors.New("unexpected slash in Steam metadata")
			}
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case '"':
			i++
			var v strings.Builder
			for i < len(s) && s[i] != '"' {
				if s[i] == '\\' && i+1 < len(s) && (s[i+1] == '\\' || s[i+1] == '"') {
					i++
				}
				v.WriteByte(s[i])
				i++
			}
			if i == len(s) {
				return nil, errors.New("incomplete Steam metadata")
			}
			i++
			tokens = append(tokens, v.String())
		default:
			return nil, fmt.Errorf("unexpected character in Steam metadata at %d", i)
		}
	}
	return tokens, nil
}

func readSteamValues(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return valveTokens(data)
}

func checkGame(dir string) (string, error) {
	path, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	common := filepath.Dir(path)
	if !strings.EqualFold(filepath.Base(common), "common") {
		return "", errors.New("choose the DawnOfWar4 folder inside steamapps/common")
	}
	attrs, err := appState(path)
	if err != nil {
		return "", err
	}
	if err := checkManifest(path, attrs); err != nil {
		return "", err
	}
	if _, err = os.Stat(filepath.Join(path, "Addressables", "Base", "catalog_base.bin")); err != nil {
		return "", err
	}
	return path, nil
}

func appState(path string) (map[string]string, error) {
	manifest := filepath.Join(filepath.Dir(filepath.Dir(path)), "appmanifest_2272360.acf")
	tokens, err := readSteamValues(manifest)
	if err != nil {
		return nil, fmt.Errorf("reading the full game's Steam manifest: %w", err)
	}
	if len(tokens) < 3 || !strings.EqualFold(tokens[0], "AppState") || tokens[1] != "{" {
		return nil, errors.New("invalid Steam app manifest")
	}
	attrs := map[string]string{}
	depth := 1
	for i := 2; i < len(tokens); {
		if tokens[i] == "}" {
			depth--
			i++
			continue
		}
		if i+1 >= len(tokens) {
			return nil, errors.New("incomplete app manifest")
		}
		k, v := strings.ToLower(tokens[i]), tokens[i+1]
		i += 2
		if v == "{" {
			depth++
		} else if depth == 1 {
			attrs[k] = v
		}
	}
	if depth != 0 {
		return nil, errors.New("incomplete Steam app manifest")
	}
	return attrs, nil
}

func checkManifest(path string, attrs map[string]string) error {
	if attrs["appid"] != "2272360" || !strings.EqualFold(attrs["installdir"], filepath.Base(path)) {
		return errors.New("this folder does not match the Dawn of War IV Steam manifest")
	}
	build := attrs["buildid"]
	n, err := strconv.ParseUint(build, 10, 64)
	minimum, minErr := strconv.ParseUint(referenceBuild, 10, 64)
	if err != nil || minErr != nil || strconv.FormatUint(n, 10) != build || n < minimum {
		return fmt.Errorf("invalid or older Steam build %q. This installer requires build %s or newer with identical data", build, referenceBuild)
	}
	if target := attrs["targetbuildid"]; target != "" && target != "0" && target != build {
		return errors.New("Steam has a different build queued for this game")
	}
	return nil
}

func steamReady(game, build string) error {
	real, err := filepath.EvalSymlinks(game)
	if err != nil || real != game {
		return errors.New("the selected Steam game folder changed")
	}
	attrs, err := appState(game)
	if err != nil {
		return err
	}
	if err := checkManifest(game, attrs); err != nil {
		return err
	}
	if attrs["buildid"] != build {
		return errors.New("Steam build changed during this operation. Finish the update and retry")
	}
	if attrs["stateflags"] != "4" {
		return errors.New("Steam is changing the game installation. Finish its update or verification, then retry")
	}
	for _, pair := range [][2]string{{"bytestodownload", "bytesdownloaded"}, {"bytestostage", "bytesstaged"}} {
		if n := attrs[pair[0]]; n != "" && n != "0" && n != attrs[pair[1]] {
			return errors.New("Steam has outstanding download or staging work for this game")
		}
	}
	return nil
}

func steamRoots() []string {
	var roots []string
	if runtime.GOOS == "windows" {
		for _, key := range []string{`HKCU\Software\Valve\Steam`, `HKLM\SOFTWARE\WOW6432Node\Valve\Steam`, `HKLM\SOFTWARE\Valve\Steam`} {
			value := "InstallPath"
			if strings.HasPrefix(key, "HKCU") {
				value = "SteamPath"
			}
			raw, err := exec.Command("reg.exe", "query", key, "/v", value).Output()
			if err == nil {
				for _, line := range strings.Split(string(raw), "\n") {
					if pos := strings.Index(line, "REG_SZ"); pos >= 0 {
						roots = append(roots, strings.TrimSpace(line[pos+6:]))
					}
				}
			}
		}
		for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
			if dir := os.Getenv(env); dir != "" {
				roots = append(roots, filepath.Join(dir, "Steam"))
			}
		}
	} else if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots, filepath.Join(home, ".steam", "steam"), filepath.Join(home, ".steam", "debian-installation"),
			filepath.Join(home, ".local", "share", "Steam"), filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", "data", "Steam"),
			filepath.Join(home, "snap", "steam", "common", ".local", "share", "Steam"))
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			roots = append(roots, filepath.Join(xdg, "Steam"))
		}
	}
	return roots
}

func findGameDir(explicit string) (string, error) {
	if explicit != "" {
		return checkGame(explicit)
	}
	roots := steamRoots()
	libraries := append([]string(nil), roots...)
	for _, dir := range roots {
		tokens, err := readSteamValues(filepath.Join(dir, "steamapps", "libraryfolders.vdf"))
		if err != nil {
			continue
		}
		for i := 0; i+1 < len(tokens); i++ {
			if strings.EqualFold(tokens[i], "path") && filepath.IsAbs(tokens[i+1]) {
				libraries = append(libraries, tokens[i+1])
			}
			if tokens[i] != "" && strings.Trim(tokens[i], "0123456789") == "" && filepath.IsAbs(tokens[i+1]) {
				libraries = append(libraries, tokens[i+1])
			}
		}
	}
	seen := map[string]bool{}
	var matches []string
	var mismatch error
	for _, lib := range libraries {
		dir := filepath.Join(lib, "steamapps", "common", "DawnOfWar4")
		if _, err := os.Stat(dir); err != nil {
			continue
		}
		path, err := checkGame(dir)
		if err != nil {
			mismatch = err
			continue
		}
		k := path
		if runtime.GOOS == "windows" {
			k = strings.ToLower(k)
		}
		if !seen[k] {
			seen[k] = true
			matches = append(matches, path)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		return "", errors.New("multiple Steam copies found; select one with --game-dir")
	}
	if mismatch != nil {
		return "", mismatch
	}
	return "", errors.New("Steam installation not found; specify the DawnOfWar4 folder with --game-dir")
}

func processIsGame(s string) bool {
	s = strings.ReplaceAll(strings.Trim(s, " \"\r\n"), "\\", "/")
	i := strings.LastIndexByte(s, '/')
	return strings.EqualFold(s[i+1:], "DawnOfWar4.exe")
}

func gameRunning() (bool, error) {
	if runtime.GOOS == "windows" {
		output, err := exec.Command("tasklist.exe", "/FI", "IMAGENAME eq DawnOfWar4.exe", "/FO", "CSV", "/NH").Output()
		if err != nil {
			return false, fmt.Errorf("could not check running game: %w", err)
		}
		reader := csv.NewReader(strings.NewReader(string(output)))
		reader.FieldsPerRecord = -1
		rows, err := reader.ReadAll()
		if err != nil {
			return false, fmt.Errorf("could not read Windows process list: %w", err)
		}
		for _, row := range rows {
			if len(row) > 0 && processIsGame(row[0]) {
				return true, nil
			}
		}
		return false, nil
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return false, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == "" || strings.Trim(name, "0123456789") != "" {
			continue
		}
		dir := filepath.Join("/proc", name)
		comm, _ := os.ReadFile(filepath.Join(dir, "comm"))
		if processIsGame(string(comm)) {
			return true, nil
		}
		args, _ := os.ReadFile(filepath.Join(dir, "cmdline"))
		first, _, _ := strings.Cut(string(args), "\x00")
		if processIsGame(first) {
			return true, nil
		}
	}
	return false, nil
}
