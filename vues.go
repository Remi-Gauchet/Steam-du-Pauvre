package main

// vues.go : les données que chaque page HTML attend, et la fonction qui affiche un gabarit.
// La logique (recherche, filtres, tri, pagination, graphique) reste dans les autres fichiers.

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
)

// Base : les trois champs que TOUTES les pages doivent envoyer (utilisés par layout.html).
type Base struct {
	Titre string // titre de l'onglet
	Nav   string // "accueil", "catalogue" ou "apropos" : surligne le menu
	Query string // texte de la recherche (vide si aucune)

	AvecCensus bool // true quand la 2e API (The Game Census) est utilisée : ajoute sa source au pied de page
}

type pageIndex struct {
	Base
	TotalGames, TotalGenres int
	TotalPlayers            int // 0 tant que la 2e API n'est pas branchée : le compteur affiche alors le nombre de jeux
	TopGenre                string
	Nouveautes              []Jeu         // les jeux les plus récents (6 par exemple)
	Populaires              []Jeu         // les jeux les plus joués (vide tant que les joueurs ne sont pas chargés)
	Genres                  []string      // pour les boutons de genre
	GraphSVG                template.HTML // graphique SVG calculé par le serveur (vide = pas de graphique)
}

type pageCatalogue struct {
	Base
	Games                            []Jeu // les jeux de la page courante
	Total, Page, TotalPages, PerPage int
	PerPageChoices                   []int  // {10, 20, 30}
	Genre, Platform, Year, Sort      string // valeurs choisies : le formulaire les garde
	Genres, Platforms                []string
	PrevURL, NextURL                 string // "" s'il n'y a pas de page précédente / suivante
	HasPlayers                       bool   // true quand les jeux ont un nombre de joueurs (2e API) : ajoute le tri par joueurs
}

type pageFiche struct {
	Base
	Game         Jeu
	Detail       *JeuDetail    // nil tant que la route /api/game?id= n'est pas appelée : le bloc est alors masqué
	Census       *Census       // nil tant que la 2e API n'est pas branchée (ou si le jeu n'est pas sur Steam)
	ChartSVG     template.HTML // courbe des joueurs jour par jour, vide si pas de données
	Plus         *Extreme      // jour le plus joué (nil si pas de courbe)
	Moins        *Extreme      // jour le moins joué (nil si pas de courbe)
	CensusAbsent bool          // true si le jeu n'est pas référencé par The Game Census (affiche une petite note)
	LienBouton   string        // adresse du bouton du bas (Steam ou FreeToGame)
	LibelleLien  string        // texte du bouton
}

// Extreme : un jour remarquable de la courbe, déjà mis en forme pour l'affichage.
type Extreme struct {
	Date    string // ex : "12/08"
	Joueurs string // ex : "37 000"
}

// Census : le nombre de joueurs d'un jeu (2e API : The Game Census).
type Census struct {
	Current int    // joueurs en ce moment : ccu.latest
	Peak    int    // pic sur 30 jours : ccu.peak_30d
	Date    string // jour du dernier relevé, ex : "20/11" : ccu.latest_at
}

type pageErreur struct {
	Base
	Code    int
	Message string
}

// JeuDetail : la réponse de https://www.freetogame.com/api/game?id=...
type JeuDetail struct {
	Description string `json:"description"`
	GameURL     string `json:"game_url"`
	MinReq      struct {
		OS        string `json:"os"`
		Processor string `json:"processor"`
		Memory    string `json:"memory"`
		Graphics  string `json:"graphics"`
		Storage   string `json:"storage"`
	} `json:"minimum_system_requirements"`
	Screenshots []struct {
		Image string `json:"image"`
	} `json:"screenshots"`
}

// render lit les gabarits à chaque appel (pratique : on modifie le HTML, on rafraîchit la page).
func render(w http.ResponseWriter, code int, nom string, data any) {
	tpl, err := template.ParseGlob("templates/*.html")
	if err != nil {
		log.Println("gabarits :", err)
		http.Error(w, "erreur interne", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := tpl.ExecuteTemplate(&buf, nom, data); err != nil {
		log.Println("gabarit", nom, ":", err)
		http.Error(w, "erreur interne", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	_, _ = buf.WriteTo(w)
}

// erreur affiche la page "GAME OVER" avec le bon code HTTP (400, 404, 502...).
func erreur(w http.ResponseWriter, code int, message string) {
	render(w, code, "erreur.html", pageErreur{Base: Base{Titre: "Erreur"}, Code: code, Message: message})
}

// Exemple d'utilisation dans un handler :
//   render(w, http.StatusOK, "index.html", pageIndex{Base: Base{Titre: "Accueil", Nav: "accueil"}, ...})
