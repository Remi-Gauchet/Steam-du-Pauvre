package main

import (
	"net/http"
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
	ReleaseDate          string `json:"release_date"`
	Thumbnail            string `json:"thumbnail"`
	FreeToGameProfileURL string `json:"freetogame_profile_url"`
}
