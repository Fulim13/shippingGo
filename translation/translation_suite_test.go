package translation_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestTranslation(t *testing.T) {
	// Connect Gomega and Ginkgo, If gomega check fails, call ginkgo fail function
	RegisterFailHandler(Fail)

	// Runs every Ginkgo test in this package
	RunSpecs(t, "Translation Suite")
}
