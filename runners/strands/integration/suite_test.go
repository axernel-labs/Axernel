//go:build integration

package integration

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestStrandsIntegration(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Strands runner integration")
}
