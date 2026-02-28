package highlight

import (
	"bytes"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

func Diff(input string) string {
	lexer := lexers.Get("diff")
	if lexer == nil {
		return input
	}
	lexer = chroma.Coalesce(lexer)

	style := styles.Get("monokai")
	formatter := formatters.Get("terminal256")
	if formatter == nil {
		return input
	}

	iterator, err := lexer.Tokenise(nil, input)
	if err != nil {
		return input
	}

	var buf bytes.Buffer
	if err := formatter.Format(&buf, style, iterator); err != nil {
		return input
	}
	// Trim trailing newline to avoid extra blank line in viewport
	return strings.TrimRight(buf.String(), "\n")
}
