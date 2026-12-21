package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type tagList struct {
	Tags []struct {
		Name   string `json:"name"`
		Digest string `json:"manifest_digest"`
	} `json:"tags"`
	HasAdditional bool `json:"has_additional"`
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 4 {
		log.Fatal("usage: sandbox-tag <image> <version> <digest>")
	}

	repository, ok := strings.CutPrefix(os.Args[1], "quay.io/")
	if !ok || repository == "" {
		log.Fatal("expected a quay.io repository")
	}
	version := os.Args[2]
	digest := os.Args[3]

	result, err := lookupTag(repository, version)
	if err != nil {
		log.Fatalf("look up %s on Quay: %v", version, err)
	}
	if result.Tags == nil || result.HasAdditional || len(result.Tags) > 1 {
		log.Fatalf("unexpected tag list from Quay for %s", version)
	}
	if len(result.Tags) == 0 {
		fmt.Println("available")
		return
	}

	tag := result.Tags[0]
	if tag.Name != version || tag.Digest == "" {
		log.Fatalf("unexpected tag from Quay for %s", version)
	}
	if tag.Digest != digest {
		log.Fatalf("tag %s already points to %s, expected %s", version, tag.Digest, digest)
	}
	fmt.Println("published")
}

func lookupTag(repository, version string) (tagList, error) {
	endpoint := "https://quay.io/api/v1/repository/" + repository +
		"/tag/?onlyActiveTags=true&specificTag=" + url.QueryEscape(version)
	client := http.Client{Timeout: 15 * time.Second}

	for attempt := 1; ; attempt++ {
		resp, err := client.Get(endpoint)
		if err != nil {
			return tagList{}, err
		}
		retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		if retryable && attempt < 3 {
			resp.Body.Close()
			time.Sleep(time.Second)
			continue
		}

		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return tagList{}, fmt.Errorf("Quay returned %s", resp.Status)
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return tagList{}, err
		}

		var result tagList
		err = json.Unmarshal(body, &result)
		return result, err
	}
}
