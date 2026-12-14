package main

// favoris.go : la liste de favoris.
//
// Comme le demande le sujet, c'est une liste COMMUNE à tous les visiteurs du site,
// enregistrée dans un fichier JSON côté serveur (donnees/favoris.json).
// Tout est fait en Go, sans JavaScript : le cœur est un bouton de formulaire (POST /favori).

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const fichierFavoris = dossierDonnees + "/favoris.json"

var (
	favorisMu sync.Mutex
	favoris   = map[int]bool{} // clé = identifiant FreeToGame du jeu ; présent = en favori
)

// chargerFavoris relit le fichier au démarrage (s'il existe).
func chargerFavoris() {
	data, err := os.ReadFile(fichierFavoris)
	if err != nil {
		return // pas de fichier : normal au tout premier lancement
	}
	var ids []int
	if err := json.Unmarshal(data, &ids); err != nil {
		log.Println("Favoris : fichier illisible, on repart d'une liste vide :", err)
		return
	}
	favorisMu.Lock()
	for _, id := range ids {
		favoris[id] = true
	}
	favorisMu.Unlock()
	log.Println("Favoris :", len(ids), "jeux relus depuis", fichierFavoris)
}

// estFavori dit si un jeu est dans la liste.
func estFavori(id int) bool {
	favorisMu.Lock()
	defer favorisMu.Unlock()
	return favoris[id]
}

// sauvegarderFavoris écrit la liste dans le fichier (le verrou doit déjà être pris).
// Même méthode que joueurs.go : fichier temporaire puis renommage, pour ne jamais laisser un fichier à moitié écrit.
func sauvegarderFavoris() error {
	ids := make([]int, 0, len(favoris))
	for id := range favoris {
		ids = append(ids, id)
	}
	sort.Ints(ids) // toujours dans le même ordre : le fichier est lisible et stable
	data, err := json.MarshalIndent(ids, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dossierDonnees, 0o755); err != nil {
		return err
	}
	tmp := fichierFavoris + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, fichierFavoris)
}

// modifierFavori ajoute (ajouter = true) ou retire un jeu, puis sauvegarde.
// Si la sauvegarde échoue, on annule le changement en mémoire pour rester cohérent avec le fichier.
func modifierFavori(id int, ajouter bool) error {
	favorisMu.Lock()
	defer favorisMu.Unlock()
	avant := favoris[id]
	if ajouter {
		favoris[id] = true
	} else {
		delete(favoris, id)
	}
	if err := sauvegarderFavoris(); err != nil {
		if avant {
			favoris[id] = true
		} else {
			delete(favoris, id)
		}
		return err
	}
	return nil
}

// pageDeRetour décide où renvoyer le visiteur après le clic sur le cœur.
// On n'accepte que des adresses de NOTRE site (liste blanche) : jamais un lien vers un site extérieur.
func pageDeRetour(retour string, id int) string {
	if strings.HasPrefix(retour, "/jeu?id=") || retour == "/favoris" || strings.HasPrefix(retour, "/catalogue") {
		return retour
	}
	return "/jeu?id=" + strconv.Itoa(id)
}

// basculerFavori : POST /favori   (champs : id, action = "ajouter" ou "retirer", retour)
func basculerFavori(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		erreur(w, r, http.StatusMethodNotAllowed, "Cette adresse sert uniquement au bouton cœur.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096) // un formulaire de favori est minuscule
	if err := r.ParseForm(); err != nil {
		erreur(w, r, http.StatusBadRequest, "Le formulaire est invalide.")
		return
	}

	id, err := strconv.Atoi(r.PostForm.Get("id"))
	action := r.PostForm.Get("action")
	if err != nil || id <= 0 || (action != "ajouter" && action != "retirer") {
		erreur(w, r, http.StatusBadRequest, "La demande de favori est invalide.")
		return
	}

	// Seul un jeu qui existe peut devenir favori (retirer est toujours permis).
	if action == "ajouter" {
		_, trouve, err := JeuParID(id)
		if err != nil {
			erreur(w, r, http.StatusBadGateway, "Impossible de récupérer les jeux pour le moment.")
			return
		}
		if !trouve {
			erreur(w, r, http.StatusNotFound, "Ce jeu n'existe pas dans le catalogue.")
			return
		}
	}

	if err := modifierFavori(id, action == "ajouter"); err != nil {
		log.Println("Favoris : sauvegarde impossible :", err)
		erreur(w, r, http.StatusInternalServerError, "Impossible d'enregistrer le favori.")
		return
	}
	// 303 : le navigateur revient sur la page en GET (un rafraîchissement ne renvoie pas le formulaire)
	http.Redirect(w, r, pageDeRetour(r.PostForm.Get("retour"), id), http.StatusSeeOther)
}

// pageFavoris : GET /favoris, la liste des jeux en favori.
func pageFavoris(w http.ResponseWriter, r *http.Request) {
	jeux, _, err := CollectionAvecJoueurs()
	if err != nil {
		erreur(w, r, http.StatusBadGateway, "Impossible de récupérer les jeux pour le moment.")
		return
	}
	var liste []Jeu
	for _, j := range jeux {
		if estFavori(j.ID) {
			liste = append(liste, j)
		}
	}
	trier(liste, "nom")
	render(w, http.StatusOK, "favoris.html", vueFavoris{
		Base:  Base{Titre: "Favoris", Nav: "favoris", Theme: themeDe(r), Langue: langueDe(r)},
		Games: liste,
	})
}
