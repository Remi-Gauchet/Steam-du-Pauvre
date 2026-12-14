package main

// vues.go : les données que chaque page HTML attend, et la fonction qui affiche un gabarit.
// La logique (recherche, filtres, tri, pagination, graphique) reste dans les autres fichiers.

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strings"
)

// Base : les trois champs que TOUTES les pages doivent envoyer (utilisés par layout.html).
type Base struct {
	Titre string // titre de l'onglet
	Nav   string // "accueil", "catalogue", "favoris", "apropos", "FAQ" : surligne le menu
	Query string // texte de la recherche (vide si aucune)
	Theme string // "light", "dark" ou "" (= on suit l'appareil) : lu dans le cookie, voir themeDe
	Langue string // "fr" ou "en" : lu dans l'adresse (?lang=) ou le cookie, voir langueDe (langue.go)

	AvecCensus   bool // true quand la 2e API (The Game Census) est utilisée : ajoute sa source au pied de page
	AvecFortnite bool // true pour la fiche de Fortnite (Fortnite Data API d'Epic Games) : ajoute sa source au pied de page
}

type pageIndex struct {
	Base
	TotalGames, TotalGenres int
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
	Detail       *JeuDetail    // nil si la route /api/game?id= a échoué : la fiche garde la description courte
	Census       *Census       // nil si le jeu n'est pas sur Steam ou si The Game Census ne répond pas
	ChartSVG     template.HTML // courbe des joueurs jour par jour, vide si pas de données
	Plus         *Extreme      // jour le plus joué (nil si pas de courbe)
	Moins        *Extreme      // jour le moins joué (nil si pas de courbe)
	CensusAbsent bool          // true si le jeu n'est pas référencé par The Game Census (affiche une petite note)
	EstFavori    bool          // true si le jeu est dans la liste de favoris : le cœur est alors rouge
	LienBouton   string        // adresse du bouton du bas (Steam ou FreeToGame)
	LibelleLien  string        // texte du bouton
	TitreCourbe  string        // titre du graphique ("" = titre habituel de The Game Census)
}

// Census : le nombre de joueurs d'un jeu (2e API : The Game Census).
type Census struct {
	Current    int    // joueurs en ce moment : ccu.latest
	Peak       int    // pic sur 30 jours : ccu.peak_30d
	Date       string // jour du dernier relevé, ex : "20/11" : ccu.latest_at
	LibellePic string // ex : "Pic de la veille" ("" = "Pic sur 30 jours", la valeur de The Game Census)
	DatePic    string // date ajoutée après le libellé du pic, ex : "27/11" ("" = rien)
	Note       string // précision affichée sous le compteur, ex : "Toutes plateformes confondues" ("" = rien)
}

// vueFavoris : la page /favoris.
type vueFavoris struct {
	Base
	Games []Jeu // les jeux en favori
}

type pageErreur struct {
	Base
	Code    int
	Message string
}

// JeuDetail : la réponse de https://www.freetogame.com/api/game?id=...
// Seule la description longue est affichée sur la fiche : on ne décode que ce champ.
type JeuDetail struct {
	Description string `json:"description"`
}

// render lit les gabarits à chaque appel (pratique : on modifie le HTML, on rafraîchit la page).
func render(w http.ResponseWriter, code int, nom string, data any) {
	// La langue de la page : toutes nos pages contiennent Base, qui a la méthode Lang().
	lang := "fr"
	if l, ok := data.(interface{ Lang() string }); ok {
		lang = l.Lang()
	}
	if lang == "en" && nom == "apropos.html" {
		nom = "apropos.en.html" // la page « À propos » a une version anglaise entière
	}
	// Les fonctions de traduction sont créées pour CETTE page : elles « connaissent » sa langue.
	// Dans un gabarit : {{t "Catalogue"}}, {{tg .Genre}}, {{tp .Platform}}, {{tdesc .Texte}}...
	attente := false // passe à true si une description est en cours de traduction
	funcs := template.FuncMap{
		"t":  func(s string) string { return t(lang, s) },
		"tg": func(s string) string { return tg(lang, s) },
		"tp": func(s string) string { return tp(lang, s) },
		// description d'une fiche (traduite en priorité) et d'une carte (en second)
		"tdesc": func(s string) string { return descriptionTraduite(lang, s, true, &attente) },
		"tcarte": func(s string) string { return descriptionTraduite(lang, s, false, &attente) },
		// petite phrase sous la description : « Traduit automatiquement » ou « texte original »
		"notedesc": func(s string) string { return noteDescription(lang, s) },
	}
	tpl, err := template.New("").Funcs(funcs).ParseGlob("templates/*.html")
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
	// Des descriptions sont en cours de traduction : la page se recharge toute seule dans 2 secondes
	// (sauf si la limite du jour de MyMemory est atteinte : ça ne servirait à rien).
	if attente && code == http.StatusOK && !quotaBloque() {
		page := strings.Replace(buf.String(), "</head>", "<meta http-equiv=\"refresh\" content=\"2\">\n</head>", 1)
		buf.Reset()
		buf.WriteString(page)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	_, _ = buf.WriteTo(w)
}

// erreur affiche la page "GAME OVER" avec le bon code HTTP (400, 404, 502...).
func erreur(w http.ResponseWriter, r *http.Request, code int, message string) {
	render(w, code, "erreur.html", pageErreur{Base: Base{Titre: "Erreur", Theme: themeDe(r), Langue: langueDe(r)}, Code: code, Message: message})
}

// themeDe lit le thème choisi par le visiteur dans le cookie "theme".
// Retourne "" si le visiteur n'a rien choisi : la page suit alors le réglage de son appareil.
func themeDe(r *http.Request) string {
	c, err := r.Cookie("theme")
	if err != nil || (c.Value != "light" && c.Value != "dark") {
		return ""
	}
	return c.Value
}

// handleTheme : /theme?mode=light ou /theme?mode=dark
// Enregistre le choix dans un cookie (une simple préférence, aucune donnée personnelle)
// puis renvoie le visiteur sur la page où il était.
func handleTheme(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("mode")
	if mode != "light" && mode != "dark" {
		erreur(w, r, http.StatusBadRequest, "Thème invalide.")
		return
	}
	log.Println("thème choisi :", mode)
	http.SetCookie(w, &http.Cookie{
		Name: "theme", Value: mode, Path: "/",
		MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode,
	})
	retour := "/"
	// on ne revient que sur une page de NOTRE site (évite de rediriger vers un site extérieur)
	if u, err := url.Parse(r.Referer()); err == nil && u.Host == r.Host && strings.HasPrefix(u.Path, "/") {
		retour = u.RequestURI()
	}
	http.Redirect(w, r, retour, http.StatusSeeOther)
}
