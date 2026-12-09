package render

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
)

//go:embed fallback.html
var fallbackTemplate string

type fallbackData struct {
	Title   string
	Message string
	Source  string
}

func renderFallback(
	title string,
	source string,
	renderErr error,
) string {
	tmpl, err := template.New(
		"fallback",
	).Parse(fallbackTemplate)
	if err != nil {
		return fallbackEmergency(
			title,
			source,
			renderErr,
		)
	}

	var output bytes.Buffer

	err = tmpl.Execute(
		&output,
		fallbackData{
			Title:   title,
			Message: renderErr.Error(),
			Source:  source,
		},
	)
	if err != nil {
		return fallbackEmergency(
			title,
			source,
			renderErr,
		)
	}

	return output.String()
}

func fallbackEmergency(
	title string,
	source string,
	renderErr error,
) string {
	return fmt.Sprintf(
		"<h1>%s</h1><p>%s</p><pre>%s</pre>",
		template.HTMLEscapeString(title),
		template.HTMLEscapeString(
			renderErr.Error(),
		),
		template.HTMLEscapeString(source),
	)
}
