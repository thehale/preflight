// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/thehale/preflight/session"
)

type command struct {
	name, usage string
	run         func(args []string) (int, error)
}

var commands = []command{
	{"init", `eval "$(preflight init [--name NAME] -- "$@")"`, initialize},
	{"start", "preflight start [--name NAME] [--skips-are-failures] [--verbose]", start},
	{"check", "preflight check NAME COMMAND [--remote DESTINATION] [--remote-setup COMMAND]", check},
	{"group", "preflight group NAME COMMAND [--remote DESTINATION] [--remote-setup COMMAND]", group},
	{"skip", "preflight skip NAME REASON", skip},
	{"begin", "preflight begin [--group] NAME [DETAIL]", begin},
	{"watch", "... | preflight watch", watch},
	{"end", "preflight end EXIT_CODE", end},
	{"finish", "preflight finish [CODE]", finish},
	{"remote", "preflight remote [--setup COMMAND] DESTINATION -- COMMAND [ARGS]", relay},
	{"--version", "preflight --version", printVersion},
}

var errUsage = errors.New("usage")

func exactly(args []string, count int) error {
	if len(args) == count {
		return nil
	} else {
		return errUsage
	}
}

func main() {
	interpretEscapes()
	code, err := dispatch(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "preflight:", err)
	}
	os.Exit(code)
}

func dispatch(args []string) (int, error) {
	name := append(args, "")[0]
	if at := slices.IndexFunc(commands, func(c command) bool { return c.name == name }); at >= 0 {
		return commands[at].called(args[1:])
	} else {
		return 2, errors.New(usage())
	}
}

func (c command) called(args []string) (int, error) {
	code, err := c.run(args)
	if errors.Is(err, errUsage) {
		return code, errors.New("usage: " + c.usage)
	} else {
		return code, err
	}
}

func usage() string {
	lines := []string{}
	for _, c := range commands {
		lines = append(lines, c.usage)
	}
	return "usage: " + strings.Join(lines, "\n       ")
}

func current(runs func(s *session.Session) (int, error)) (int, error) {
	s, err := session.Current(os.Environ())
	if err == nil {
		return runs(s)
	} else {
		return 2, err
	}
}
