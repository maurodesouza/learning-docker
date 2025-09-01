package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	DEFAULT_PORT := "8080"
	DEFAULT_MESSAGE := "Hello World!"

	port := os.Getenv("PORT")
	message := os.Getenv("MESSAGE")

	if port == "" {
		port = DEFAULT_PORT
	}

	if message == "" {
		message = DEFAULT_MESSAGE
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("⚙: endpoint \"/\" called!")

		fmt.Fprint(w, message)
	})

	fmt.Printf("🚀 App running at PORT: %s\n", port)

	if err := http.ListenAndServe("0.0.0.0:"+port, nil); err != nil {
		panic(err)
	}
}
