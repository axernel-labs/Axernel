//go:build integration

package integration

import (
	"os"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var supervisorImage string

func TestSupervisorIntegration(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Supervisor integration")
}

var _ = BeforeSuite(func() {
	supervisorImage = os.Getenv("AXERNEL_TEST_IMAGE")
	Expect(supervisorImage).NotTo(BeEmpty(), "Set AXERNEL_TEST_IMAGE to a locally built supervisor image.")
})
