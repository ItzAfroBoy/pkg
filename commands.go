package main

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
)

func installHandle(pkgs []string) {
	count := 0
	sub := make(chan []*PKG, len(pkgs))
	fmt.Println("Installing packages:")
	for _, pkg := range pkgs {
		go fetch(sub, pkg)
	}

	for pkg := range sub {
		if len(pkg) != 0 {
			for _, release := range pkg {
				if release.Tag == release.req_version || release.req_version == ""{
					for _, asset := range release.Assets {
						if strings.Contains(asset.Name, runtime.GOARCH) && strings.Contains(asset.Name, runtime.GOOS) {
							download(asset.URL)
							break
						}
						fmt.Println("No suitable download available")
					}
					break
				}
			}
		}

		if count++; count == len(pkgs) {
			close(sub)
			break
		}
	}
}

func parseCommands() {
	args := os.Args[1:]
	if len(args) == 0 {
		showHelp()
	} else {
		switch args[0] {
		case "install":
			installHandle(args[1:])
		case "uninstall":
			// Handle uninstall command
		case "update":
			// Handle update command
		case "list":
			parseSubCommandsAndFlags(args[0], args[1:])
		case "help":
			showHelp()
		default:
			showHelp()
		}
	}
}

func parseSubCommandsAndFlags(cmd string, args []string) {
	slices.SortFunc(args, func(a, b string) int {
		if strings.HasPrefix(a, "-") || strings.HasPrefix(a, "--") {
			return -1
		}
		return 1
	})

	switch cmd {
	case "list":
		switch args[0] {
		case "-a", "--all":
			listAll()
		case "-i", "--installed":
			listLocal()
		case "-h", "--help":
			fmt.Println("Usage: pkg list [options] [package]")
			fmt.Println()
			fmt.Println("Options:")
			fmt.Println("\t-a --all\tList all pkgs from the index")
			fmt.Println("\t-i --installed\tList all pkgs installed on the system")
		default:
			listSingle(args[0])
		}
	}
}
