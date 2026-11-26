package main

// main.go : le serveur web.
// Son rôle : recevoir les adresses (/, /catalogue, /jeu...), appeler les bonnes fonctions
// (Collection, lireCriteres, filtrer, trier, paginer), puis envoyer le résultat au gabarit HTML.
// Il ne fait AUCUN calcul compliqué lui-même : tout est dans catalogue.go, donnes.go et freetogame.go.

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

// ---------- Petits outils ----------

// genresDe liste chaque genre une seule fois (pour les boutons de l'accueil et le menu déroulant).
func genresDe(jeux []Jeu) []string {
	return distincts(jeux, func(j Jeu) string { return j.Genre })
}

// rang sert à classer les suggestions : 0 = le titre COMMENCE par q, 1 = le titre CONTIENT q.
func rang(titre, q string) int {
	t := strings.ToLower(titre)
	if strings.HasPrefix(t, q) {
		return 0
	}
	return 1
}

// ---------- Les pages ----------

// accueil : la page d'entrée. Comme "/" attrape toutes les adresses inconnues,
// c'est ici qu'on renvoie la vraie erreur 404.
func accueil(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erreur(w, http.StatusNotFound, "Cette adresse n'existe pas.")
		return
	}

	jeux, err := Collection()
	if err != nil {
		erreur(w, http.StatusBadGateway, "Impossible de récupérer les jeux pour le moment.")
		return
	}

	// Les 6 jeux les plus récents. On trie une COPIE : le cache ne doit jamais être modifié.
	recents := append([]Jeu(nil), jeux...)
	trier(recents, "date")
	if len(recents) > 6 {
		recents = recents[:6]
	}

	// Le genre le plus fourni : on compte les jeux par genre.
	compte := map[string]int{}
	topGenre := ""
	for _, j := range jeux {
		compte[j.Genre]++
		if compte[j.Genre] > compte[topGenre] {
			topGenre = j.Genre
		}
	}

	genres := genresDe(jeux)
	render(w, http.StatusOK, "index.html", pageIndex{
		Base:        Base{Titre: "Accueil", Nav: "accueil"},
		TotalGames:  len(jeux),
		TotalGenres: len(genres),
		TopGenre:    topGenre,
		Nouveautes:  recents,
		Genres:      genres,
	})
}

// catalogue : recherche + filtres + tri + pagination.
func catalogue(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query() // tout ce qu'il y a après le "?" dans l'adresse

	// 1. On lit et on vérifie ce que le visiteur a demandé.
	c, ok := lireCriteres(q)
	if !ok {
		erreur(w, http.StatusBadRequest, "Un des paramètres de recherche est invalide.")
		return
	}

	// 2. On récupère les jeux (depuis le cache si possible).
	jeux, err := Collection()
	if err != nil {
		erreur(w, http.StatusBadGateway, "Impossible de récupérer les jeux pour le moment.")
		return
	}

	// 3. Le travail de catalogue.go : filtrer, trier, découper en pages.
	liste := filtrer(jeux, c)
	trier(liste, c.Sort)
	res := paginer(liste, c, q)

	// Le menu "Trier par" du gabarit attend "nom" quand rien n'est choisi.
	tri := c.Sort
	if tri == "" {
		tri = "nom"
	}

	// 4. On remplit la "fiche de données" que catalogue.html attend (voir vues.go).
	render(w, http.StatusOK, "catalogue.html", pageCatalogue{
		Base:           Base{Titre: "Catalogue", Nav: "catalogue", Query: c.Q},
		Games:          res.Games,
		Total:          res.Total,
		Page:           res.Page,
		TotalPages:     res.TotalPages,
		PerPage:        c.PerPage,
		PerPageChoices: []int{10, 20, 30},
		Genre:          c.Genre,
		Platform:       c.Platform,
		Year:           q.Get("year"), // en texte : le champ du formulaire peut rester vide
		Sort:           tri,
		Genres:         genresDe(jeux),
		Platforms:      plateformes(jeux),
		PrevURL:        res.PrevURL,
		NextURL:        res.NextURL,
	})
}

// fiche : la page d'un seul jeu (/jeu?id=123).
func fiche(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		erreur(w, http.StatusBadRequest, "L'identifiant du jeu est invalide.")
		return
	}

	jeu, trouve, err := JeuParID(id)
	if err != nil {
		erreur(w, http.StatusBadGateway, "Impossible de récupérer les jeux pour le moment.")
		return
	}
	if !trouve {
		erreur(w, http.StatusNotFound, "Ce jeu n'existe pas dans le catalogue.")
		return
	}

	// La description longue vient d'un 2e appel à FreeToGame. S'il échoue, ce n'est pas grave :
	// on affiche quand même la page (Detail reste nil et le gabarit garde la description courte).
	detail, err := DetailParID(id)
	if err != nil {
		log.Println("détail du jeu", id, ":", err)
		detail = nil
	}

	page := pageFiche{
		Base:   Base{Titre: jeu.Title, Nav: "catalogue"},
		Game:   jeu,
		Detail: detail,
	}
	// Bouton du bas : FreeToGame par défaut, Steam si le jeu y est référencé.
	page.LienBouton = jeu.FreeToGameProfileURL
	page.LibelleLien = "Voir sur FreeToGame"
	if steamID, ok := SteamIDPourJeu(jeu.Title); ok {
		page.LienBouton = "https://store.steampowered.com/app/" + strconv.Itoa(steamID)
		page.LibelleLien = "Voir sur Steam"
	}

	// 2e API : The Game Census. Si le jeu n'y est pas (ou si l'API ne répond pas), ok vaut false :
	// Census et ChartSVG restent vides et le gabarit masque simplement ces blocs, sans erreur.
	if donnees, ok := CensusPourJeu(jeu.Title); ok {
		page.Census = donnees.Census
		page.ChartSVG = donnees.ChartSVG
		page.Plus = donnees.Plus
		page.Moins = donnees.Moins
		page.AvecCensus = true // ajoute la source Census (licence CC BY 4.0) dans le pied de page
	} else {
		page.CensusAbsent = donnees.Absent // jeu inconnu de Census : le gabarit affiche une petite note
	}

	render(w, http.StatusOK, "fiche.html", page)
}

// aPropos : page statique, pas besoin de données.
func aPropos(w http.ResponseWriter, r *http.Request) {
	render(w, http.StatusOK, "apropos.html", Base{Titre: "À propos", Nav: "apropos"})
}

// suggestions : appelée par static/suggest.js quand on tape dans la barre de recherche.
// Elle ne renvoie pas du HTML mais du JSON (une liste de 6 jeux au maximum).
func suggestions(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if q == "" || len(q) > 50 {
		http.Error(w, "paramètre invalide", http.StatusBadRequest)
		return
	}

	jeux, err := Collection()
	if err != nil {
		http.Error(w, "API indisponible", http.StatusBadGateway)
		return
	}

	// Les noms avec une étiquette `json:"..."` sont ceux que suggest.js lit (g.id, g.title...).
	type suggestion struct {
		ID      int    `json:"id"`
		Title   string `json:"title"`
		Genre   string `json:"genre"`
		Players int    `json:"players"`
	}

	trouves := []Jeu{}
	for _, j := range jeux {
		if strings.Contains(strings.ToLower(j.Title), q) {
			trouves = append(trouves, j)
		}
	}
	sort.SliceStable(trouves, func(a, b int) bool {
		ra, rb := rang(trouves[a].Title, q), rang(trouves[b].Title, q)
		if ra != rb {
			return ra < rb
		}
		return trouves[a].Title < trouves[b].Title
	})

	sortie := []suggestion{}
	for _, j := range trouves {
		if len(sortie) == 6 {
			break
		}
		sortie = append(sortie, suggestion{j.ID, j.Title, j.Genre, j.Players})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sortie)
}

// ---------- Démarrage ----------

func main() {
	// On télécharge la liste des jeux de The Game Census dès le démarrage, en arrière-plan,
	// pour que la première fiche consultée n'ait pas à l'attendre.
	go IndexCensus()

	// Les fichiers du dossier static/ (style.css, suggest.js) sont servis tels quels.
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/suggestions", suggestions)
	http.HandleFunc("/catalogue", catalogue)
	http.HandleFunc("/jeu", fiche)
	http.HandleFunc("/a-propos", aPropos)
	http.HandleFunc("/", accueil) // doit rester en dernier dans la lecture : c'est le "fourre-tout"

	fmt.Println("Serveur lancé sur http://localhost:8080  (Ctrl+C pour l'arrêter)")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
