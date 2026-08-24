package handles

import (
	"Biblioteca/models"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func LibrosHandler(w http.ResponseWriter, r *http.Request) {

	// Consultar al modelo y base de datos
	libros, err := models.GettodosLibros()
	if err != nil {
		http.Error(w, "Error al obtener todos los libros", http.StatusInternalServerError)
		return

	}

	fmt.Println(libros)

	// Enlaces de los archivos html

	tmpl, err := template.ParseFiles("views/base.html", "views/lista_libros.html")
	if err != nil {
		log.Fatalf("Error al cargar el template: %v", err)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", libros)
	if err != nil {

		log.Fatalf("Error al ejecutar el template %v", err)
		return

	}

}

// Controlar los metodos del protocolo http
// GET, POST, PUT, DELETE  ------- GET y POST

// Creamos el metodo GET para carrera
func CrearLibroGetHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method == "GET" {

		// Rutas de los archivos html
		tmpl, err := template.ParseFiles("views/base.html", "views/c_libros.html")
		if err != nil {
			log.Fatalf("Error al cargar el template %v", err)
		}
		err = tmpl.ExecuteTemplate(w, "base", nil)
		if err != nil {
			log.Fatalf("Error al ejecutar el template %v", err)

		}
	}

}

// Metodo POST
func CrearLibroPostHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method == "POST" {

		// Capturar datos que vienen del POST
		titulo := r.FormValue("titulo")
		autor := r.FormValue("autor")
		anioPublicacion := r.FormValue("anioPublicacion")
		categoria := r.FormValue("categoria")

		// convertir a float64

		anio, err := strconv.Atoi(anioPublicacion)
		if err != nil {
			log.Fatalf("Error al convertir anioPublicacion a int %v", err)
		}

		fmt.Println("Título:", titulo)
		fmt.Println("Autor:", autor)
		fmt.Println("Año:", anioPublicacion)
		fmt.Println("Categoría:", categoria)

		// Enviar a guarda los datos
		err = models.NewLibro(titulo, autor, anio, categoria)

		if err != nil {
			http.Error(w, "Error al crear el libro", http.StatusInternalServerError)

		}

		http.Redirect(w, r, "/lista_libros", http.StatusSeeOther)

	}

}

// Eliminar libros

func EliminarLibroHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {

		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	fmt.Println("Validando para la eliminación")
	vars := mux.Vars(r)
	id := vars["id"]

	// validar el id en la base de datos
	libroid, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "id invalido", http.StatusInternalServerError)
		return
	}

	err = models.DeleteLibro(libroid)
	if err != nil {
		http.Error(w, "Error al eliminar el libro", http.StatusInternalServerError)
		return

	}

	http.Redirect(w, r, "/lista_libros", http.StatusSeeOther)

}

// Esquema similar a la creacion de libro

func EditarLibroGetHandler(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)
	libroid := vars["id"]

	id, err := strconv.Atoi(libroid)
	if err != nil {
		http.Error(w, "Id de libro invalido", http.StatusInternalServerError)
		return
	}

	libro, err := models.GetLibroByID(id)
	if err != nil {
		http.Error(w, "Error al obtener el libro", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("views/base.html", "views/e_libros.html")
	if err != nil {

		log.Fatalf("Error al cargar el template %v", err)
	}

	err = tmpl.ExecuteTemplate(w, "base", &libro)
	if err != nil {

		log.Fatalf("Error al ejecutar el template %v", err)
	}

}

func EditarLibroPostHandler(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)
	libroid := vars["id"]

	id, err := strconv.Atoi(libroid)
	if err != nil {
		http.Error(w, "Id de libro invalido", http.StatusInternalServerError)
		return
	}

	// Capturar datos que vienen del POST
	titulo := r.FormValue("titulo")
	autor := r.FormValue("autor")
	anioPublicacion := r.FormValue("anioPublicacion")
	categoria := r.FormValue("categoria")

	// convertir a float64

	anio, err := strconv.Atoi(anioPublicacion)
	if err != nil {
		log.Fatalf("Error al convertir anioPublicacion a int %v", err)
	}

	err = models.UpdateLibro(id, titulo, autor, anio, categoria)
	if err != nil {

		http.Error(w, "Error al actualizar el libro", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/lista_libros", http.StatusSeeOther)

}
