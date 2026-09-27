package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestActiveRuns(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Active Runs")
}

var _ = Describe("listing runs for reconciliation", func() {
	It("returns preparing and running IDs in order", func() {
		ctx := context.Background()
		store, err := Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)

		for _, run := range []models.Run{
			{ID: "z-completed", Status: models.RunStatus{Phase: models.RunCompleted}},
			{ID: "b-preparing", Status: models.RunStatus{Phase: models.RunPreparing}},
			{ID: "a-running", Status: models.RunStatus{Phase: models.RunRunning}},
		} {
			_, created, err := store.Create(ctx, run)
			Expect(err).NotTo(HaveOccurred())
			Expect(created).To(BeTrue())
		}

		ids, err := store.ListActiveIDs(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(ids).To(Equal([]string{"a-running", "b-preparing"}))
	})
})
