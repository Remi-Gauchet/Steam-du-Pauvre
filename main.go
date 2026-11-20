package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func handleJeux(w http.ResponseWriter, r *http.Request) {
	jeux, err := Collection()
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"erreur": "API indisponible"})
		return
	}
	writeJSON(w, http.StatusOK, jeux)
}

func handleJeuDetail(w http.ResponseWriter, r *http.Request) {
	rawID := r.URL.Query().Get("id")
	id, err := strconv.Atoi(rawID)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"erreur": "paramètre id invalide"})
		return
	}

	jeu, found, err := JeuParID(id)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"erreur": "API indisponible"})
		return
	}
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"erreur": "jeu introuvable"})
		return
	}

	writeJSON(w, http.StatusOK, jeu)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /jeux", handleJeux)
	mux.HandleFunc("GET /jeu", handleJeuDetail)

	log.Println("Serveur démarré sur http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
