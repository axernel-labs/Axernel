package local_test

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/Stackdome/Axernel-Strands/pkg/storage"
	"github.com/Stackdome/Axernel-Strands/pkg/storage/local"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestLocalStorage(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Local storage")
}

var _ = Describe("Local storage", func() {
	const key = "org-123/artifacts/run-456/report"

	var (
		ctx       context.Context
		directory string
		backend   storage.StorageBackend
	)

	BeforeEach(func() {
		ctx = context.Background()
		directory = filepath.Join(GinkgoT().TempDir(), "storage")

		var err error
		backend, err = local.NewStorage(local.StorageSpec{Directory: directory})
		Expect(err).NotTo(HaveOccurred())
	})

	readContent := func(key string) string {
		GinkgoHelper()
		content, err := backend.Open(ctx, key)
		Expect(err).NotTo(HaveOccurred())
		defer func() { Expect(content.Close()).To(Succeed()) }()

		data, err := io.ReadAll(content)
		Expect(err).NotTo(HaveOccurred())
		return string(data)
	}

	expectNoTemporaryFiles := func() {
		GinkgoHelper()
		files, err := filepath.Glob(filepath.Join(directory, filepath.FromSlash(key)+".upload-*"))
		Expect(err).NotTo(HaveOccurred())
		Expect(files).To(BeEmpty())
	}

	DescribeTable("stores and reads content", func(content string) {
		Expect(backend.Put(ctx, key, strings.NewReader(content))).To(Succeed())
		Expect(readContent(key)).To(Equal(content))
		expectNoTemporaryFiles()

		file, err := os.Stat(filepath.Join(directory, filepath.FromSlash(key)))
		Expect(err).NotTo(HaveOccurred())
		Expect(file.Mode().Perm()).To(Equal(os.FileMode(0600)))
	},
		Entry("report", "Completed report\n"),
		Entry("empty file", ""),
		Entry("binary data", "\x00\x01\xff"),
	)

	It("keeps organisation-prefixed keys separate", func() {
		otherKey := "org-789/artifacts/run-456/report"
		Expect(backend.Put(ctx, key, strings.NewReader("first organisation"))).To(Succeed())
		Expect(backend.Put(ctx, otherKey, strings.NewReader("second organisation"))).To(Succeed())

		Expect(readContent(key)).To(Equal("first organisation"))
		Expect(readContent(otherKey)).To(Equal("second organisation"))
	})

	It("returns a not-found error for absent content", func() {
		content, err := backend.Open(ctx, key)
		Expect(content).To(BeNil())
		Expect(errors.Is(err, storage.ErrNotFound)).To(BeTrue())
	})

	It("preserves existing content when the key is reused", func() {
		Expect(backend.Put(ctx, key, strings.NewReader("original"))).To(Succeed())

		err := backend.Put(ctx, key, strings.NewReader("replacement"))
		Expect(errors.Is(err, storage.ErrAlreadyExists)).To(BeTrue())
		Expect(readContent(key)).To(Equal("original"))
		expectNoTemporaryFiles()
	})

	It("publishes exactly one complete object when writers compete", func() {
		start := make(chan struct{})
		results := make(chan error, 2)
		for _, content := range []string{"first complete report", "second complete report"} {
			go func() {
				<-start
				results <- backend.Put(ctx, key, strings.NewReader(content))
			}()
		}
		close(start)

		var succeeded, alreadyExists int
		for range 2 {
			var err error
			Eventually(results).Should(Receive(&err))
			switch {
			case err == nil:
				succeeded++
			case errors.Is(err, storage.ErrAlreadyExists):
				alreadyExists++
			default:
				Fail(err.Error())
			}
		}

		Expect(succeeded).To(Equal(1))
		Expect(alreadyExists).To(Equal(1))
		Expect(readContent(key)).To(BeElementOf("first complete report", "second complete report"))
		expectNoTemporaryFiles()
	})

	It("keeps the final key absent until the upload finishes", func() {
		reader, writer := io.Pipe()
		DeferCleanup(reader.Close)
		DeferCleanup(writer.Close)
		result := make(chan error, 1)
		go func() { result <- backend.Put(ctx, key, reader) }()

		_, err := io.WriteString(writer, "first part")
		Expect(err).NotTo(HaveOccurred())
		content, err := backend.Open(ctx, key)
		Expect(content).To(BeNil())
		Expect(errors.Is(err, storage.ErrNotFound)).To(BeTrue())

		_, err = io.WriteString(writer, " and second part")
		Expect(err).NotTo(HaveOccurred())
		Expect(writer.Close()).To(Succeed())
		Eventually(result).Should(Receive(BeNil()))
		Expect(readContent(key)).To(Equal("first part and second part"))
		expectNoTemporaryFiles()
	})

	It("removes a partial upload when its source fails", func() {
		sourceError := errors.New("download interrupted")
		content := io.MultiReader(strings.NewReader("partial content"), iotest.ErrReader(sourceError))

		err := backend.Put(ctx, key, content)
		Expect(errors.Is(err, sourceError)).To(BeTrue())
		_, err = backend.Open(ctx, key)
		Expect(errors.Is(err, storage.ErrNotFound)).To(BeTrue())
		expectNoTemporaryFiles()
	})

	It("rejects cancelled operations", func() {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()

		Expect(backend.Put(cancelled, key, strings.NewReader("content"))).To(MatchError(context.Canceled))
		content, err := backend.Open(cancelled, key)
		Expect(content).To(BeNil())
		Expect(err).To(MatchError(context.Canceled))
		expectNoTemporaryFiles()
	})

	It("does not publish when cancellation arrives during an upload", func() {
		uploadCtx, cancel := context.WithCancel(ctx)
		DeferCleanup(cancel)
		reader, writer := io.Pipe()
		DeferCleanup(reader.Close)
		DeferCleanup(writer.Close)
		result := make(chan error, 1)
		go func() { result <- backend.Put(uploadCtx, key, reader) }()

		_, err := io.WriteString(writer, "partial content")
		Expect(err).NotTo(HaveOccurred())
		cancel()
		Expect(writer.Close()).To(Succeed())

		Eventually(result).Should(Receive(MatchError(context.Canceled)))
		_, err = backend.Open(ctx, key)
		Expect(errors.Is(err, storage.ErrNotFound)).To(BeTrue())
		expectNoTemporaryFiles()
	})

	DescribeTable("rejects keys outside storage", func(invalidKey string) {
		Expect(backend.Put(ctx, invalidKey, strings.NewReader("content"))).NotTo(Succeed())
		Expect(backend.Delete(ctx, invalidKey)).NotTo(Succeed())
		content, err := backend.Open(ctx, invalidKey)
		Expect(content).To(BeNil())
		Expect(err).To(HaveOccurred())
	},
		Entry("empty", ""),
		Entry("root", "."),
		Entry("parent traversal", "../outside"),
		Entry("absolute path", "/tmp/outside"),
	)

	It("rejects symlinks escaping the storage directory", func() {
		outside := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(outside, "existing"), []byte("outside"), 0600)).To(Succeed())
		Expect(os.Symlink(outside, filepath.Join(directory, "escape"))).To(Succeed())

		Expect(backend.Put(ctx, "escape/new", strings.NewReader("content"))).NotTo(Succeed())
		Expect(backend.Delete(ctx, "escape/existing")).NotTo(Succeed())
		outsideContent, err := os.ReadFile(filepath.Join(outside, "existing"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(outsideContent)).To(Equal("outside"))
		content, err := backend.Open(ctx, "escape/existing")
		Expect(content).To(BeNil())
		Expect(err).To(HaveOccurred())
		_, err = os.Stat(filepath.Join(outside, "new"))
		Expect(errors.Is(err, os.ErrNotExist)).To(BeTrue())
	})

	It("deletes an object without removing its parent or neighbouring objects", func() {
		neighbour := "org-123/artifacts/run-456/other-report"
		Expect(backend.Put(ctx, key, strings.NewReader("report"))).To(Succeed())
		Expect(backend.Put(ctx, neighbour, strings.NewReader("keep this"))).To(Succeed())

		Expect(backend.Delete(ctx, key)).To(Succeed())

		content, err := backend.Open(ctx, key)
		Expect(content).To(BeNil())
		Expect(errors.Is(err, storage.ErrNotFound)).To(BeTrue())
		Expect(readContent(neighbour)).To(Equal("keep this"))
		Expect(backend.Delete(ctx, neighbour)).To(Succeed())
		parent, err := os.Stat(filepath.Join(directory, filepath.Dir(key)))
		Expect(err).NotTo(HaveOccurred())
		Expect(parent.IsDir()).To(BeTrue())
	})

	It("allows deletion of an absent key and repeated deletion", func() {
		Expect(backend.Delete(ctx, key)).To(Succeed())
		Expect(backend.Put(ctx, key, strings.NewReader("report"))).To(Succeed())

		Expect(backend.Delete(ctx, key)).To(Succeed())
		Expect(backend.Delete(ctx, key)).To(Succeed())

		Expect(backend.Put(ctx, key, strings.NewReader("new report"))).To(Succeed())
		Expect(readContent(key)).To(Equal("new report"))
	})

	It("preserves an object when deletion is cancelled", func() {
		Expect(backend.Put(ctx, key, strings.NewReader("report"))).To(Succeed())
		cancelled, cancel := context.WithCancel(ctx)
		cancel()

		Expect(backend.Delete(cancelled, key)).To(MatchError(context.Canceled))
		Expect(readContent(key)).To(Equal("report"))
	})

	It("returns filesystem errors instead of treating them as missing keys", func() {
		Expect(backend.Put(ctx, key, strings.NewReader("report"))).To(Succeed())

		Expect(backend.Delete(ctx, filepath.Dir(key))).NotTo(Succeed())
		Expect(readContent(key)).To(Equal("report"))
	})

	It("requires a storage directory", func() {
		_, err := local.NewStorage(local.StorageSpec{})
		Expect(err).To(MatchError("storage directory is required"))
	})
})
