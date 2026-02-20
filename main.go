package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/google/generative-ai-go/genai"
	"github.com/joho/godotenv"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

func main() {
	ctx := context.Background()

	//cargar la api key de .env
	error := godotenv.Load()
	if error != nil {
		log.Fatal("Error al cargar .env")
	}

	//cargamos la línea API KEY
	apiKey := os.Getenv("GEMINI_API_KEY")

	if apiKey == "" {
		log.Fatal("variable API KEY ES NULL")
	}

	//Interactuar con la API mandando la key
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Fatal(err)
	}

	//Esta parte es para listar las versiones que tenemos disponibles con nuestra version
	fmt.Println("Buscando modelos disponibles...")
	iter := client.ListModels(ctx)
	for {
		m, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("- ", m.Name)
	}
}
