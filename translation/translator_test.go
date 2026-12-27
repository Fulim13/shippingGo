package translation_test

import (
	"github.com/Fulim13/shippingGo/translation"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Describe - a feature (folder)
// Context - a scenario (sub-folder)
// It - single test

// Describe vs DescribeTable
/*
var _ = Describe("Translate", func() {
	It("hello in English", func() {
		Expect(translation.Translate("hello", "english")).To(Equal("hello"))
	})
	It("hello in French", func() {
		Expect(translation.Translate("hello", "french")).To(Equal("bonjour"))
	})
	It("hello in German", func() {
		Expect(translation.Translate("hello", "german")).To(Equal("hallo"))
	})
})
*/

/*
var _ = Describe("Translate", func() {
	DescribeTable("translating a word",
		func(word, language, expected string) {
			Expect(translation.Translate(word, language)).To(Equal(expected))
		},
		Entry("hello in English", "hello", "english", "hello"),
		Entry("hello in French", "hello", "french", "bonjour"),
		Entry("hello in German", "hello", "german", "hallo"),
	)
})
*/

// Given When Then
// Given a word when it is to be translated into English should then return the word.
// Given a capitalized word or language when translating should then return the same answer as an uncapitalized word or language.
// Given a word or language with extra spaces when translating should then return the same answer as a word or language without spaces.
// Given a word or language when translating that is not supported should then return an empty string.

// Red Green Refactor
// Write a small test for a feature you not build yet (Red)
// Write the minimal code to make the test suite pass (Green)
// Improve structure and adding feature while ensure the test are green (Refactor)

var _ = Describe("Translate", func() {
	It("hello in English", func() {
		// Arrange
		expected := "hello"
		language := "english"

		// Act
		got := translation.Translate(expected, language)

		// Assert
		Expect(got).To(Equal(expected))
	})
})

var _ = Describe("Translate", func() {
	It("hello in English", func() {
		Expect(translation.Translate("hello", "english")).To(Equal("hello"))
	})

	It("hello in Mandarin", func() {
		Expect(translation.Translate("hello", "mandarin")).To(Equal("你好"))
	})

	It("hello in Malay", func() {
		Expect(translation.Translate("hello", "malay")).To(Equal("apa khabar"))
	})

	It("hello in Spain", func() {
		Expect(translation.Translate("hello", "spain")).To(Equal("hola"))
	})
})

// TDD - Table Driven Test.
var _ = DescribeTable("Translate",
	func(word string, language string, expected string) {
		Expect(translation.Translate(word, language)).To(Equal(expected))
	},
	Entry("hello in English", "hello", "english", "hello"),
	Entry("hello in Mandarin", "hello", "mandarin", "你好"),
	Entry("hello in Malay", "hello", "malay", "apa khabar"),
	Entry("hello in Spain", "hello", "spain", "hola"),
	Entry("hello in Dutch (unsupported lang)", "hello", "dutch", ""),
	Entry("unsupported words (expect hello)", "bye", "english", ""),
	Entry("capitalized Language", "hello", "English", "hello"),
	Entry("capitalized Word", "Hello", "english", "hello"),
	Entry("space in word", "Hello ", "english", "hello"),
)
