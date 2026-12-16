package main

// detail.go : la description longue d'un jeu (route /game?id= de FreeToGame).
// On garde chaque réponse en mémoire (une par jeu) pour ne pas rappeler l'API à chaque visite.

import "strconv"

const urlDetail = "https://www.freetogame.com/api/game?id="

// JeuDetail : la réponse de https://www.freetogame.com/api/game?id=...
// Seule la description longue est affichée sur la fiche : on ne décode que ce champ.
type JeuDetail struct {
	Description string `json:"description"`
}

var memoireDetails = nouvelleMemoire[int, *JeuDetail]("FreeToGame (détail)", dureeCache, dureeEchec)

// DetailParID retourne la description longue d'un jeu (depuis la mémoire si elle est récente).
// En cas d'erreur, le cache ignore ce qui est retourné : on peut renvoyer &d sans vérifier.
func DetailParID(id int) (*JeuDetail, error) {
	return memoireDetails.obtenir(id, func() (*JeuDetail, error) {
		var d JeuDetail
		err := getJSON(client, urlDetail+strconv.Itoa(id), &d)
		return &d, err
	})
}
