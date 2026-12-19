package main

// freetogame.go : la 1re API, FreeToGame (la liste des jeux gratuits).
// La liste est gardée en mémoire (voir memoire dans donnees.go) pour ne pas rappeler l'API à chaque visite.
// La description longue d'un jeu est dans detail.go.

import "strings"

const urlJeux = "https://www.freetogame.com/api/games"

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

var memoireJeux = nouvelleMemoire[int, []Jeu]("FreeToGame (catalogue)", dureeCache, dureeEchec)

// ChargerJeux appelle FreeToGame et retourne la liste des jeux.
func ChargerJeux() ([]Jeu, error) {
	var jeux []Jeu
	if err := getJSON(client, urlJeux, &jeux); err != nil {
		return nil, err
	}
	for i := range jeux {
		j := &jeux[i]
		j.Title, j.Genre, j.Platform = strings.TrimSpace(j.Title), strings.TrimSpace(j.Genre), strings.TrimSpace(j.Platform)
		j.Genre = genreUnifie(j.Genre) // ex : "ARPG" devient "Action RPG" (voir histogramme.go)
	}
	return jeux, nil
}

// Collection retourne la liste des jeux, depuis la mémoire si elle est récente.
// Attention : c'est la liste du cache, il ne faut jamais la modifier (voir CollectionAvecJoueurs).
func Collection() ([]Jeu, error) {
	return memoireJeux.obtenir(0, ChargerJeux) // une seule liste : la clé est toujours 0
}

// JeuParID cherche un jeu précis dans la collection.
// Retourne (jeu, true, nil) si trouvé, (Jeu{}, false, nil) si inconnu.
func JeuParID(id int) (Jeu, bool, error) {
	jeux, err := Collection()
	for _, j := range jeux {
		if j.ID == id {
			return j, true, nil
		}
	}
	return Jeu{}, false, err
}
