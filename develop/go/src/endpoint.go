package main

import (
	"fmt"
	"net/http"
)

func Get(w http.ResponseWriter, r *http.Request) {
	fmt.Println("⚙: endpoint \"/\" called!")

	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprint(w, "Hello World")
}
