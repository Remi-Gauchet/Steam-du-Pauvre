package stockage

// joueurs.go : le fichier donnees/joueurs.json (le nombre de joueurs de chaque jeu, pour le prochain démarrage).

import "time"

const (
	fichierJoueurs  = Dossier + "/joueurs.json"
	fichierAmorcage = "cache/joueurs.json" // copie versionnée, lue si donnees/ n'existe pas encore
)

// SauvegardeJoueurs : ce qu'on écrit dans donnees/joueurs.json.
type SauvegardeJoueurs struct {
	Date    time.Time   `json:"date"`
	Joueurs map[int]int `json:"joueurs"` // clé = identifiant FreeToGame, valeur = joueurs en ligne
}

// ChargerJoueurs relit le fichier. S'il n'existe pas (clone propre), on lit la copie d'amorçage.
// Retourne aussi le chemin du fichier lu, pour le message du terminal.
func ChargerJoueurs() (s SauvegardeJoueurs, chemin string, err error) {
	chemin = fichierJoueurs
	if err = lireJSON(chemin, &s); err != nil {
		chemin = fichierAmorcage
		err = lireJSON(chemin, &s)
	}
	return s, chemin, err
}

// SauvegarderJoueurs écrit les données dans le fichier.
func SauvegarderJoueurs(s SauvegardeJoueurs) error {
	return ecrireJSON(fichierJoueurs, s)
}
