package skills_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/skills"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type githubTestTransport struct {
	serverURL *url.URL
	transport http.RoundTripper
}

func (t githubTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())
	if request.URL.Host == "api.github.com" {
		request.URL.Scheme = t.serverURL.Scheme
		request.URL.Host = t.serverURL.Host
	}
	return t.transport.RoundTrip(request)
}

var _ = Describe("downloading GitHub skill archives", func() {
	var client *http.Client
	var source models.GitSkillSource
	var destination string
	var apiStatus, downloadStatus int
	var requests chan string

	BeforeEach(func() {
		destination = filepath.Join(GinkgoT().TempDir(), "repository.tar.gz")
		source = models.GitSkillSource{URL: "https://github.com/acme/skills.git", Ref: "main", Path: "skills"}
		apiStatus, downloadStatus = http.StatusFound, http.StatusOK
		requests = make(chan string, 4)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			Expect(r.Header.Get("Authorization")).To(BeEmpty())
			requests <- r.URL.Path
			if r.URL.Path == "/download" {
				w.WriteHeader(downloadStatus)
				_, _ = w.Write([]byte("tarball bytes"))
				return
			}
			w.Header().Set("Location", "http://"+r.Host+"/download")
			w.WriteHeader(apiStatus)
		}))
		DeferCleanup(server.Close)
		serverURL, err := url.Parse(server.URL)
		Expect(err).NotTo(HaveOccurred())
		client = &http.Client{Transport: githubTestTransport{serverURL: serverURL, transport: server.Client().Transport}}
	})

	DescribeTable("downloads the requested branch or tag", func(ref string) {
		source.Ref = ref
		Expect(skills.DownloadGitHubArchive(context.Background(), client, source, destination)).To(Succeed())
		Expect(requests).To(Receive(Equal("/repos/acme/skills/tarball/" + ref)))
		Expect(requests).To(Receive(Equal("/download")))
		contents, err := os.ReadFile(destination)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(contents)).To(Equal("tarball bytes"))
		info, err := os.Stat(destination)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0600)))
	}, Entry("branch", "main"), Entry("tag", "v1.2.0"), Entry("branch with slash", "feature/review"))

	DescribeTable("accepts GitHub repository identifiers", func(repositoryURL string) {
		source.URL = repositoryURL
		Expect(skills.DownloadGitHubArchive(context.Background(), client, source, destination)).To(Succeed())
		Expect(requests).To(Receive(Equal("/repos/acme/skills/tarball/main")))
	},
		Entry("HTTPS", "https://github.com/acme/skills"),
		Entry("HTTPS with .git", "https://github.com/acme/skills.git"),
		Entry("SSH", "ssh://git@github.com/acme/skills.git"),
		Entry("SCP-style", "git@github.com:acme/skills.git"),
		Entry("www host", "https://www.github.com/acme/skills.git"),
	)

	DescribeTable("rejects unsupported repository URLs before sending requests", func(repositoryURL string) {
		source.URL = repositoryURL
		Expect(skills.DownloadGitHubArchive(context.Background(), client, source, destination)).NotTo(Succeed())
		Expect(requests).NotTo(Receive())
	},
		Entry("another host", "https://gitlab.com/acme/skills"),
		Entry("HTTP", "http://github.com/acme/skills"),
		Entry("credentials", "https://user:password@github.com/acme/skills"),
		Entry("missing repository", "https://github.com/acme"),
		Entry("repository subdirectory URL", "https://github.com/acme/skills/tree/main"),
		Entry("query", "https://github.com/acme/skills?ref=main"),
	)

	DescribeTable("classifies missing GitHub sources without creating a file",
		func(lookupStatus, archiveStatus int) {
			apiStatus, downloadStatus = lookupStatus, archiveStatus
			err := skills.DownloadGitHubArchive(context.Background(), client, source, destination)

			Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeTrue())
			Expect(err).To(MatchError(ContainSubstring("was not found or is not publicly accessible")))
			Expect(err).To(MatchError(ContainSubstring(source.URL)))
			Expect(err).To(MatchError(ContainSubstring(source.Ref)))
			Expect(destination).NotTo(BeAnExistingFile())
		},
		Entry("API lookup", http.StatusNotFound, http.StatusOK),
		Entry("archive download", http.StatusFound, http.StatusNotFound),
	)

	DescribeTable("keeps other GitHub failures retryable",
		func(lookupStatus, archiveStatus int) {
			apiStatus, downloadStatus = lookupStatus, archiveStatus
			err := skills.DownloadGitHubArchive(context.Background(), client, source, destination)

			Expect(err).To(HaveOccurred())
			Expect(errors.Is(err, skills.ErrInvalidSkillSource)).To(BeFalse())
			Expect(destination).NotTo(BeAnExistingFile())
		},
		Entry("API unavailable", http.StatusServiceUnavailable, http.StatusOK),
		Entry("API forbidden", http.StatusForbidden, http.StatusOK),
		Entry("API rate limit", http.StatusTooManyRequests, http.StatusOK),
		Entry("download unavailable", http.StatusFound, http.StatusServiceUnavailable),
		Entry("download forbidden", http.StatusFound, http.StatusForbidden),
		Entry("download rate limit", http.StatusFound, http.StatusTooManyRequests),
	)

	It("does not overwrite an existing archive", func() {
		Expect(os.WriteFile(destination, []byte("existing"), 0600)).To(Succeed())
		err := skills.DownloadGitHubArchive(context.Background(), client, source, destination)
		Expect(errors.Is(err, os.ErrExist)).To(BeTrue())
		contents, err := os.ReadFile(destination)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(contents)).To(Equal("existing"))
	})

	It("honors cancellation", func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := skills.DownloadGitHubArchive(ctx, client, source, destination)
		Expect(errors.Is(err, context.Canceled)).To(BeTrue())
		Expect(destination).NotTo(BeAnExistingFile())
	})
})
