package templates

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

// Var to hold parsed templates
var cachedTemplates map[string]*template.Template

// LoadTemplates parses all template from the provided pattern
func LoadTemplates(pattern string) {
	// initialize map if it's nil
	if cachedTemplates == nil {
		cachedTemplates = make(map[string]*template.Template)
	}

	// Find all files matching the provided pattern
	files, err := filepath.Glob(pattern)
	if err != nil {
		log.Fatalf("Error finding template files with pattern %s: %v", pattern, err)
	}

	if len(files) == 0 {
		log.Fatalf("No template files found matching pattern %s. Verify path", pattern)
	}

	// parse each matching file found
	for _, file := range files {
		name := filepath.Base(file)
		tmpl, err := template.ParseFiles(file)
		if err != nil {
			log.Fatalf("Error parsing template %s: %v", file, err)
		}
		cachedTemplates[name] = tmpl
		log.Printf("Loaded template: %s", name)
	}
}

// RenderTemplate executes a named template and writes it to the http.ResponseWriter
func RenderTemplate(w http.ResponseWriter, name string, data any) {
	tmpl, ok := cachedTemplates[name]
	if !ok {
		log.Printf("Template '%s' not found in cache", name)
		http.Error(w, "Internal server error: template not found.", http.StatusInternalServerError)
		return
	}

	err := tmpl.Execute(w, data)
	if err != nil {
		log.Printf("Error executing template '%s': %v", name, err)
		http.Error(w, "Internal server error: could not render page.", http.StatusInternalServerError)
	}
}
