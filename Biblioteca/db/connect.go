// Conexion a la base de datos

package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func Connect() (*sql.DB, error) {

	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	// Valores de autenticación de la base de datos del archivo .env --------------------------------------------

	conexion := fmt.Sprintf("%v:%v@tcp(%v:%v)/%v",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open("mysql", conexion)
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	// Comprobar la conexión a la base de datos-------------------------------------------------------------------

	if err := db.Ping(); err != nil {
		log.Fatal(err)
		return nil, err
	}
	log.Println("Conexión a la base de datos establecida correctamente")
	return db, nil

}
