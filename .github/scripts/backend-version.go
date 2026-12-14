package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"

	"golang.org/x/mod/semver"
	"sigs.k8s.io/yaml"
)

const composeFile = "deploy/compose.yaml"

const imagePrefix = "quay.io/axernel-labs/axernel:${AXERNEL_VERSION:-"

var versionPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-rc[1-9][0-9]*)?$`)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: backend-version set <version> | check <previous-compose-file>")
	}

	data, current := readCompose(composeFile)
	switch os.Args[1] {
	case "set":
		next := os.Args[2]
		checkIncrease(current, next)
		old := []byte(imagePrefix + current + "}")
		if bytes.Count(data, old) != 1 {
			log.Fatal("expected one AXERNEL_VERSION default in ", composeFile)
		}
		updated := bytes.Replace(data, old, []byte(imagePrefix+next+"}"), 1)
		if err := os.WriteFile(composeFile, updated, 0644); err != nil {
			log.Fatal(err)
		}
	case "check":
		_, previous := readCompose(os.Args[2])
		if current == previous {
			return
		}
		checkIncrease(previous, current)
		fmt.Println(current)
	default:
		log.Fatal("unknown command: ", os.Args[1])
	}
}

func readCompose(path string) ([]byte, string) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	var compose struct {
		Services map[string]struct{ Image string }
	}
	if err := yaml.Unmarshal(data, &compose); err != nil {
		log.Fatal(err)
	}
	image := compose.Services["backend"].Image
	version, ok := strings.CutPrefix(image, imagePrefix)
	if !ok || !strings.HasSuffix(version, "}") {
		log.Fatal("missing backend image or AXERNEL_VERSION default in ", path)
	}
	return data, strings.TrimSuffix(version, "}")
}

func checkIncrease(previous, next string) {
	if semver.Compare(comparableVersion(next), comparableVersion(previous)) <= 0 {
		log.Fatalf("backend version %s must be newer than %s", next, previous)
	}
}

func comparableVersion(version string) string {
	if !versionPattern.MatchString(version) || !semver.IsValid(version) || len(version) > 128 {
		log.Fatalf("invalid backend version %q: expected vX.Y.Z or vX.Y.Z-rcN", version)
	}
	return strings.Replace(version, "-rc", "-rc.", 1)
}
