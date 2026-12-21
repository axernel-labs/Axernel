package main

import (
	"log"
	"os"
	"regexp"
	"strings"

	"golang.org/x/mod/semver"
)

var versionPattern = regexp.MustCompile(
	`^v[0-9]+\.[0-9]+\.[0-9]+(-rc[1-9][0-9]*)?$`,
)

var digestPattern = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)

func main() {
	log.SetFlags(0)

	if len(os.Args) != 4 {
		log.Fatal("usage: sandbox-version <previous> <next> <digest>")
	}

	previous := os.Args[1]
	next := os.Args[2]
	digest := os.Args[3]

	checkVersion(previous, next)

	if !digestPattern.MatchString(digest) {
		log.Fatalf("invalid sandbox image digest %q", digest)
	}
}

func checkVersion(previous, next string) {
	nextVersion := comparableVersion(next)

	if previous == "" {
		return
	}

	if semver.Compare(nextVersion, comparableVersion(previous)) <= 0 {
		log.Fatalf(
			"sandbox version %s must be newer than %s",
			next, previous,
		)
	}
}

func comparableVersion(version string) string {
	if !versionPattern.MatchString(version) ||
		!semver.IsValid(version) ||
		len(version) > 128 {
		log.Fatalf(
			"invalid sandbox version %q: expected vX.Y.Z or vX.Y.Z-rcN",
			version,
		)
	}

	return strings.Replace(version, "-rc", "-rc.", 1)
}
