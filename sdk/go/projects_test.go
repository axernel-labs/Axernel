package axernel_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Projects", func() {
	It("finds the project created with the organisation", func(ctx SpecContext) {
		server := startFakeServer()
		server.listProjects.respondWith(defaultAndSupportProjects)

		project, err := server.client().Projects.Default(ctx)

		Expect(err).NotTo(HaveOccurred())
		Expect(project.ID).To(Equal("default-project-id"))
	})
})
