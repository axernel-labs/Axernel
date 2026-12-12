package main

import (
	"fmt"
	"os"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: check-sdk-version <previous> <next>")
		os.Exit(1)
	}

	previous, next := os.Args[1], os.Args[2]

	data, err := os.ReadFile("sdk/go/go.mod")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := validateVersion(modfile.ModulePath(data), previous, next); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func validateVersion(modulePath, previous, next string) error {
	if !semver.IsValid(next) || semver.Canonical(next) != next {
		return fmt.Errorf("invalid SDK version %q: expected vX.Y.Z", next)
	}

	if err := module.Check(modulePath, next); err != nil {
		return fmt.Errorf("sdk/go/go.mod: %w", err)
	}

	if previous != "" && semver.Compare(next, previous) <= 0 {
		return fmt.Errorf("SDK version %s must be newer than %s", next, previous)
	}

	return nil
}
