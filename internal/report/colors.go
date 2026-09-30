// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package report

func green(text string) string { return paint("32", text) }

func paint(code, text string) string {
	return "\033[" + code + "m" + text + "\033[0m"
}

func red(text string) string    { return paint("31", text) }
func yellow(text string) string { return paint("33", text) }
func blue(text string) string   { return paint("34", text) }
func grey(text string) string   { return paint("90", text) }
