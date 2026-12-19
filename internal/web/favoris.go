package web

// favoris.go : les routes des favoris (le bouton cœur et la page « Mes favoris »).
// La liste elle-même est gérée par metier/favoris.go, et son fichier par stockage/favoris.go.
// Tout est fait en Go, sans JavaScript : le cœur est un bouton de formulaire (POST /favori).

import (
	"net/http"
	"strconv"
	"strings"

	"SteamDuPauvre/internal/metier"
)

// pageDeRetour décide où renvoyer le visiteur après le clic sur le cœur.
// On n'accepte que des adresses de NOTRE site (liste blanche) : jamais un lien vers un site extérieur.
func pageDeRetour(retour string, id int) string {
	if strings.HasPrefix(retour, "/jeu?id=") || retour == "/favoris" || strings.HasPrefix(retour, "/catalogue") {
		return retour
	}
	return "/jeu?id=" + strconv.Itoa(id)
}

// BasculerFavori : POST /favori   (champs : id, action = "ajouter" ou "retirer", retour)
func BasculerFavori(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		afficherErreur(w, r, ErrMethodeInterdite)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096) // un formulaire de favori est minuscule
	if err := r.ParseForm(); err != nil {
		afficherErreur(w, r, ErrFormulaireInvalide)
		return
	}

	id, err := strconv.Atoi(r.PostForm.Get("id"))
	action := r.PostForm.Get("action")
	if err != nil || id <= 0 || (action != "ajouter" && action != "retirer") {
		afficherErreur(w, r, ErrFavoriInvalide)
		return
	}

	// Seul un jeu qui existe peut devenir favori (retirer est toujours permis).
	if action == "ajouter" {
		if _, ok := jeuOuErreur(w, r, id); !ok {
			return
		}
	}

	if err := metier.ModifierFavori(id, action == "ajouter"); err != nil {
		afficherErreur(w, r, err) // metier.ErrFavoriNonEnregistre : 500, écrite dans le terminal
		return
	}
	retour := pageDeRetour(r.PostForm.Get("retour"), id)
	// Après un ajout, on revient sur la fiche avec l'ancre #coeur-anime :
	// le CSS (sélecteur :target) joue alors l'animation du cœur, toujours sans JavaScript.
	if action == "ajouter" && strings.HasPrefix(retour, "/jeu?id=") {
		retour += "#coeur-anime"
	}
	// 303 : le navigateur revient sur la page en GET (un rafraîchissement ne renvoie pas le formulaire)
	http.Redirect(w, r, retour, http.StatusSeeOther)
}

// PageFavoris : GET /favoris, la liste des jeux en favori.
func PageFavoris(w http.ResponseWriter, r *http.Request) {
	jeux, _, ok := jeuxOuErreur(w, r)
	if !ok {
		return
	}
	// jeux est déjà une copie (voir metier.CollectionAvecJoueurs) : on peut la filtrer sur place.
	liste := metier.GarderFavoris(jeux)
	render(w, http.StatusOK, "favoris.html", vueFavoris{Base: base(r, "Favoris", "favoris"), Games: liste})
}
