package rest_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/Fulim13/shippingGo/handlers/rest"
	"github.com/labstack/echo/v5"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Translate API", func() {
	It("returns 200 with the English translation", func() {
		// Arrange

		// Create new echo instance
		e := echo.New()
		// Build a fake GET Request to /hello
		req := httptest.NewRequest(http.MethodGet, "/hello", nil)
		// Record what handler writes (status, headers, body)
		rr := httptest.NewRecorder()
		// Wrap both in the echo context
		c := e.NewContext(req, rr)

		// Act
		err := rest.TranslateHandle(c)

		// Assert
		// Handler must not return error
		Expect(err).NotTo(HaveOccurred())
		// Status code must 200
		Expect(rr.Code).To(Equal(http.StatusOK))

		var resp rest.Resp
		// must be success to unmarshal the body
		Expect(json.Unmarshal(rr.Body.Bytes(), &resp)).To(Succeed())
		// response result is correct
		Expect(resp).To(Equal(rest.Resp{
			Language:    "english",
			Translation: "hello",
		}))

	})
})

var _ = DescribeTable("Translate API",
	func(endpoint string, status int, ExpectedLanguage, ExpectedTranslation string) {
		// Arrange
		e := echo.New()
		e.GET("/hello", rest.TranslateHandle)
		req := httptest.NewRequest(http.MethodGet, endpoint, nil)
		rr := httptest.NewRecorder()

		// Act
		e.ServeHTTP(rr, req)

		// Assert
		Expect(rr.Code).To(Equal(status))

		var resp rest.Resp
		Expect(json.Unmarshal(rr.Body.Bytes(), &resp)).To(Succeed())
		Expect(resp.Language).To(Equal(ExpectedLanguage))
		Expect(resp.Translation).To(Equal(ExpectedTranslation))
	},
	Entry("translate /hello", "/hello", http.StatusOK, "english", "hello"),
	Entry("translate /hello?language=spain", "/hello?language=spain", http.StatusOK, "spain", "hola"),
	Entry("translate /hello?language=dutch", "/hello?language=dutch", http.StatusNotFound, "", ""),
)
