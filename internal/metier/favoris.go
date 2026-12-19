package metier

// favoris.go : la liste de favoris.
//
// Comme le demande le sujet, c'est une liste COMMUNE à tous les visiteurs du site,
// enregistrée dans un fichier JSON côté serveur (voir stockage/favoris.go).
// Les routes /favori et /favoris sont dans web/favoris.go.

import (
	"fmt"
	"log"
	"maps"
	"slices"
	"sync"

	"SteamDuPauvre/internal/stockage"
)

var (
	favorisMu sync.Mutex
	favoris   = map[int]bool{} // clé = identifiant FreeToGame du jeu ; présent = en favori
)

// ChargerFavoris relit le fichier au démarrage (s'il existe).
func ChargerFavoris() {
	ids, err := stockage.ChargerFavoris()
	if err != nil {
		return // pas de fichier : normal au tout premier lancement
	}
	favorisMu.Lock()
	for _, id := range ids {
		favoris[id] = true
	}
	favorisMu.Unlock()
	log.Println("Favoris :", len(ids), "jeux relus depuis", stockage.FichierFavoris)
}

// EstFavori dit si un jeu est dans la liste.
func EstFavori(id int) bool {
	favorisMu.Lock()
	defer favorisMu.Unlock()
	return favoris[id]
}

// ModifierFavori ajoute (ajouter = true) ou retire un jeu, puis sauvegarde la liste dans le fichier.
// On prépare la nouvelle liste à part : elle ne remplace l'ancienne que si la sauvegarde a réussi.
// Erreur possible : ErrFavoriNonEnregistre.
func ModifierFavori(id int, ajouter bool) error {
	favorisMu.Lock()
	defer favorisMu.Unlock()
	nouveaux := maps.Clone(favoris)
	if ajouter {
		nouveaux[id] = true
	} else {
		delete(nouveaux, id)
	}
	// Les identifiants toujours dans le même ordre : le fichier est lisible et stable.
	// (append sur []int{} : une liste vide s'écrit [] et non null)
	ids := append([]int{}, slices.Sorted(maps.Keys(nouveaux))...)
	if err := stockage.SauvegarderFavoris(ids); err != nil {
		return fmt.Errorf("%w : %w", ErrFavoriNonEnregistre, err)
	}
	favoris = nouveaux
	return nil
}

// GarderFavoris retire de la liste les jeux qui ne sont pas en favori, puis la range par nom.
// La liste reçue est modifiée sur place : il faut donc envoyer une copie (comme CollectionAvecJoueurs).
func GarderFavoris(jeux []Jeu) []Jeu {
	liste := slices.DeleteFunc(jeux, func(j Jeu) bool { return !EstFavori(j.ID) })
	Trier(liste, "nom")
	return liste
}
