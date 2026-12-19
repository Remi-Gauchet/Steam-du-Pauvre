package web

// pages.go : les pages du site (accueil, catalogue, fiche, à propos).
// Chaque page fait toujours la même chose : lire la requête, demander les données à la couche metier,
// puis envoyer le résultat au gabarit HTML. Aucun calcul compliqué ici.

import (
	"maps"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"SteamDuPauvre/internal/metier"
)

// ---------- Petits outils ----------

const (
	messageAPI = "Impossible de récupérer les jeux pour le moment."
	anneeMin   = 1970
	anneeMax   = 2100
)

// jeuxOuErreur retourne les jeux avec leur nombre de joueurs (voir metier.CollectionAvecJoueurs).
// Si FreeToGame ne répond pas, la page d'erreur est déjà envoyée et ok vaut false : la page appelante s'arrête.
func jeuxOuErreur(w http.ResponseWriter, r *http.Request) (jeux []metier.Jeu, avecJoueurs, ok bool) {
	jeux, avecJoueurs, err := metier.CollectionAvecJoueurs()
	if err != nil {
		erreur(w, r, http.StatusBadGateway, messageAPI)
	}
	return jeux, avecJoueurs, err == nil
}

// jeuOuErreur cherche un jeu par son identifiant. S'il est introuvable (404) ou si FreeToGame
// ne répond pas (502), la page d'erreur est déjà envoyée et ok vaut false.
func jeuOuErreur(w http.ResponseWriter, r *http.Request, id int) (metier.Jeu, bool) {
	jeu, trouve, err := metier.JeuParID(id)
	switch {
	case err != nil:
		erreur(w, r, http.StatusBadGateway, messageAPI)
	case !trouve:
		erreur(w, r, http.StatusNotFound, "Ce jeu n'existe pas dans le catalogue.")
	}
	return jeu, err == nil && trouve
}

// lireCriteres lit et valide les paramètres de l'adresse.
// Le booléen vaut false si l'un d'eux est invalide (=> erreur 400).
func lireCriteres(q url.Values) (metier.Criteres, bool) {
	c := metier.Criteres{
		Q:        strings.TrimSpace(q.Get("q")),
		Genre:    q.Get("genre"),
		Platform: q.Get("platform"),
		Sort:     q.Get("sort"),
		PerPage:  10,
	}
	var okAnnee, okPage bool
	c.Year, okAnnee = entier(q.Get("year"), 0, anneeMin, anneeMax) // 0 = pas de filtre
	c.Page, okPage = entier(q.Get("page"), 1, 1, math.MaxInt)

	okPer := true
	switch per := q.Get("per"); per {
	case "", "10":
	case "20", "30":
		c.PerPage, _ = strconv.Atoi(per)
	default:
		okPer = false
	}

	okTri := c.Sort == "" || slices.Contains(metier.Tris, c.Sort)
	return c, len(c.Q) <= 50 && okAnnee && okPage && okPer && okTri
}

// entier lit un nombre écrit dans l'adresse. Vide : on prend defaut.
// ok vaut false si ce n'est pas un nombre, ou s'il sort des limites [mini, maxi].
func entier(texte string, defaut, mini, maxi int) (n int, ok bool) {
	if texte == "" {
		return defaut, true
	}
	n, err := strconv.Atoi(texte)
	return n, err == nil && n >= mini && n <= maxi
}

// liensPagination ajoute les liens précédent / suivant à une page de résultats.
// On garde la recherche, les filtres et le tri : seul le numéro de page change.
func liensPagination(res *metier.Resultat, q url.Values) {
	lien := func(n int) string {
		v := maps.Clone(q)
		v.Set("page", strconv.Itoa(n))
		return "/catalogue?" + v.Encode()
	}
	if res.Page > 1 {
		res.PrevURL = lien(res.Page - 1)
	}
	if res.Page < res.TotalPages {
		res.NextURL = lien(res.Page + 1)
	}
}

// ---------- Les pages ----------

// Accueil : la page d'entrée. Comme "/" attrape toutes les adresses inconnues,
// c'est ici qu'on renvoie la vraie erreur 404.
func Accueil(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erreur(w, r, http.StatusNotFound, "Cette adresse n'existe pas.")
		return
	}
	jeux, avecJoueurs, ok := jeuxOuErreur(w, r)
	if !ok {
		return
	}

	// Les 6 jeux les plus joués : tant que les nombres de joueurs ne sont pas chargés,
	// la liste reste vide et la section est masquée.
	var populaires []metier.Jeu
	if avecJoueurs {
		populaires = metier.Premiers(jeux, "joueurs", 6)
	}

	render(w, http.StatusOK, "index.html", pageIndex{
		Base:       base(r, "Accueil", "accueil"),
		TotalGames: len(jeux),
		Nouveautes: metier.Premiers(jeux, "date", 6),
		Populaires: populaires,
		Batons:     batonsGenres(jeux),
	})
}

// Catalogue : recherche + filtres + tri + pagination.
func Catalogue(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query() // tout ce qu'il y a après le "?" dans l'adresse

	// 1. On lit et on vérifie ce que le visiteur a demandé.
	c, ok := lireCriteres(q)
	if !ok {
		erreur(w, r, http.StatusBadRequest, "Un des paramètres de recherche est invalide.")
		return
	}

	// 2. On récupère les jeux, avec leur nombre de joueurs (depuis le cache si possible).
	jeux, avecJoueurs, ok := jeuxOuErreur(w, r)
	if !ok {
		return
	}

	// Tri par défaut (quand le visiteur n'a rien choisi) : les plus joués d'abord.
	// Tant que les nombres de joueurs ne sont pas chargés, on garde l'ordre alphabétique.
	if c.Sort == "" {
		c.Sort = "nom"
		if avecJoueurs {
			c.Sort = "joueurs"
		}
	}

	// 3. Le travail de la couche metier : filtrer, trier, découper en pages.
	liste := metier.Filtrer(jeux, c)
	metier.Trier(liste, c.Sort)
	resultat := metier.Paginer(liste, c)
	liensPagination(&resultat, q)

	// 4. On remplit la "fiche de données" que catalogue.html attend (voir vues.go).
	b := base(r, "Catalogue", "catalogue")
	b.Query = c.Q
	render(w, http.StatusOK, "catalogue.html", pageCatalogue{
		Base:           b,
		Resultat:       resultat,
		PerPage:        c.PerPage,
		PerPageChoices: []int{10, 20, 30},
		Genre:          c.Genre,
		Platform:       c.Platform,
		Year:           q.Get("year"), // en texte : le champ du formulaire peut rester vide
		Sort:           c.Sort,
		HasPlayers:     avecJoueurs,
		Genres:         metier.Distincts(jeux, metier.Genres),
		Platforms:      metier.Distincts(jeux, metier.Plateformes),
	})
}

// Fiche : la page d'un seul jeu (/jeu?id=123).
func Fiche(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		erreur(w, r, http.StatusBadRequest, "L'identifiant du jeu est invalide.")
		return
	}
	jeu, ok := jeuOuErreur(w, r, id)
	if !ok {
		return
	}

	// La description longue vient d'un 2e appel à FreeToGame. S'il échoue, ce n'est pas grave :
	// on affiche quand même la page (Detail reste nil et le gabarit garde la description courte).
	detail, _ := metier.DetailParID(id) // l'erreur est déjà écrite dans le terminal par le cache (api/memoire.go)

	// Les joueurs, la courbe et le bouton magasin (Steam, Epic Games ou FreeToGame) : voir metier/fiche.go.
	// Si le jeu est absent (ou si l'API ne répond pas), les blocs restent vides et le gabarit les masque.
	infos := metier.PreparerFiche(jeu)

	page := pageFiche{
		Base:          base(r, jeu.Title, "catalogue"),
		DonneesCensus: donneesCensus(infos.Frequentation),
		Game:          infos.Jeu,
		Detail:        detail,
		EstFavori:     metier.EstFavori(id),
		LienBouton:    infos.Lien,
		LibelleLien:   infos.Libelle,
	}
	// AvecCensus / AvecFortnite ajoutent la source utilisée dans le pied de page.
	page.AvecCensus = infos.Source == metier.SourceCensus
	page.AvecFortnite = infos.Source == metier.SourceFortnite

	render(w, http.StatusOK, "fiche.html", page)
}

// APropos : page statique, pas besoin de données.
func APropos(w http.ResponseWriter, r *http.Request) {
	render(w, http.StatusOK, "apropos.html", base(r, "À propos", "apropos"))
}

// Statique sert les fichiers du dossier static/ (style.css, images) tels quels.
func Statique() http.Handler {
	fichiers := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache") // le navigateur revérifie à chaque fois : pas de vieux CSS
		fichiers.ServeHTTP(w, r)
	})
}
