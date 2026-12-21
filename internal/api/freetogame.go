package api

// freetogame.go : la 1re API, FreeToGame (la liste des jeux gratuits, et la description longue d'un jeu).
// Chaque réponse est gardée en mémoire (voir memoire.go) pour ne pas rappeler l'API à chaque visite.

import (
	"strconv"
	"strings"
)

const (
	urlJeux   = "https://www.freetogame.com/api/games"
	urlDetail = "https://www.freetogame.com/api/game?id="
)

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
	Players              int    `json:"-"` // rempli plus tard par la couche metier ; "-" = ignoré par le JSON de FreeToGame
}

// genresFusionnes : genres de FreeToGame qui veulent dire la même chose -> nom que l'on garde.
// La fusion est faite dès le chargement des jeux : le graphique, le filtre du catalogue
// et les fiches affichent donc tous le même genre.
// Pour fusionner deux autres genres, il suffit d'ajouter une ligne ici.
var genresFusionnes = map[string]string{
	"ARPG":        "Action RPG", // ARPG = Action RPG en abrégé
	"Card":        "Card Game",  // affiché « Jeu de cartes » en français (voir genresFr dans web/langue.go)
	"Action Game": "Action",
	"MMOARPG":     "MMORPG", // un MMO action-RPG reste un MMORPG
}

var (
	memoireJeux         = nouvelleMemoire[int, []Jeu]("FreeToGame (catalogue)", dureeCache, dureeEchec)
	memoireDescriptions = nouvelleMemoire[int, string]("FreeToGame (détail)", dureeCache, dureeEchec)
)

// chargerJeux appelle FreeToGame et retourne la liste des jeux, nettoyée.
func chargerJeux() ([]Jeu, error) {
	var jeux []Jeu
	if err := getJSON(client, urlJeux, &jeux); err != nil {
		return nil, err
	}
	for i := range jeux {
		j := &jeux[i]
		j.Title, j.Genre, j.Platform = strings.TrimSpace(j.Title), strings.TrimSpace(j.Genre), strings.TrimSpace(j.Platform)
		if nom, ok := genresFusionnes[j.Genre]; ok {
			j.Genre = nom // ex : "ARPG" devient "Action RPG"
		}
	}
	return jeux, nil
}

// Jeux retourne la liste des jeux, depuis la mémoire si elle est récente.
// Attention : c'est la liste du cache, il ne faut jamais la modifier (voir metier.CollectionAvecJoueurs).
func Jeux() ([]Jeu, error) {
	return memoireJeux.obtenir(0, chargerJeux) // une seule liste : la clé est toujours 0
}

// Description retourne la description longue d'un jeu (depuis la mémoire si elle est récente).
// C'est le seul champ que l'on décode dans la réponse de https://www.freetogame.com/api/game?id=...
func Description(id int) (string, error) {
	return memoireDescriptions.obtenir(id, func() (string, error) {
		var d struct {
			Description string `json:"description"`
		}
		err := getJSON(client, urlDetail+strconv.Itoa(id), &d)
		return d.Description, err
	})
}
