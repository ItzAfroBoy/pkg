package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/charmbracelet/lipgloss/tree"
)

type PKG struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name string
		URL  string `json:"browser_download_url"`
	}
	name        string
	req_version string
}

type GHREPO struct {
	Name string
}

type CONFIG struct {
	PAT string
}

func checkErr(err error) {
	if err != nil {
		log.Fatalln(err)
	}
}

func get(url string) []byte {
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	checkErr(err)
	req.Header.Set("Authorization", "Bearer "+conf.PAT)
	res, err := client.Do(req)
	checkErr(err)
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	checkErr(err)
	return data
}

func listAll() {
	var repos []*GHREPO
	sub := make(chan []*PKG)
	t := tree.New().Root("PKG List")
	data := get("https://api.github.com/users/ItzAfroBoy/repos")

	json.Unmarshal(data, &repos)
	if len(repos) > 0 {
		for _, pkg := range repos {
			go fetch(sub, pkg.Name)
		}

		count := 0
		for pkg := range sub {
			if len(pkg) != 0 {
				tt := tree.Root(pkg[0].name)
				for _, release := range pkg {
					tt.Child(release.Tag)
				}
				t.Child(tt)
			}

			if count++; count == len(repos) {
				close(sub)
				break
			}
		}

		fmt.Println(t.String())
	}
}

func listLocal() {
}

func listSingle(pkg string) {
	t := tree.New().Root(pkg)
	sub := make(chan []*PKG, 1)
	fetch(sub, pkg)
	releases := <-sub
	if len(releases) == 0 {
		return
	}
	for _, release := range releases {
		t.Child(release.Tag)
	}
	fmt.Println(t.String())
}

func fetch(sub chan []*PKG, pkg string) {
	var releases []*PKG
	_pkg := strings.Split(pkg, "@")
	data := get(fmt.Sprintf("https://api.github.com/repos/ItzAfroBoy/%s/releases", _pkg[0]))

	json.Unmarshal(data, &releases)
	for _, release := range releases {
		release.name = _pkg[0]
		if len(_pkg) > 1 {
			release.req_version = _pkg[1]
		}
	}

	sub <- releases
}

func download(URL string) {
	
}
