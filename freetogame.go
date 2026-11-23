package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// je définit un délai limite de 5 secondes pour la réponse de l'API
var client = &http.Client{Timeout: 5 * time.Second}

// ici je définit la structure Jeu dont les caractéristiques seront remplies par l'API
type Jeu struct {
	ID                   int    `json:"id"`
	Title                string `json:"title"`
	ShortDescription     string `json:"short_description"`
	Genre                string `json:"genre"`
	Platform             string `json:"platform"`
	Publisher            string `json:"publisher"`
	Developer            string `json:"developer"`
	ReleaseDate          string `json:"release_date"`
	Thumbnail            string `json:"thumbnail"`
	FreeToGameProfileURL string `json:"freetogame_profile_url"`
	Players              int    `json:"-"` // rempli plus tard par la 2e API ; "-" = ignoré par le JSON de FreeToGame
}

const urlJeux = "https://www.freetogame.com/api/games"

// ChargerJeux appelle FreeToGame et retourne la liste des jeux
func ChargerJeux() ([]Jeu, error) {
	resp, err := client.Get(urlJeux)
	if err != nil {
		return nil, fmt.Errorf("appel impossible : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("l'API a répondu %d", resp.StatusCode)
	}

	var jeux []Jeu
	if err := json.NewDecoder(resp.Body).Decode(&jeux); err != nil {
		return nil, fmt.Errorf("JSON illisible : %w", err)
	}
	for i := range jeux {
		jeux[i].Title = strings.TrimSpace(jeux[i].Title)
		jeux[i].Genre = strings.TrimSpace(jeux[i].Genre)
		jeux[i].Platform = strings.TrimSpace(jeux[i].Platform)
	}
	return jeux, nil
}
