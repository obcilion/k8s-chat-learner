package main

import (
	"docker-chat/models"
	"docker-chat/store"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/redis/go-redis/v9"
)

var redisClient *redis.Client

func getClientsHandler(w http.ResponseWriter, r *http.Request) {    
    clients, err := store.GetClients(redisClient, r.Context())
    if err != nil {
        http.Error(w, "Redis error", http.StatusInternalServerError)
        return
    }

    clientOutputs := make([]models.ClientOutput, 0, len(clients))
    for _, client := range clients {
        clientOutputs = append(clientOutputs, models.ClientOutput{
            Name: client.Name,
            Id: client.Id,
        })
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string][]models.ClientOutput{
        "clients": clientOutputs,
    })
}

func registerClientHandler(w http.ResponseWriter, r *http.Request) {
	var createClientInput models.CreateClientInput
    if err := json.NewDecoder(r.Body).Decode(&createClientInput); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }

    id := uuid.New().String()
    secret := uuid.New().String()
    client := models.Client{
        Name: createClientInput.Name,
        Id: id,
        Secret: secret,
    }

    err := store.SetClient(redisClient, r.Context(), client)
    if err != nil {
        http.Error(w, "Failed to set client info", http.StatusInternalServerError)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(client)
}

func main() {
	redisClient = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	var router = mux.NewRouter()
	router.HandleFunc("/clients", getClientsHandler).Methods("GET")
	router.HandleFunc("/clients", registerClientHandler).Methods("POST")
	
	fmt.Println("Server starting on http://localhost:3000")
	if err := http.ListenAndServe(":3000", router); err != nil {
		fmt.Printf("Error starting server: %s\n", err)
	}
}