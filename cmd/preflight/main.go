// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"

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
	{"version", "preflight version", printVersion},
}

var aliases = map[string]string{"": "help", "-h": "help", "--help": "help", "--version": "version"}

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
	name, rest := canonical(append(args, "")[0]), args[min(1, len(args)):]
	if c, found := find(name); found {
		return c.call(rest)
	} else if name == "help" {
		return help(rest)
	} else {
		return 2, unknown(name)
	}
}

func canonical(name string) string {
	return cmp.Or(aliases[name], name)
}

func find(name string) (command, bool) {
	at := slices.IndexFunc(commands, func(c command) bool { return c.name == name })
	if at >= 0 {
		return commands[at], true
	} else {
		return command{}, false
	}
}

func (c command) call(args []string) (int, error) {
	if slices.Equal(args, []string{"-h"}) || slices.Equal(args, []string{"--help"}) {
		fmt.Println("usage: " + c.usage)
		return 0, nil
	} else {
		return c.perform(args)
	}
}

func (c command) perform(args []string) (int, error) {
	code, err := c.run(args)
	if errors.Is(err, errUsage) {
		return code, errors.New("usage: " + c.usage)
	} else {
		return code, err
	}
}

func unknown(name string) error {
	return fmt.Errorf("%q is not a command; run preflight help to list them", name)
}

func current(runs func(s *session.Session) (int, error)) (int, error) {
	s, err := session.Current(os.Environ())
	if err == nil {
		return runs(s)
	} else {
		return 2, err
	}
}
