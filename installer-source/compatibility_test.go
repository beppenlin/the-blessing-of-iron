package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildPolicy(t *testing.T) {
	for _, tc := range []struct {
		build string
		ok    bool
	}{
		{"27447005", true}, {"27447006", true}, {"100000000", true}, {"27288060", false}, {"", false}, {"027447005", false}, {"27447005a", false}, {"-1", false}, {"18446744073709551616", false},
	} {
		attrs := map[string]string{"appid": "2272360", "installdir": "DawnOfWar4", "buildid": tc.build}
		if err := checkManifest("DawnOfWar4", attrs); (err == nil) != tc.ok {
			t.Errorf("%q: %v", tc.build, err)
		}
	}
}

func TestSteamTransitionRollsBack(t *testing.T) {
	for _, when := range []string{"before second file", "at final verification"} {
		t.Run(when, func(t *testing.T) {
			root := t.TempDir()
			game := filepath.Join(root, "common", "DawnOfWar4")
			if err := os.MkdirAll(game, 0700); err != nil {
				t.Fatal(err)
			}
			write := func(p, s string) {
				t.Helper()
				if err := os.WriteFile(p, []byte(s), 0600); err != nil {
					t.Fatal(err)
				}
			}
			manifest := func(build string) {
				write(filepath.Join(root, "appmanifest_2272360.acf"), fmt.Sprintf("\"AppState\" { \"appid\" \"2272360\" \"installdir\" \"DawnOfWar4\" \"StateFlags\" \"4\" \"buildid\" \"%s\" }", build))
			}
			manifest(referenceBuild)
			var items []plannedAsset
			for _, n := range []string{"a", "b"} {
				p := filepath.Join(game, n)
				write(p, "original "+n)
				write(p+".undo", "original "+n)
				write(p+".new", "candidate "+n)
				before, err := fileSHA(p)
				if err != nil {
					t.Fatal(err)
				}
				after, err := fileSHA(p + ".new")
				if err != nil {
					t.Fatal(err)
				}
				items = append(items, plannedAsset{live: p, stage: p + ".new", undo: p + ".undo", before: before, after: after})
			}
			count := 0
			check := func() error {
				count++
				if (when == "before second file" && count == 2) || (when == "at final verification" && count == 3) {
					if err := requireSHA(items[0].live, items[0].after); err != nil {
						t.Fatal(err)
					}
					manifest("27447006")
				}
				return steamReady(game, referenceBuild)
			}
			err := applyPrepared(items, check, check)
			if err == nil || !strings.Contains(err.Error(), "build changed") {
				t.Fatalf("expected build change, got %v", err)
			}
			for _, it := range items {
				if err := requireSHA(it.live, it.before); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
