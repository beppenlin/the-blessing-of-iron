package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func menu() {
	input := bufio.NewScanner(os.Stdin)
	game := ""
	fmt.Println("Ferrum Reclamation  |  Intercessors + Eradicators + Assaults 1.0.0 RC5")
	fmt.Println("Dawn of War IV  |  Steam build 27144697")
	for {
		fmt.Print("\n1  Install / upgrade bionic arms\n2  Show installed status\n3  Restore original arms\n4  Choose game folder\n0  Exit\n\nChoice: ")
		if !input.Scan() {
			return
		}
		choice := strings.TrimSpace(input.Text())
		if choice == "0" {
			return
		}
		if choice == "4" {
			fmt.Print("DawnOfWar4 folder (Steam > Manage > Browse local files): ")
			if !input.Scan() {
				return
			}
			folder := strings.Trim(strings.TrimSpace(input.Text()), "\"")
			if folder == "" {
				game = ""
				continue
			}
			dir, err := findGameDir(folder)
			if err != nil {
				fmt.Println(err)
				continue
			}
			game = dir
			fmt.Println("Selected:", game)
			continue
		}
		action := map[string]string{"1": "install", "2": "status", "3": "restore"}[choice]
		if action == "" {
			fmt.Println("Choose 0 to 4.")
			continue
		}
		args := []string{action}
		if game != "" {
			args = append(args, "--game-dir", game)
		}
		if err := run(args); err != nil {
			fmt.Println("Ferrum Reclamation:", err)
		}
	}
}
