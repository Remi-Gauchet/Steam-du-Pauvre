// Package web est la couche du haut : elle reçoit les requêtes HTTP, appelle la couche metier,
// puis remplit les gabarits HTML. C'est la seule couche qui connaît net/http et html/template.
//
// Elle n'importe QUE metier : jamais api ni stockage directement.
package web

// vues.go : les données que chaque page HTML attend, et la fonction qui affiche un gabarit.
// La logique (recherche, filtres, tri, pagination) est dans la couche metier.

import (
	"bytes"
	"cmp"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strings"

	"SteamDuPauvre/internal/metier"
)

// Base : les trois champs que TOUTES les pages doivent envoyer (utilisés par layout.html).
type Base struct {
	Titre  string // titre de l'onglet
	Nav    string // "accueil", "catalogue", "favoris", "apropos", "FAQ" : surligne le menu
	Query  string // texte de la recherche (vide si aucune)
	Theme  string // "light", "dark" ou "" (= on suit l'appareil) : lu dans le cookie, voir themeDe
	Langue string // "fr" ou "en" : lu dans l'adresse (?lang=) ou le cookie, voir langueDe

	ThemeAnime bool // true juste après un clic sur l'interrupteur jour / nuit : le CSS joue son animation

	AvecCensus   bool // true quand la 2e API (The Game Census) est utilisée : ajoute sa source au pied de page
	AvecFortnite bool // true pour la fiche de Fortnite (Fortnite Data API d'Epic Games) : ajoute sa source au pied de page
}

type pageIndex struct {
	Base
	TotalGames int
	Nouveautes []metier.Jeu // les jeux les plus récents (6 par exemple)
	Populaires []metier.Jeu // les jeux les plus joués (vide tant que les joueurs ne sont pas chargés)
	Batons     []Baton      // l'histogramme 3D des genres (voir histogramme.go)
}

type pageCatalogue struct {
	Base
	metier.Resultat                    // les jeux de la page courante, numéro de page, liens précédent / suivant
	PerPage                     int    // nombre de jeux par page choisi
	PerPageChoices              []int  // {10, 20, 30}
	Genre, Platform, Year, Sort string // valeurs choisies : le formulaire les garde
	Genres, Platforms           []string
	HasPlayers                  bool // true quand les jeux ont un nombre de joueurs (2e API) : ajoute le tri par joueurs
}

// DonneesCensus : les joueurs d'un jeu, prêts pour fiche.html (chiffres de la couche metier + courbe SVG).
type DonneesCensus struct {
	Census      *metier.Census // nil si pas de nombre de joueurs
	ChartSVG    template.HTML  // vide si pas assez d'historique
	Plus        *Extreme       // jour le plus joué (nil si pas de courbe)
	Moins       *Extreme       // jour le moins joué (nil si pas de courbe)
	TitreCourbe string         // titre du graphique ("" = titre habituel de The Game Census)
	Absent      bool           // true seulement si le jeu n'est pas référencé par The Game Census
}

// donneesCensus dessine la courbe à partir des chiffres reçus de la couche metier.
func donneesCensus(f metier.Frequentation) DonneesCensus {
	d := DonneesCensus{Census: f.Census, TitreCourbe: f.TitreCourbe, Absent: f.Absent}
	d.ChartSVG, d.Plus, d.Moins = courbeJours(f.Points)
	return d
}

type pageFiche struct {
	Base
	DonneesCensus // joueurs, courbe, extrêmes, titre de la courbe, Absent (voir plus haut)
	Game          metier.Jeu
	Detail        *metier.JeuDetail // nil si la route /api/game?id= a échoué : la fiche garde la description courte
	LienBouton    string            // adresse du bouton du bas (Steam, Epic Games ou FreeToGame)
	LibelleLien   string            // texte du bouton
}

// vueCoeur : la mini-page /coeur (le cœur seul, affiché dans une iframe sur la fiche).
type vueCoeur struct {
	Base
	ID        int
	Title     string // pour le texte lu par les lecteurs d'écran (« Ajouter X aux favoris »)
	EstFavori bool   // true si le jeu est dans la liste de favoris : le cœur est alors rouge
	Anime     bool   // true juste après un ajout : le CSS joue l'animation du cœur
}

// vueFavoris : la page /favoris.
type vueFavoris struct {
	Base
	Games []metier.Jeu // les jeux en favori
}

type pageErreur struct {
	Base
	Code    int
	Message string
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
		"tdesc":  func(s string) string { return descriptionTraduite(lang, s, true, &attente) },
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
	page := buf.Bytes()
	// Des descriptions sont en cours de traduction : la page se recharge toute seule dans 2 secondes
	// (sauf si la limite du jour de MyMemory est atteinte : ça ne servirait à rien).
	if attente && code == http.StatusOK && !metier.QuotaBloque() {
		page = bytes.Replace(page, []byte("</head>"), []byte("<meta http-equiv=\"refresh\" content=\"2\">\n</head>"), 1)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write(page)
}

// base remplit les champs communs à toutes les pages (thème et langue lus dans les cookies).
func base(r *http.Request, titre, nav string) Base {
	return Base{
		Titre: titre, Nav: nav, Theme: themeDe(r), Langue: langueDe(r),
		ThemeAnime: lireCookie(r, cookieAnime, animeValide) != "",
	}
}

// ---------- Les choix du visiteur (thème et langue), gardés dans un cookie ----------

func themeValide(v string) bool  { return v == "light" || v == "dark" }
func langueValide(v string) bool { return v == "fr" || v == "en" }
func animeValide(v string) bool  { return v == "1" }

// cookieAnime : posé pendant 1 seconde par HandleTheme, pour que la page suivante anime l'interrupteur.
const cookieAnime = "theme-anime"

// themeDe : "light", "dark", ou "" si le visiteur n'a rien choisi (la page suit alors le réglage de son appareil).
func themeDe(r *http.Request) string { return lireCookie(r, "theme", themeValide) }

// langueDe retourne "fr" ou "en". Ordre : ?lang= dans l'adresse, puis le cookie, puis "fr" par défaut.
func langueDe(r *http.Request) string {
	if l := r.URL.Query().Get("lang"); langueValide(l) {
		return l
	}
	return cmp.Or(lireCookie(r, "lang", langueValide), "fr")
}

// lireCookie retourne la valeur d'un cookie si elle est permise, sinon "".
func lireCookie(r *http.Request, nom string, valide func(string) bool) string {
	if c, err := r.Cookie(nom); err == nil && valide(c.Value) {
		return c.Value
	}
	return ""
}

// poserCookie retient un choix du visiteur pendant un an (une simple préférence, aucune donnée personnelle).
func poserCookie(w http.ResponseWriter, nom, valeur string) {
	http.SetCookie(w, &http.Cookie{
		Name: nom, Value: valeur, Path: "/",
		MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode,
	})
}

// enregistrerChoix fabrique la route d'un bouton de choix : elle lit le paramètre de l'adresse,
// le retient dans un cookie, puis renvoie le visiteur sur la page où il était.
func enregistrerChoix(cookie, param string, errInvalide error, valide func(string) bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v := r.URL.Query().Get(param)
		if !valide(v) {
			afficherErreur(w, r, errInvalide)
			return
		}
		poserCookie(w, cookie, v)
		http.Redirect(w, r, pagePrecedente(r), http.StatusSeeOther)
	}
}

var (
	choisirTheme = enregistrerChoix("theme", "mode", ErrThemeInvalide, themeValide)  // /theme?mode=light|dark
	HandleLangue = enregistrerChoix("lang", "lang", ErrLangueInvalide, langueValide) // /langue?lang=fr|en
)

// HandleTheme retient le thème choisi, et prévient la page suivante qu'elle doit animer l'interrupteur.
// Le cookie s'efface tout seul après 1 seconde : l'animation ne se rejoue pas sur les autres pages.
func HandleTheme(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieAnime, Value: "1", Path: "/",
		MaxAge: 1, SameSite: http.SameSiteLaxMode,
	})
	choisirTheme(w, r)
}

// AvecLangue enveloppe tout le serveur : si l'adresse contient ?lang=en (ou fr),
// on retient ce choix dans le cookie, pour que les pages suivantes restent dans cette langue.
func AvecLangue(suite http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if l := r.URL.Query().Get("lang"); langueValide(l) && r.URL.Path != "/langue" {
			poserCookie(w, "lang", l)
		}
		suite.ServeHTTP(w, r)
	})
}

// pagePrecedente : la page d'où vient le visiteur, pour l'y renvoyer après un clic sur un bouton.
// On ne revient que sur une page de NOTRE site (jamais vers un site extérieur), sinon sur l'accueil.
// On retire ?lang= de l'adresse : sinon l'ancienne langue l'emporterait sur le nouveau choix.
func pagePrecedente(r *http.Request) string {
	u, err := url.Parse(r.Referer())
	if err != nil || u.Host != r.Host || !strings.HasPrefix(u.Path, "/") {
		return "/"
	}
	q := u.Query()
	q.Del("lang")
	u.RawQuery = q.Encode()
	return u.RequestURI()
}
