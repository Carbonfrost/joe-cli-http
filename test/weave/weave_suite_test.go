package weave_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestWeave(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "weave Integration Suite")
}
