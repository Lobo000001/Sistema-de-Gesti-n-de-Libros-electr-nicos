package handles

import (
	"html/template"
	"log"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {

	// Enlaces de los archivos html

	tmpl, err := template.ParseFiles("views/base.html", "views/index.html")
	if err != nil {
		log.Fatalf("Error al cargar el template: %v", err)
		return
	}

	tmpl.ExecuteTemplate(w, "base", nil)

}
