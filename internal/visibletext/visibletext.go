package visibletext

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func EscapeLine(text string) string {
	return escape(text, "\t")
}

func EscapeBlock(text string) string {
	return escape(text, "\t\n")
}

func escape(text, allowedControls string) string {
	var escaped strings.Builder
	for len(text) > 0 {
		char, sizeBytes := utf8.DecodeRuneInString(text)
		original := text[:sizeBytes]
		text = text[sizeBytes:]

		isInvalidByte := char == utf8.RuneError && sizeBytes == 1
		isHidden := unicode.IsControl(char) || unicode.Is(unicode.Bidi_Control, char)
		isAllowed := strings.ContainsRune(allowedControls, char)

		if isInvalidByte || (isHidden && !isAllowed) {
			escaped.WriteString(strings.Trim(strconv.QuoteToASCII(original), `"`))
			continue
		}
		escaped.WriteString(original)
	}
	return escaped.String()
}
