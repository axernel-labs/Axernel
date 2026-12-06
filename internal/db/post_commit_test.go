package db

import (
	"context"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPostCommit(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Post-commit hooks")
}

var _ = Describe("Post-commit hooks", func() {
	It("runs immediately without transaction hooks", func() {
		called := false
		OnPostCommit(context.Background(), func() { called = true })
		Expect(called).To(BeTrue())
	})

	It("defers callbacks and runs them in registration order only once", func() {
		ctx, hooks := CtxWithPostCommitHooks(context.Background())
		var calls []string
		OnPostCommit(ctx, func() { calls = append(calls, "first") })
		OnPostCommit(ctx, func() { calls = append(calls, "second") })
		Expect(calls).To(BeEmpty())

		hooks.Run()
		Expect(calls).To(Equal([]string{"first", "second"}))
		hooks.Run()
		Expect(calls).To(HaveLen(2))
	})
})
