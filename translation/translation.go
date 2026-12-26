package translation

import "strings"

func Translate(word string, language string) string {
	word = sanitizeInput(word)
	language = sanitizeInput(language)

	if word != "hello" {
		return ""
	}

	switch language {
	case "english":
		return "hello"
	case "mandarin":
		return "你好"
	case "malay":
		return "apa khabar"
	case "spain":
		return "hola"
	default:
		return ""
	}
}

func sanitizeInput(word string) string {
	w := strings.ToLower(word)
	return strings.TrimSpace(w)
}
