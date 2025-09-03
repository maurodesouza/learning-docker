package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	DEFAULT_PORT := "8080"

	port := os.Getenv("PORT")

	if port == "" {
		port = DEFAULT_PORT
	}

	http.HandleFunc("/", Get)

	fmt.Printf("🚀 App running at PORT: %s\n", port)

	if err := http.ListenAndServe("0.0.0.0:"+port, nil); err != nil {
		panic(err)
	}
}
