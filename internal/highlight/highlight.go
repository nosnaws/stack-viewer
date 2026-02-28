package highlight

import (
	"bytes"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// customDiffStyle returns a chroma style using orange for deletions and blue for additions.
func customDiffStyle(isDark bool) *chroma.Style {
	var builder chroma.StyleEntries
	if isDark {
		builder = chroma.StyleEntries{
			chroma.GenericDeleted:  "#FF9E64",  // orange for removed
			chroma.GenericInserted: "#7AA2F7",  // blue for added
			chroma.GenericHeading:  "#c0caf5 bold",
			chroma.GenericSubheading: "#565f89",
		}
	} else {
		builder = chroma.StyleEntries{
			chroma.GenericDeleted:  "#D75F00",  // darker orange for removed
			chroma.GenericInserted: "#005FD7",  // darker blue for added
			chroma.GenericHeading:  "#24283b bold",
			chroma.GenericSubheading: "#6172AF",
		}
	}
	style, err := chroma.NewStyle("custom-diff", builder)
	if err != nil {
		return styles.Get("monokai")
	}
	return style
}

func Diff(input string, isDark bool) string {
	lexer := lexers.Get("diff")
	if lexer == nil {
		return input
	}
	lexer = chroma.Coalesce(lexer)

	style := customDiffStyle(isDark)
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
