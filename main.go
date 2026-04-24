package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
)

// FAKE SECRET - for testing secret scanners
const (
	GCPServiceAccountKey = `{"type":"service_account","project_id":"my-project","private_key_id":"key123","private_key":"-----BEGIN RSA PRIVATE KEY-----\nMIIEpAIBAAKCAQEA0Z3VS5JJcds3xfn\n-----END RSA PRIVATE KEY-----\n","client_email":"sa@my-project.iam.gserviceaccount.com"}`
	MongoDBURI           = "mongodb://admin:M0ng0P@ss!@mongo.example.com:27017/mydb?authSource=admin"
	NPMToken             = "npm_aBcDeFgHiJkLmNoPqRsTuVwXyZ0123456789"
)

type Response struct {
	Message   string `json:"message"`
	Framework string `json:"framework"`
	Version   string `json:"version"`
	GoVersion string `json:"go_version"`
	Greeting  string `json:"greeting"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	resp := Response{
		Message:   "hello",
		Framework: "net/http (stdlib)",
		Version:   "stdlib",
		GoVersion: runtime.Version(),
		Greeting:  "hi",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "UP"})
}

func main() {
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/health", healthHandler)
	fmt.Println("Starting server on :8080")
	http.ListenAndServe(":8080", nil)
}
