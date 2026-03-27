package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"reflect"

	"google.golang.org/genai"
)

func main() {
	ctx := context.Background()
	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		log.Fatal("GOOGLE_API_KEY is not set")
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Listing available models...")
	pager, err := client.Models.List(ctx, nil)
	if err != nil {
		log.Fatalf("Failed to list models: %v", err)
	}

	// Reflect to find what's inside the pager
	v := reflect.ValueOf(pager)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	fmt.Printf("Pager Type: %T\n", pager)
	
	// Try to find a field that looks like a slice of models
	for i := 0; i < v.NumField(); i++ {
		field := v.Type().Field(i)
		fmt.Printf("Field %d: %s (%s)\n", i, field.Name, field.Type)
		
		if field.Type.Kind() == reflect.Slice {
			slice := v.Field(i)
			for j := 0; j < slice.Len(); j++ {
				item := slice.Index(j)
				// Assuming item is *genai.Model or similar
				fmt.Printf(" - Item %d: %+v\n", j, item.Interface())
			}
		}
	}
}
