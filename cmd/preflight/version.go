// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import "fmt"

var version = "dev"

func printVersion(args []string) (int, error) {
	if err := exactly(args, 0); err == nil {
		fmt.Println(version)
		return 0, nil
	} else {
		return 2, err
	}
}
