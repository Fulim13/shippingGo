package rest

import (
	"net/http"
	"strings"

	"github.com/Fulim13/shippingGo/translation"
	"github.com/labstack/echo/v5"
)

type Resp struct {
	Language    string `json:"language"`
	Translation string `json:"translation"`
}

const defaultLanguage = "english"

func TranslateHandle(c *echo.Context) error {
	language := c.Request().URL.Query().Get("language")
	if language == "" {
		language = defaultLanguage
	}

	word := strings.TrimPrefix(c.Request().URL.Path, "/")

	translationWord := translation.Translate(word, language)
	if translationWord == "" {
		return echo.ErrNotFound
	}

	return c.JSON(http.StatusOK, Resp{
		Language:    language,
		Translation: translationWord,
	})
}
