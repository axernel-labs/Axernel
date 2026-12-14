//go:build integration

package integration

import (
	"cmp"
	"os"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var supervisorImage string
var testRunner string

func TestSupervisorIntegration(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Supervisor integration")
}

var _ = BeforeSuite(func() {
	supervisorImage = os.Getenv("AXERNEL_TEST_IMAGE")
	Expect(supervisorImage).NotTo(BeEmpty(), "Set AXERNEL_TEST_IMAGE to a locally built supervisor image.")
	testRunner = cmp.Or(os.Getenv("AXERNEL_TEST_RUNNER"), "pi")
	Expect(testRunner).To(BeElementOf("pi", "strands"), "AXERNEL_TEST_RUNNER must be pi or strands.")
	GinkgoWriter.Printf("Testing %s with the %s runner\n", supervisorImage, testRunner)
})
