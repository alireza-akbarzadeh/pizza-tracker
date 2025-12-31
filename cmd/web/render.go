package web

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"

	"github.com/gin-gonic/gin"
)

// loadTemplates loads templates from the disk
// Note the path here matches your folder structure
//
//go:embed templates/static/*.tmpl
var rawFS embed.FS

func LoadTemplates(router *gin.Engine) error {
	// Note: The Sub path must match the embedded path exactly
	templateFS, err := fs.Sub(rawFS, "templates/static")
	if err != nil {
		return fmt.Errorf("failed to create sub-filesystem: %w", err)
	}

	functions := template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}

	tmpl, err := template.New("").Funcs(functions).ParseFS(templateFS, "*.tmpl")
	if err != nil {
		return fmt.Errorf("failed to parse templates: %w", err)
	}

	router.SetHTMLTemplate(tmpl)
	return nil
}
