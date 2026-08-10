package menu

import (
	"Biblioteca/models"
	"fmt"
)

// MostrarMenu muestra el menú principal del sistema

func MostrarMenu() bool {

	fmt.Println("=================================")
	fmt.Println("        BIBLIOTECA VIRTUAL")
	fmt.Println("=================================")
	fmt.Println("1. Catálogo de libros")
	fmt.Println("2. Buscar libro")
	fmt.Println("3. Agregar libro")
	fmt.Println("4. Actualizar libro")
	fmt.Println("5. Eliminar libro")
	fmt.Println("6. Salir")
	fmt.Println("=================================")

	var opcion int
	fmt.Print("Seleccione una opción: ")
	fmt.Scan(&opcion)

	switch opcion {
	case 1:
		MostrarCatalogo()
	case 2:
		BuscarLibro()
	case 3:
		AgregarLibro()
	case 4:
		ActualizarLibro()
	case 5:
		EliminarLibro()
	case 6:
		fmt.Println("Gracias por usar la Biblioteca Virtual. ¡Hasta luego!")
		return true
	default:
		fmt.Println("Opción no válida")
	}
	return false

}

// MostrarCatalogo muestra el catálogo de libros disponibles en la biblioteca --------------------------------------------------------------

func MostrarCatalogo() {

	libros, err := models.ObtenerCatalogo()

	if err != nil {
		fmt.Println("Error al obtener el catálogo:", err)
		return
	}

	fmt.Println()
	fmt.Println("=================================")
	fmt.Println("       CATÁLOGO DE LIBROS")
	fmt.Println("=================================")

	if len(libros) == 0 {
		fmt.Println("No hay libros disponibles.")
		return
	}

	for _, libro := range libros {
		fmt.Println("---------------------------------")
		fmt.Println("ID:", libro.Getid())
		fmt.Println("Título:", libro.Gettitulo())
		fmt.Println("Autor:", libro.Getautor())
		fmt.Println("Año de publicación:", libro.GetanioPublicacion())
		fmt.Println("Categoría:", libro.Getcategoria())
	}

	fmt.Println("---------------------------------")

}

// Agregar libro a la biblioteca virtual -----------------------------------------------------------------------------------------------------------------

func AgregarLibro() {

	fmt.Println()
	fmt.Println("=================================")
	fmt.Println("         AGREGAR LIBRO")
	fmt.Println("=================================")

	var id int
	var titulo string
	var autor string
	var anioPublicacion int
	var categoria string

	fmt.Print("Ingrese el ID del libro: ")
	fmt.Scan(&id)

	fmt.Print("Ingrese el título: ")
	fmt.Scan(&titulo)

	fmt.Print("Ingrese el autor: ")
	fmt.Scan(&autor)

	fmt.Print("Ingrese el año de publicación: ")
	fmt.Scan(&anioPublicacion)

	fmt.Print("Ingrese la categoría: ")
	fmt.Scan(&categoria)

	err := models.NewLibro(
		id, // ID will be assigned by the database
		titulo,
		autor,
		anioPublicacion,
		categoria,
	)

	if err != nil {
		fmt.Println("Error al agregar el libro:", err)
		return
	}

	fmt.Println()
	fmt.Println("Libro agregado correctamente.")
}

// Actualizar informacion de un libro en la biblioteca virtual -----------------------------------------------------------------------------------------------------------------

func ActualizarLibro() {

	fmt.Println()
	fmt.Println("=================================")
	fmt.Println("        ACTUALIZAR LIBRO")
	fmt.Println("=================================")

	var id int
	var titulo string
	var autor string
	var anioPublicacion int
	var categoria string

	fmt.Print("Ingrese el ID del libro que desea actualizar: ")
	fmt.Scan(&id)

	fmt.Print("Ingrese el nuevo título: ")
	fmt.Scan(&titulo)

	fmt.Print("Ingrese el nuevo autor: ")
	fmt.Scan(&autor)

	fmt.Print("Ingrese el nuevo año de publicación: ")
	fmt.Scan(&anioPublicacion)

	fmt.Print("Ingrese la nueva categoría: ")
	fmt.Scan(&categoria)

	err := models.UpdateLibro(
		id,
		titulo,
		autor,
		anioPublicacion,
		categoria,
	)

	if err != nil {
		fmt.Println("Error al actualizar el libro:", err)
		return
	}

	fmt.Println()
	fmt.Println("Libro actualizado correctamente.")
}

// Eliminar un libro de la biblioteca virtual -----------------------------------------------------------------------------------------------------------------

func EliminarLibro() {

	fmt.Println()
	fmt.Println("=================================")
	fmt.Println("        ELIMINAR LIBRO")
	fmt.Println("=================================")

	fmt.Print("Ingrese el ID del libro que desea eliminar: ")

	var id int
	fmt.Scan(&id)

	err := models.DeleteLibro(id)

	if err != nil {
		fmt.Println("Error al eliminar el libro:", err)
		return
	}

	fmt.Println("Libro eliminado correctamente.")
}

// BuscarLibro permite buscar un libro mediante su ID
func BuscarLibro() {

	fmt.Println()
	fmt.Println("=================================")
	fmt.Println("         BUSCAR LIBRO")
	fmt.Println("=================================")

	var id int

	fmt.Print("Ingrese el ID del libro: ")
	fmt.Scan(&id)

	libro, err := models.GetLibroByID(id)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println()
	fmt.Println("---------------------------------")
	fmt.Println("ID:", libro.Getid())
	fmt.Println("Título:", libro.Gettitulo())
	fmt.Println("Autor:", libro.Getautor())
	fmt.Println("Año de publicación:", libro.GetanioPublicacion())
	fmt.Println("Categoría:", libro.Getcategoria())
	fmt.Println("---------------------------------")
}
