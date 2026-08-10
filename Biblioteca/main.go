package main

import (
	"Biblioteca/db"
	"Biblioteca/menu"

	//"net/http"
	"log"
)

func main() {
	// Verificar la conexión a la base de datos, activarla----------------------------------------------------------

	db, err := db.Connect()
	if err != nil {
		log.Fatalf("Error al intentar conectar a la base de datos: %v", err)

	}

	//Se ejecuta al final de la función main, para cerrar la conexión a la base de datos------------------------------
	defer db.Close()
	log.Println("Conexión a la base de datos: Sistema")

	// Escucha y levanta el servidor en el puerto 8080
	//if err := http.ListenAndServe(":8080", nil); err != nil {
	//	log.Fatalf("Error al iniciar el servidor: %v", err)
	//	}

	// Mostrar el menú principal del sistema en un bucle hasta que el usuario decida salir--------------------------------

	salir := menu.MostrarMenu()

	if salir {
		log.Println("Saliendo de la Biblioteca Virtual...")
		return
	}

}
