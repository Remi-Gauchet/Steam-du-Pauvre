package main

// freetogame.go : la 1re API, FreeToGame (la liste des jeux gratuits).

import "strings"

// Jeu : un jeu de la collection, rempli par l'API FreeToGame.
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

// ChargerJeux appelle FreeToGame et retourne la liste des jeux.
func ChargerJeux() ([]Jeu, error) {
	var jeux []Jeu
	if err := getJSON(client, urlJeux, &jeux); err != nil {
		return nil, err
	}
	for i := range jeux {
		jeux[i].Title = strings.TrimSpace(jeux[i].Title)
		jeux[i].Genre = strings.TrimSpace(jeux[i].Genre)
		jeux[i].Platform = strings.TrimSpace(jeux[i].Platform)
	}
	return jeux, nil
}
