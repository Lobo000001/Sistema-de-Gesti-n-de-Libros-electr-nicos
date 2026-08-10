package models

import "log"

func ObtenerCatalogo() ([]Libro, error) {

	libros, err := GettodosLibros()
	if err != nil {
		log.Println("Error al obtener el catálogo:", err)
		return nil, err
	}

	log.Println("Catálogo obtenido correctamente")

	return libros, nil
}
