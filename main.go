package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// Cargar variables del archivo .env
	err := godotenv.Load()
	if err != nil {
		log.Println("No se pudo cargar el archivo .env, usando variables del sistema")
	}

	fmt.Println("Hola Mundo")

	// Leer variable de entorno mongodb_url
	mongodbURL := os.Getenv("mongodb_url")

	if mongodbURL == "" {
		fmt.Println("La variable de entorno 'mongodb_url' no está configurada")
	} else {
		fmt.Println("MongoDB URL:", mongodbURL)
	}
}
