package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type ResponseBody struct {
	Service  string `json:"service"`
	Message  string `json:"message"`
	Received bool   `json:"received"`
}

func main() {
	DEFAULT_PORT := "8080"
	DEFAULT_MESSAGE := "No message specified"

	port := os.Getenv("PORT")
	message := os.Getenv("MESSAGE")

	if port == "" {
		port = DEFAULT_PORT
	}

	if port == "" {
		message = DEFAULT_MESSAGE
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("⚙: endpoint \"/\" called!")

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		service_host := os.Getenv("SERVICE_HOST")
		service_port := os.Getenv("SERVICE_PORT")

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://%v:%v/hello", service_host, service_port), nil)

		if err != nil {
			http.Error(w, fmt.Sprintf("failed to create request: %v", err), http.StatusInternalServerError)
			return
		}

		resp, err := http.DefaultClient.Do(req)

		if err != nil {
			http.Error(w, fmt.Sprintf("request failed: %v", err), http.StatusBadGateway)
			return
		}

		defer resp.Body.Close()

		var response ResponseBody

		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			http.Error(w, "failed to decode response", http.StatusInternalServerError)
			return
		}

		fmt.Println("⚙ (go-app): receive from [node-app]:", response.Message)

		w.WriteHeader(http.StatusNoContent)
	})

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("⚙: endpoint \"/\"hello called!")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(ResponseBody{
			Service:  "go-app",
			Message:  message,
			Received: true,
		})
	})

	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("⚙: endpoint \"/\"ping called!")

		w.WriteHeader(http.StatusNoContent)
	})

	fmt.Printf("🚀 App running at PORT: %s\n", port)

	if err := http.ListenAndServe("0.0.0.0:"+port, nil); err != nil {
		panic(err)
	}
}
