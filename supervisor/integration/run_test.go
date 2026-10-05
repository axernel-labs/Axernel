//go:build integration

package integration

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("supervisor sandbox", func() {
	var supervisor *sandbox

	BeforeEach(func(ctx SpecContext) {
		supervisor = newSandbox(supervisorImage)
		DeferCleanup(func(ctx SpecContext) {
			Expect(supervisor.Stop(ctx)).To(Succeed())
		}, NodeTimeout(30*time.Second))

		By("starting a fresh supervisor container")
		Expect(supervisor.Start(ctx)).To(Succeed())
	}, NodeTimeout(time.Minute))

	It("boots healthy and ready for an assignment", func(ctx SpecContext) {
		By("waiting for the authenticated health check")
		Eventually(ctx, supervisor.Healthy).WithTimeout(30 * time.Second).WithPolling(100 * time.Millisecond).Should(BeTrue())

		By("checking that the supervisor has no active run")
		status, err := supervisor.Status(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(status.State).To(Equal("ready"))
		Expect(status.ActiveRunId).To(BeNil())
	}, SpecTimeout(time.Minute))
})
