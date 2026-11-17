package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func main() {
	// Création d'un client HTTP avec un timeout
	client := &http.Client{Timeout: 10 * time.Second}

	// Appel de l'API
	resp, err := client.Get("https://www.freetogame.com/api/games")
	if err != nil {
		fmt.Println("Erreur lors de la requête :", err)
		return
	}
	defer resp.Body.Close()

	// Comme l'API renvoie un tableau JSON, on peut le décoder dans une slice vide ([]any)
	var games []any
	err = json.NewDecoder(resp.Body).Decode(&games)
	if err != nil {
		fmt.Println("Erreur lors du décodage JSON :", err)
		return
	}

	// Affichage du nombre d'éléments
	fmt.Printf("Nombre d'éléments : %d\n", len(games))
}
