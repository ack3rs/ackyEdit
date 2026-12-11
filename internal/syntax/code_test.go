package syntax

import "testing"

// letters: .=plain k=keyword t=type s=string n=number #=comment $=var K=key
func kindsString(ks []Kind) string {
	letters := map[Kind]byte{Plain: '.', Keyword: 'k', Type: 't', String: 's', Number: 'n', Comment: '#', Var: '$', Key: 'K'}
	out := make([]byte, len(ks))
	for i, k := range ks {
		out[i] = letters[k]
	}
	return string(out)
}

type hlCase struct{ in, want string }

// runLines highlights consecutive lines, carrying state between them.
func runLines(t *testing.T, h Highlighter, cases []hlCase) {
	t.Helper()
	state := 0
	for _, c := range cases {
		var ks []Kind
		ks, state = h.Line([]rune(c.in), state)
		if got := kindsString(ks); got != c.want {
			t.Errorf("%q:\n got  %s\n want %s", c.in, got, c.want)
		}
	}
}

func TestGo(t *testing.T) {
	runLines(t, goHL{}, []hlCase{
		{"package main", "kkkkkkk....."},
		{"func f(n int) error {", "kkkk.....ttt..ttttt.."},
		{`	s := "a\"b" // hi`, `......ssssss.#####`},
		{"	x := 0x1F + 1.5e-3", "......nnnn...nnnnnn"},
		{"	r := 'x' /* c */ + 1", "......sss.#######...n"},
		{"	/* multi", ".########"},
		{"	line */ return nil", "########.kkkkkk.ttt"},
		{"	q := `raw", "......ssss"},
		{"still raw` + y", "ssssssssss...."},
		{"	if fooint == nil {}", ".kk...........ttt..."},
	})
}

func TestShell(t *testing.T) {
	runLines(t, shellHL{}, []hlCase{
		{"#!/bin/bash", "###########"},
		{"NAME=world # greet", "KKKK.......#######"},
		{`echo "hi $NAME" 'lit $x'`, `tttt.ssss$$$$$s.ssssssss`},
		{"if [ $# -gt 0 ]; then", "kk...$$.....n....kkkk"},
		{"  for f in *.go; do echo ${f%.go}; done", "..kkk...kk.......kk.tttt.$$$$$$$$..kkkk"},
		{"x=$(ls) # sub", "K.$$....#####"},
		{`msg="multi`, `KKK.ssssss`},
		{`line $HOME"`, `sssss$$$$$s`},
		{"url=http://x#frag", "KKK.............."},
		{"exit 1", "tttt.n"},
	})
}

func TestFor(t *testing.T) {
	for _, c := range []struct {
		path, first string
		want        Highlighter
	}{
		{"main.go", "", goHL{}},
		{"/x/.env.local", "", envHL{}},
		{"deploy.sh", "", shellHL{}},
		{"/home/u/.zshrc", "", shellHL{}},
		{"script", "#!/usr/bin/env bash", shellHL{}},
		{"script", "#!/bin/zsh -e", shellHL{}},
		{"", "#!/bin/sh", shellHL{}},
		{"config.yaml", "", yamlHL{}},
		{".github/workflows/build.yml", "", yamlHL{}},
		{"Makefile", "", makeHL{}},
		{"/src/GNUmakefile", "", makeHL{}},
		{"rules.mk", "", makeHL{}},
		{"notes.txt", "hello", nil},
		{"tool", "#!/usr/bin/env python3", nil},
	} {
		if got := For(c.path, c.first); got != c.want {
			t.Errorf("For(%q, %q) = %T, want %T", c.path, c.first, got, c.want)
		}
	}
}

func TestYAML(t *testing.T) {
	runLines(t, yamlHL{}, []hlCase{
		{"%YAML 1.2", "kkkkkkkkk"},
		{"---", "kkk"},
		{"# settings", "##########"},
		{"name: ackyEdit   # the app", "KKKK.............#########"},
		{"port: 8080", "KKKK..nnnn"},
		{"ratio: -1.5e3", "KKKKK..nnnnnn"},
		{"debug: true", "KKKKK..kkkk"},
		{"empty: ~", "KKKKK..k"},
		{`title: "a: b # c"`, `KKKKK..ssssssssss`},
		{`quote: 'it''s'`, `KKKKK..sssssss`},
		{"url: http://x.com/#frag", "KKK...................."},
		{"base: &base", "KKKK..$$$$$"},
		{"  <<: *base", "..KK..$$$$$"},
		{"tag: !!str 42", "KKK..$$$$$.nn"},
		{"list:", "KKKK."},
		{"  - one", "......."},
		{"  - key: 2", "....KKK..n"},
		{"  - - nested", "............"},
		{"flow: [1, two, true]", "KKKK...n.......kkkk."},
		{"map: {a: 1, b: no}", "KKK...K..n..K..kk."},
		{`"quoted key": v`, `KKKKKKKKKKKK...`},
		{"script: |", "KKKKKK..k"},
		{"  echo hi: there # not a comment", "..ssssssssssssssssssssssssssssss"},
		{"", ""},
		{"  more text", "..sssssssss"},
		{"next: >- # folded", "KKKK..kk.########"},
		{"  folded text", "..sssssssssss"},
		{"after: 1", "KKKKK..n"},
		{"...", "kkk"},
	})
}

func TestMakefile(t *testing.T) {
	runLines(t, makeHL{}, []hlCase{
		{"# build", "#######"},
		{"CC ?= gcc", "KK......."},
		{"SRC := $(wildcard *.c) # sources", "KKK....$$kkkkkkkk....$.#########"},
		{"OBJ = $(SRC:.c=.o)", "KKK...$$$$$$$$$$$$"},
		{"export PATH := $(HOME)/bin", "kkkkkk.KKKK....$$$$$$$...."},
		{".PHONY: all clean", "kkkkkk..........."},
		{"all: app", "KKK....."},
		{"app: $(OBJ) | dir", "KKK..$$$$$$......"},
		{"\t@$(CC) -o $@ $^ \"$(LDFLAGS)\"", ".k$$$$$....$$.$$.s$$$$$$$$$$s"},
		{"\techo $$HOME; \\", ".tttt.$$$$$$..."},
		{"\t  ls # list", "......######"},
		{"debug: CFLAGS += -g", "KKKKK..KKKKKK......"},
		{"ifeq ($(OS),Windows_NT)", "kkkk..$$$$$............"},
		{"else ifdef X", "kkkk.kkkkk.."},
		{"endif", "kkkkk"},
		{"define HELP", "kkkkkk.KKKK"},
		{"Usage: $(MAKE) all", ".......$$$$$$$...."},
		{"endef", "kkkkk"},
		{"FILES = a.c \\", "KKKKK........"},
		{"  b.c # more", "......######"},
		{"x: ; echo hi", "K....tttt..."},
	})
}
