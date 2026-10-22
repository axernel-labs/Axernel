package attachments_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/attachments"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestAttachments(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Attachment Validation")
}

var _ = Describe("validating staged attachments", func() {
	var workspace string
	var validator attachments.Validator
	var attachment models.PreparedAttachment
	ctx := context.Background()

	BeforeEach(func() {
		workspace = GinkgoT().TempDir()
		validator = attachments.NewFilesystemValidator(workspace)
		attachment = models.PreparedAttachment{
			Name: "design.md", Path: filepath.Join(workspace, "design.md"), MediaType: "text/markdown",
		}
		Expect(os.WriteFile(attachment.Path, []byte("design"), 0600)).To(Succeed())
	})

	It("accepts a regular file without size or hash metadata", func() {
		Expect(validator.Validate(ctx, []models.PreparedAttachment{attachment})).To(Succeed())
	})

	It("does not access the workspace when there are no attachments", func() {
		validator = attachments.NewFilesystemValidator(filepath.Join(workspace, "missing"))
		Expect(validator.Validate(ctx, nil)).To(Succeed())
	})

	DescribeTable("checks supplied metadata independently", func(checkSize, checkHash bool) {
		if checkSize {
			size := int64(len("design"))
			attachment.SizeBytes = &size
		}
		if checkHash {
			digest := sha256.Sum256([]byte("design"))
			hash := hex.EncodeToString(digest[:])
			attachment.SHA256 = &hash
		}
		Expect(validator.Validate(ctx, []models.PreparedAttachment{attachment})).To(Succeed())
	}, Entry("size only", true, false), Entry("hash only", false, true), Entry("size and hash", true, true))

	It("treats a declared zero size as a check rather than omitted metadata", func() {
		size := int64(0)
		attachment.SizeBytes = &size
		Expect(validator.Validate(ctx, []models.PreparedAttachment{attachment})).To(MatchError(ContainSubstring("size mismatch")))
		Expect(os.WriteFile(attachment.Path, nil, 0600)).To(Succeed())
		Expect(validator.Validate(ctx, []models.PreparedAttachment{attachment})).To(Succeed())
	})

	It("rejects a mismatched hash", func() {
		hash := strings.Repeat("a", 64)
		attachment.SHA256 = &hash
		Expect(
			validator.Validate(ctx, []models.PreparedAttachment{attachment}),
		).To(MatchError(ContainSubstring("SHA-256 mismatch")))
	})

	DescribeTable("classifies invalid attachments as terminal", func(invalid string) {
		switch invalid {
		case "missing":
			Expect(os.Remove(attachment.Path)).To(Succeed())
		case "directory":
			attachment.Path = workspace
		case "relative":
			attachment.Path = "design.md"
		case "outside":
			attachment.Path = filepath.Join(GinkgoT().TempDir(), "design.md")
		case "size":
			size := int64(100)
			attachment.SizeBytes = &size
		case "hash":
			hash := strings.Repeat("a", 64)
			attachment.SHA256 = &hash
		}
		err := validator.Validate(ctx, []models.PreparedAttachment{attachment})
		Expect(errors.Is(err, attachments.ErrInvalidAttachment)).To(BeTrue())
	}, Entry("missing file", "missing"), Entry("directory", "directory"),
		Entry("relative path", "relative"), Entry("outside workspace", "outside"),
		Entry("size mismatch", "size"), Entry("hash mismatch", "hash"))

	It("does not classify an unavailable workspace as an invalid attachment", func() {
		validator = attachments.NewFilesystemValidator(filepath.Join(workspace, "unavailable"))
		err := validator.Validate(ctx, []models.PreparedAttachment{attachment})
		Expect(err).To(HaveOccurred())
		Expect(errors.Is(err, attachments.ErrInvalidAttachment)).To(BeFalse())
	})

	It("names the attachment when its file is missing", func() {
		Expect(os.Remove(attachment.Path)).To(Succeed())
		err := validator.Validate(ctx, []models.PreparedAttachment{attachment})
		Expect(err).To(MatchError(ContainSubstring(`validate attachment "design.md"`)))
		Expect(errors.Is(err, os.ErrNotExist)).To(BeTrue())
	})

	It("rejects directories", func() {
		attachment.Path = workspace
		Expect(validator.Validate(ctx, []models.PreparedAttachment{attachment})).To(MatchError(ContainSubstring("regular file")))
	})

	It("rejects relative paths", func() {
		attachment.Path = "design.md"
		Expect(
			validator.Validate(ctx, []models.PreparedAttachment{attachment}),
		).To(MatchError(ContainSubstring("must be absolute")))
	})

	It("rejects a path outside the workspace", func() {
		attachment.Path = filepath.Join(GinkgoT().TempDir(), "design.md")
		Expect(
			validator.Validate(ctx, []models.PreparedAttachment{attachment}),
		).To(MatchError(ContainSubstring("inside the workspace")))
	})

	It("rejects a symlink escaping the workspace", func() {
		outside := filepath.Join(GinkgoT().TempDir(), "outside.md")
		Expect(os.WriteFile(outside, []byte("outside"), 0600)).To(Succeed())
		attachment.Path = filepath.Join(workspace, "link.md")
		Expect(os.Symlink(outside, attachment.Path)).To(Succeed())
		Expect(validator.Validate(ctx, []models.PreparedAttachment{attachment})).To(HaveOccurred())
	})

	It("allows a relative symlink resolving within the workspace", func() {
		attachment.Path = filepath.Join(workspace, "link.md")
		Expect(os.Symlink("design.md", attachment.Path)).To(Succeed())
		Expect(validator.Validate(ctx, []models.PreparedAttachment{attachment})).To(Succeed())
	})

	It("honors cancellation before validating files", func() {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		Expect(validator.Validate(cancelled, []models.PreparedAttachment{attachment})).To(MatchError(context.Canceled))
	})
})
