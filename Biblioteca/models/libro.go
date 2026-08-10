package models

import (
	"Biblioteca/db"
	"database/sql"
	"fmt"
	"log"
)

type Libro struct {
	id              int
	titulo          string
	autor           string
	anioPublicacion int
	categoria       string
}

// getter ----------------------------------------------------------------------------------

func (l *Libro) Getid() int {
	return l.id

}

func (l *Libro) Gettitulo() string {
	return l.titulo

}

func (l *Libro) Getautor() string {
	return l.autor
}

func (l *Libro) GetanioPublicacion() int {
	return l.anioPublicacion
}

func (l *Libro) Getcategoria() string {
	return l.categoria
}

// setter ------------------------------------------------------------------------------------

func (l *Libro) Setid(id int) {
	l.id = id
}

func (l *Libro) Settitulo(titulo string) {
	l.titulo = titulo
}

func (l *Libro) Setautor(autor string) {
	l.autor = autor
}

func (l *Libro) SetanioPublicacion(anioPublicacion int) {
	l.anioPublicacion = anioPublicacion
}

func (l *Libro) Setcategoria(categoria string) {
	l.categoria = categoria
}

// Función para crear un nuevo libro en la base de datos-------------------------------------------------------------

func NewLibro(id int, titulo, autor string, anioPublicacion int, categoria string) error {

	// Conectar a la base de datos----------------------------------------------------------------------------------------------

	DB, err := db.Connect()
	if err != nil {
		log.Println("Error al conectar a la base de datos:", err)
		return err
	}

	// Cierre de la conexión a la base de datos al finalizar la función------------------------------------------------------

	defer DB.Close()

	// Consultar a la base de datos para insertar un nuevo libro-----------------------------------------------------------------------

	sentencia, err := DB.Prepare("INSERT INTO Libro (id, titulo, autor, anioPublicacion, categoria) VALUES (?, ?, ?, ?, ?)")
	if err != nil {
		log.Println("Error al preparar la sentencia:", err)
		return err
	}
	defer sentencia.Close()

	// Ejecutar la sentencia para insertar el libro en la base de datos----------------------------------------------------------

	_, err = sentencia.Exec(id, titulo, autor, anioPublicacion, categoria)
	if err != nil {
		log.Println("Error al ejecutar la sentencia:", err)
		return err
	}

	return nil

}

// Función para actualizar un libro existente en la base de datos-------------------------------------------------------------

func UpdateLibro(id int, titulo, autor string, anioPublicacion int, categoria string) error {

	// Conectar a la base de datos----------------------------------------------------------------------------------------------

	DB, err := db.Connect()
	if err != nil {
		log.Println("Error al conectar a la base de datos:", err)
		return err
	}

	// Cierre de la conexión a la base de datos al finalizar la función------------------------------------------------------

	defer DB.Close()

	// Consultar a la base de datos para actualizar el libro-----------------------------------------------------------------------

	sentencia, err := DB.Prepare("UPDATE Libro SET titulo = ?, autor = ?, anioPublicacion = ?, categoria = ? WHERE id = ?")
	if err != nil {
		log.Println("Error al preparar la sentencia:", err)
		return err
	}

	// Cierre de la sentencia al finalizar la función------------------------------------------------------

	defer sentencia.Close()

	// Ejecutar la sentencia para actualizar el libro en la base de datos----------------------------------------------------------

	_, err = sentencia.Exec(titulo, autor, anioPublicacion, categoria, id)
	if err != nil {
		log.Println("Error al ejecutar la sentencia:", err)
		return err
	}

	return nil
}

// Función para eliminar un libro existente en la base de datos-------------------------------------------------------------

func DeleteLibro(id int) error {

	// Conectar a la base de datos----------------------------------------------------------------------------------------------

	DB, err := db.Connect()
	if err != nil {
		log.Println("Error al conectar a la base de datos:", err)
		return err
	}

	// Cierre de la conexión a la base de datos al finalizar la función------------------------------------------------------

	defer DB.Close()

	// Consultar a la base de datos para eliminar el libro-----------------------------------------------------------------------

	sentencia, err := DB.Prepare("DELETE FROM Libro WHERE id = ?")
	if err != nil {
		log.Println("Error al preparar la sentencia:", err)
		return err
	}

	// Cierre de la sentencia al finalizar la función------------------------------------------------------

	defer sentencia.Close()

	// Ejecutar la sentencia para eliminar el libro en la base de datos----------------------------------------------------------

	_, err = sentencia.Exec(id)
	if err != nil {
		log.Println("Error al ejecutar la sentencia:", err)
		return err
	}

	return nil

}

// Función para obtener todos los libros de la base de datos-------------------------------------------------------------

func GettodosLibros() ([]Libro, error) {

	// variable para almacenar los libros obtenidos de la base de datos------------------------------------------------------
	var libros []Libro

	// Conectar a la base de datos----------------------------------------------------------------------------------------------

	DB, err := db.Connect()
	if err != nil {
		log.Println("Error al conectar a la base de datos:", err)
		return libros, err
	}

	// Cierre de la conexión a la base de datos al finalizar la función------------------------------------------------------

	defer DB.Close()

	// Consultar a la base de datos para obtener todos los libros-----------------------------------------------------------------------

	lista, err := DB.Query("Select id, titulo, autor, anioPublicacion, categoria FROM Libro")
	if err != nil {
		log.Println("Error al preparar la sentencia:", err)
		return libros, err
	}

	// Cierre de la sentencia al finalizar la función------------------------------------------------------

	defer lista.Close()

	// Ejecutar la sentencia para obtener todos los libros de la base de datos----------------------------------------------------------

	for lista.Next() {
		var libro Libro
		err := lista.Scan(&libro.id, &libro.titulo, &libro.autor, &libro.anioPublicacion, &libro.categoria)
		if err != nil {
			log.Println("Error al escanear los resultados:", err)
			return libros, err
		}
		libros = append(libros, libro)

	}

	if err := lista.Err(); err != nil {
		log.Println("Error al recorrer los registros de la tabla libro:", err)
		return libros, err
	}

	log.Println("Se obtuvieron correctamente todos los libros de la base de datos")
	return libros, nil
}

// Función para obtener un libro por su ID de la base de datos-------------------------------------------------------------

func GetLibroByID(id int) (Libro, error) {

	var libro Libro

	// Conectar a la base de datos----------------------------------------------------------------------------------------------

	DB, err := db.Connect()
	if err != nil {
		log.Println("Error al conectar a la base de datos:", err)
		return libro, err
	}

	// Cierre de la conexión a la base de datos al finalizar la función------------------------------------------------------

	defer DB.Close()

	// Consultar a la base de datos para obtener un libro por su ID-----------------------------------------------------------------------

	sentencia, err := DB.Prepare("Select id, titulo, autor, anioPublicacion, categoria FROM Libro WHERE id = ?")
	if err != nil {
		log.Println("Error al preparar la sentencia:", err)
		return libro, err
	}

	// Cierre de la sentencia al finalizar la función------------------------------------------------------

	defer sentencia.Close()

	// Ejecutar la sentencia para obtener un libro por su ID de la base de datos----------------------------------------------------------

	row := sentencia.QueryRow(id)
	err = row.Scan(&libro.id, &libro.titulo, &libro.autor, &libro.anioPublicacion, &libro.categoria)
	if err != nil {
		if err == sql.ErrNoRows {

			// Devolver un .json con la informacion del error -------------------------------------------------------
			log.Println("No se encontró un libro con el ID:", id)
			return libro, fmt.Errorf("No se encontró un libro con el ID %d", id)

		}
		log.Println("Error al obtener los registros")
		return libro, err
	}
	log.Println("Se obtuvo correctamente el libro con ID:", libro)
	return libro, nil

}
