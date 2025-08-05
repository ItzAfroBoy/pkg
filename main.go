package main

import (
	"fmt"
	"os"
	"path/filepath"

	sw "github.com/ItzAfroBoy/swissknife"
	"gopkg.in/yaml.v2"
)

var conf CONFIG

func showHelp() {
	fmt.Println("Usage: pkg [command] [package...]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("\t- install\tInstall a package")
	fmt.Println("\t- uninstall\tUninstall a package")
	fmt.Println("\t- update\tUpdate a package")
	fmt.Println("\t- help\t\tShow this help message")
}

func init() {
	fp := filepath.Join(os.Getenv("HOME"), ".config", "pkg", "config.yaml")
	_, err := os.Stat(fp)
	if err == nil {
		body, err := os.ReadFile(fp)
		checkErr(err)
		checkErr(yaml.Unmarshal(body, &conf))
	}

	if conf.PAT == "" {
		conf.PAT = sw.Prompt("Enter a GitHub PAT")
		data, _ := yaml.Marshal(conf)
		os.MkdirAll(filepath.Dir(fp), 0o700)
		os.WriteFile(fp, data, 0o600)
	}
}

func main() {
	parseCommands()
}
