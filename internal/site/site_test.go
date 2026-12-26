// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

// Package site checks the folder of the project's home page. The website refuses
// a folder that breaks its rules, and shows the old page until it is fixed:
// https://github.com/BlueRival/website, docs/oss-project-page.md.
package site

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/BlueRival/garm-proxmox-ve/internal/setup"
)

const folder = "../../site"

type badge struct {
	Text    string `yaml:"text"`
	Picture string `yaml:"picture"`
	Href    string `yaml:"href"`
}

type project struct {
	Schema       int               `yaml:"schema"`
	Type         string            `yaml:"type"`
	Name         string            `yaml:"name"`
	Released     bool              `yaml:"released"`
	Enabled      *bool             `yaml:"enabled"` // false hides the project on the website
	Categories   []string          `yaml:"categories"`
	Mascot       string            `yaml:"mascot"`
	TagLine      string            `yaml:"tag_line"`
	Summary      string            `yaml:"summary"`
	Repository   string            `yaml:"repository"`
	License      string            `yaml:"license"`
	Requirements map[string]string `yaml:"requirements"`
	Badges       []badge           `yaml:"badges"`
}

var (
	softened = regexp.MustCompile(`(?i)\b(about|around|nearly|almost|approximately|approx|roughly)\s+\$?\d`)
	phone    = regexp.MustCompile(`\(?\b\d{3}\)?[-. ]\d{3}[-. ]\d{4}\b`)
	link     = regexp.MustCompile(`\]\(([^)\s]*)`)
	heading  = regexp.MustCompile(`^#{2,4} [^{}]+( \{#[a-z][a-z0-9-]*\})?$`)
	language = regexp.MustCompile("^```(javascript|shell|markup|basic)( .+)?$")
)

// check returns what the website would refuse in a page's text.
func check(text string) []string {
	var found []string
	add := func(rule, where string) { found = append(found, rule+": "+where) }
	for _, r := range text {
		if r != '\n' && (r < ' ' || r > '~') {
			add("character", fmt.Sprintf("%q", r))
		}
	}
	code := false
	for block := range strings.SplitSeq(strings.TrimSpace(text), "\n") {
		switch {
		case strings.HasPrefix(block, "```"):
			if !code && !language.MatchString(block) {
				add("code language", block)
			}
			code = !code
		case code:
		case strings.HasPrefix(block, "#"):
			if !heading.MatchString(block) {
				add("heading", block)
			}
		default:
			if len(block) > 260 {
				add("paragraph length", block)
			}
			if softened.MatchString(block) {
				add("softened number", block)
			}
			if phone.MatchString(block) {
				add("phone number", block)
			}
			for _, l := range link.FindAllStringSubmatch(block, -1) {
				if !strings.HasPrefix(l[1], "https://") && (!strings.HasPrefix(l[1], "/") || strings.HasPrefix(l[1], "//")) {
					add("link", l[1])
				}
			}
		}
	}
	if code {
		add("code language", "a block does not end")
	}
	return found
}

func TestCheck(t *testing.T) {
	for name, tc := range map[string]struct{ text, want string }{
		"plain text":            {"## Title {#id}\n\nText, a [link](https://example.org) and [ours](/oss).", ""},
		"long paragraph":        {strings.Repeat("a", 261), "paragraph length"},
		"main heading":          {"# Title", "heading"},
		"unknown mark":          {"## Title {.wide}", "heading"},
		"softened number":       {"It takes about 5 minutes.", "softened number"},
		"phone number":          {"Call 303-555-0100.", "phone number"},
		"curly quote":           {"It\u2019s", "character"},
		"link without protocol": {"[a](guide)", "link"},
		"link to another host":  {"[a](//example.org)", "link"},
		"language not colored":  {"```yaml\na: 1\n```", "code language"},
		"code is not text":      {"```shell\n# about 5 " + strings.Repeat("a", 300) + "\n```", ""},
		"open block":            {"```shell\nls", "code language"},
	} {
		t.Run(name, func(t *testing.T) {
			got := check(tc.text)
			if tc.want == "" && len(got) > 0 || tc.want != "" && (len(got) != 1 || !strings.HasPrefix(got[0], tc.want+":")) {
				t.Fatalf("check = %v, want %q", got, tc.want)
			}
		})
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestProject(t *testing.T) {
	var p project
	d := yaml.NewDecoder(strings.NewReader(read(t, folder+"/project.yaml")))
	d.KnownFields(true)
	if err := d.Decode(&p); err != nil {
		t.Fatal(err)
	}
	if p.Schema != 2 || p.Type != "os-package" || p.Name != "garm-proxmox-ve" || p.License != "Apache-2.0" ||
		p.Repository != "https://github.com/BlueRival/garm-proxmox-ve" {
		t.Errorf("not the values of this project: %+v", p)
	}
	if p.Mascot == "" || len(p.Categories) == 0 || len(p.Badges) == 0 || len(p.Requirements) == 0 {
		t.Errorf("a value is missing: %+v", p)
	}
	for _, line := range append([]string{p.TagLine, p.Summary}, values(p.Requirements)...) {
		if line == "" || strings.Contains(line, "\n") {
			t.Errorf("not one line: %q", line)
		}
		for _, f := range check(line) {
			t.Error(f)
		}
	}
	readme := read(t, "../../README.md")
	for _, b := range p.Badges {
		if want := fmt.Sprintf("[![%s](%s)](%s)", b.Text, b.Picture, b.Href); !strings.Contains(readme, want) {
			t.Errorf("the README does not have the badge %s", want)
		}
	}
}

func values(m map[string]string) []string {
	var v []string
	for name, text := range m {
		v = append(v, name, text)
	}
	return v
}

func TestPages(t *testing.T) {
	var files []string
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			t.Errorf("%s is not a plain file", path)
		}
		name, err := filepath.Rel(folder, path)
		files = append(files, name)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		text := read(t, filepath.Join(folder, name))
		switch {
		case name == "project.yaml":
		case name == "pages/overview/page.yaml":
			if text != "schema: 2\ntype: overview\n" {
				t.Errorf("%s: %s", name, text)
			}
		case name == "pages/overview/history.md": // the release bot writes it
			if !regexp.MustCompile(`^## \d+\.\d+\.\d+ - \d{4}-\d{2}-\d{2}\n`).MatchString(text) {
				t.Errorf("%s does not start with a release", name)
			}
		case name == "pages/overview/overview.md", filepath.Dir(name) == "pages/overview/examples" && filepath.Ext(name) == ".md":
			for _, f := range check(text) {
				t.Errorf("%s: %s", name, f)
			}
		default:
			t.Errorf("the website reads no file %s", name)
		}
	}
	if !slices.Contains(files, "pages/overview/overview.md") {
		t.Error("no overview.md")
	}
}

// The commands of the examples work as they stand: init knows every option they
// use. scripts/test-build.sh runs the commands of the install example.
func TestExamples(t *testing.T) {
	examples, err := filepath.Glob(folder + "/pages/overview/examples/*.md")
	if err != nil || len(examples) == 0 {
		t.Fatalf("no examples: %v", err)
	}
	commands := 0
	for _, path := range examples {
		text := strings.ReplaceAll(read(t, path), "\\\n", " ")
		if strings.Count("\n"+text, "\n## ") != 1 || strings.Count(text, "```") != 2 {
			t.Errorf("%s does not have one heading and one block of code", path)
		}
		for line := range strings.Lines(text) {
			args := strings.Fields(line)
			if len(args) < 2 || args[0] != "garm-proxmox-ve" || args[1] != "init" {
				continue
			}
			commands++
			var said bytes.Buffer
			if _, err := setup.ParseFlags(args[2:], &said); err != nil {
				t.Errorf("%s: %s: %v", path, line, err)
			}
		}
	}
	if commands == 0 {
		t.Error("no example runs init")
	}
}
