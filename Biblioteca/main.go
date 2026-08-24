package main

import (
	"Biblioteca/db"
	"Biblioteca/handles"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Verificar la conexión a la base de datos, activarla----------------------------------------------------------

	db, err := db.Connect()
	if err != nil {
		log.Fatalf("Error al intentar conectar a la base de datos: %v", err)

	}

	//Se ejecuta al final de la función main, para cerrar la conexión a la base de datos------------------------------
	defer db.Close()

	// rutas que se usan en el programa
	//  modulo gorrilla mux go.dev
	r := mux.NewRouter()
	r.HandleFunc("/", handles.HomeHandler)
	r.HandleFunc("/lista_libros", handles.LibrosHandler)

	// Ruta para crear libros
	r.HandleFunc("/libro/New", handles.CrearLibroGetHandler).Methods("GET")
	r.HandleFunc("/libro/New", handles.CrearLibroPostHandler).Methods("POST")

	// Ruta para eliminar libros
	r.HandleFunc("/libro/Delete/{id}", handles.EliminarLibroHandler).Methods("POST")

	// Ruta para editar libro
	r.HandleFunc("/libro/Editar/{id}", handles.EditarLibroGetHandler).Methods("Get")
	r.HandleFunc("/libro/Editar/{id}", handles.EditarLibroPostHandler).Methods("POST")

	//Ruta para el api todos los libros
	r.HandleFunc("/api/libros", handles.ApiListarLibros).Methods("Get")

	log.Println("Conexión a la base de datos: Sistema")

	// Escucha y inicia el servidor en el puerto 8080
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}

	// Mostrar el menú principal del sistema en un bucle hasta que el usuario decida salir--------------------------------

	//salir := menu.MostrarMenu()

	//if salir {
	//	log.Println("Saliendo de la Biblioteca Virtual...")
	//	return
	//}

}
