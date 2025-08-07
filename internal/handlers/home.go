package handlers

import (
	"fmt"
	"go-webapp/internal/templates"
	"net/http"
	"time"
)

// HomeHandler server the home page
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	templates.RenderTemplate(w, "home.html", nil)
}

func BtnClickHandler(w http.ResponseWriter, r *http.Request) {
	currentTime := time.Now().Format("03:04 PM")

	fmt.Fprintf(w, `<div id="message">You clicked the button at %s!<div>`, currentTime)
}
