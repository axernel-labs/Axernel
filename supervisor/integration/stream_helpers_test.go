//go:build integration

package integration

import (
	"github.com/Stackdome/Axernel-Strands/supervisor/sdk"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func collectStream[T any](stream *sdk.Stream[T]) []T {
	GinkgoHelper()
	var records []T
	for record, err := range stream.Events() {
		Expect(err).NotTo(HaveOccurred())
		records = append(records, record)
	}
	return records
}
