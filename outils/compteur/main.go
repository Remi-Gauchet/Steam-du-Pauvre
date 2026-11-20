package main

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"time"
)

func main() {
	// Création d'un client HTTP avec un timeout
	client := &http.Client{Timeout: 10 * time.Second}

	// Appel du fichier CSV
	resp, err := client.Get("https://thegamecensus.com/data/games-index.csv")
	if err != nil {
		fmt.Println("Erreur lors de la requête :", err)
		return
	}
	defer resp.Body.Close()

	// Lecture du CSV
	reader := csv.NewReader(resp.Body)

	// On récupère toutes les lignes
	rows, err := reader.ReadAll()
	if err != nil {
		fmt.Println("Erreur lors de la lecture du CSV :", err)
		return
	}

	// -1 car la première ligne contient les noms des colonnes
	nombreDeJeux := len(rows) - 1

	fmt.Printf("Nombre de jeux référencés : %d\n", nombreDeJeux)
}
