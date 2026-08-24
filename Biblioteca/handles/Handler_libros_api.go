package handles

import (
	"Biblioteca/models"
	"encoding/json"
	"net/http"
)

type LibroSimple struct {
	Titulo          string `json:"titulo"`
	Autor           string `json:"autor"`
	AnioPublicacion int    `json:"anioPublicacion"`
	Categoria       string `json:"categoria"`
}

func ApiListarLibros(w http.ResponseWriter, r *http.Request) {

	libros, err := models.GettodosLibros()
	if err != nil {

		http.Error(w, "Error al obtener todas las carreras", http.StatusInternalServerError)
		return
	}

	var Librossimple []LibroSimple
	for _, libro := range libros {

		Librosimple := LibroSimple{
			Titulo:          libro.Gettitulo(),
			Autor:           libro.Getautor(),
			AnioPublicacion: libro.GetanioPublicacion(),
			Categoria:       libro.Getcategoria(),
		}
		Librossimple = append(Librossimple, Librosimple)

	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Librossimple)

}
