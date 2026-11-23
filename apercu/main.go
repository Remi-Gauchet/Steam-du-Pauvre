// Serveur de TEST : affiche les pages HTML/CSS avec de fausses données (pour l'instant)
// Il ne remplace pas le vrai serveur de l'équipe, c'est juste pour travailler le design

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// true  = on simule la 2e API (nombre de joueurs)
// false = on simule le site avec FreeToGame seul (ce que vous testez en ce moment)
const avecCensus = false

// ---------- Données ----------

type Jeu struct {
	ID                   int
	Title                string
	ShortDescription     string
	Genre                string
	Platform             string
	Publisher            string
	Developer            string
	ReleaseDate          string
	Thumbnail            string
	FreeToGameProfileURL string
	Players              int
}

func g(id int, titre, desc, genre, sortie string, joueurs int) Jeu {
	if !avecCensus {
		joueurs = 0
	}
	return Jeu{ID: id, Title: titre, ShortDescription: desc, Genre: genre, Platform: "PC (Windows)",
		Publisher: "Éditeur d'exemple", Developer: "Studio d'exemple", ReleaseDate: sortie,
		Thumbnail: fmt.Sprintf("/placeholder/%d.svg", id), FreeToGameProfileURL: "https://www.freetogame.com",
		Players: joueurs}
}

var jeux = []Jeu{
	g(1, "Counter-Strike 2", "Le FPS tactique de Valve, en 5 contre 5.", "Shooter", "2012-08-21", 1482310),
	g(2, "Dota 2", "Deux équipes, une base à détruire.", "MOBA", "2013-07-09", 712804),
	g(3, "Apex Legends", "Battle royale en escouade.", "Battle Royale", "2019-02-04", 120455),
	g(4, "Team Fortress 2", "Neuf classes, du chaos et des chapeaux.", "Shooter", "2007-10-10", 58331),
	g(5, "Warframe", "Ninjas de l'espace en coopération.", "Action", "2013-03-25", 41007),
	g(6, "Path of Exile", "Le hack'n'slash qui n'en finit jamais.", "ARPG", "2013-10-23", 33912),
	g(7, "Destiny 2", "Tirer, looter, recommencer.", "Shooter", "2017-09-06", 27640),
	g(8, "Lost Ark", "MMO d'action aux gros combats.", "MMORPG", "2022-02-11", 19288),
	g(9, "War Thunder", "Chars, avions et navires de guerre.", "Simulation", "2013-08-15", 14876),
	g(10, "Counter-Strike: Source", "L'ancien classique, toujours debout.", "Shooter", "2004-11-01", 5120),
	g(11, "Brawlhalla", "Combat de plateforme à la Smash.", "Combat", "2017-10-17", 4702),
	g(12, "Realm of the Mad God", "MMO shoot'em up en pixel art.", "MMO", "2010-06-01", 1394),
	g(13, "Unturned", "Survie contre des zombies, en blocs.", "Survival", "2017-07-07", 8260),
	g(14, "Trackmania", "Des courses arcade ultra rapides.", "Racing", "2020-07-01", 6190),
	g(15, "Hearthstone", "Duels de cartes dans l'univers de Warcraft.", "Card Game", "2014-03-11", 0),
}

// ---------- Données envoyées aux gabarits (comme dans vues.go) ----------

type Base struct {
	Titre      string
	Nav        string
	Query      string
	AvecCensus bool
}

type pageIndex struct {
	Base
	TotalGames, TotalGenres int
	TotalPlayers            int
	TopGenre                string
	Nouveautes              []Jeu
	Genres                  []string
	GraphSVG                template.HTML
}

type pageCatalogue struct {
	Base
	Games                            []Jeu
	Total, Page, TotalPages, PerPage int
	PerPageChoices                   []int
	Genre, Platform, Year, Sort      string
	Genres, Platforms                []string
	PrevURL, NextURL                 string
	HasPlayers                       bool
}

type JeuDetail struct {
	Description string
}

type Census struct {
	Current int
	Peak    int
}

type pageFiche struct {
	Base
	Game     Jeu
	Detail   *JeuDetail
	Census   *Census
	ChartSVG template.HTML
}

type pageErreur struct {
	Base
	Code    int
	Message string
}

// ---------- Utilitaires ----------

// render relit les gabarits à chaque requête : on modifie le HTML, on rafraîchit, c'est à jour.
func render(w http.ResponseWriter, code int, nom string, data any) {
	tpl, err := template.ParseGlob("../templates/*.html")
	if err != nil {
		http.Error(w, "gabarits : "+err.Error(), 500)
		return
	}
	var buf bytes.Buffer
	if err := tpl.ExecuteTemplate(&buf, nom, data); err != nil {
		log.Println("erreur gabarit", nom, ":", err)
		http.Error(w, "erreur gabarit "+nom+" : "+err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	buf.WriteTo(w)
}

func base(titre, nav, query string) Base {
	return Base{Titre: titre, Nav: nav, Query: query, AvecCensus: avecCensus}
}

func erreur(w http.ResponseWriter, code int, msg string) {
	render(w, code, "erreur.html", pageErreur{Base: base("Erreur", "", ""), Code: code, Message: msg})
}

func genres() []string {
	vu := map[string]bool{}
	var res []string
	for _, j := range jeux {
		if !vu[j.Genre] {
			vu[j.Genre] = true
			res = append(res, j.Genre)
		}
	}
	sort.Strings(res)
	return res
}

// rang : 0 = le titre commence par q, 1 = le titre contient q, 2 = autre
func rang(titre, q string) int {
	t := strings.ToLower(titre)
	switch {
	case strings.HasPrefix(t, q):
		return 0
	case strings.Contains(t, q):
		return 1
	}
	return 2
}

// graphique en barres : nombre de jeux par genre (le vrai sera calculé par le serveur de l'équipe)
func graphe() template.HTML {
	compte := map[string]int{}
	for _, j := range jeux {
		compte[j.Genre]++
	}
	noms := genres()
	max := 1
	for _, n := range noms {
		if compte[n] > max {
			max = compte[n]
		}
	}
	var b strings.Builder
	b.WriteString(`<svg viewBox="0 0 600 220" role="img" aria-label="Nombre de jeux par genre">`)
	w := 600 / len(noms)
	for i, n := range noms {
		h := compte[n] * 140 / max
		x := i*w + 6
		cx := x + (w-12)/2
		label := n
		if len(label) > 8 {
			label = label[:8]
		}
		fmt.Fprintf(&b, `<rect class="barre" x="%d" y="%d" width="%d" height="%d"/><text x="%d" y="%d" text-anchor="middle">%d</text><text x="%d" y="205" text-anchor="middle">%s</text>`,
			x, 170-h, w-12, h, cx, 164-h, compte[n], cx, template.HTMLEscapeString(label))
	}
	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}

// ---------- Pages ----------

func accueil(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erreur(w, 404, "Cette adresse n'existe pas.")
		return
	}
	recents := append([]Jeu(nil), jeux...)
	sort.Slice(recents, func(a, b int) bool { return recents[a].ReleaseDate > recents[b].ReleaseDate })

	total := 0
	if avecCensus {
		par := append([]Jeu(nil), jeux...)
		sort.Slice(par, func(a, b int) bool { return par[a].Players > par[b].Players })
		for _, j := range par[:5] {
			total += j.Players
		}
	}
	compte := map[string]int{}
	topGenre := ""
	for _, j := range jeux {
		compte[j.Genre]++
		if compte[j.Genre] > compte[topGenre] {
			topGenre = j.Genre
		}
	}
	render(w, 200, "index.html", pageIndex{
		Base: base("Accueil", "accueil", ""), TotalGames: 416, TotalGenres: len(genres()),
		TotalPlayers: total, TopGenre: topGenre, Nouveautes: recents[:6], Genres: genres(), GraphSVG: graphe(),
	})
}

func catalogue(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query()
	q := strings.ToLower(strings.TrimSpace(v.Get("q")))
	genre := v.Get("genre")
	tri := v.Get("sort")
	if tri == "" {
		tri = "nom"
	}
	per := 10
	if p, err := strconv.Atoi(v.Get("per")); err == nil && (p == 10 || p == 20 || p == 30) {
		per = p
	}
	page := 1
	if s := v.Get("page"); s != "" {
		p, err := strconv.Atoi(s)
		if err != nil || p < 1 {
			erreur(w, 400, "Le numéro de page est invalide.")
			return
		}
		page = p
	}

	var res []Jeu
	for _, j := range jeux {
		if genre != "" && j.Genre != genre {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(j.Title), q) &&
			!strings.Contains(strings.ToLower(j.ShortDescription), q) {
			continue
		}
		res = append(res, j)
	}
	sort.SliceStable(res, func(a, b int) bool {
		if q != "" {
			ra, rb := rang(res[a].Title, q), rang(res[b].Title, q)
			if ra != rb {
				return ra < rb
			}
		}
		switch tri {
		case "date":
			return res[a].ReleaseDate > res[b].ReleaseDate
		case "ancien":
			return res[a].ReleaseDate < res[b].ReleaseDate
		case "joueurs":
			return res[a].Players > res[b].Players
		}
		return res[a].Title < res[b].Title
	})

	pages := (len(res) + per - 1) / per
	if pages < 1 {
		pages = 1
	}
	if page > pages {
		page = pages
	}
	debut, fin := (page-1)*per, page*per
	if fin > len(res) {
		fin = len(res)
	}
	if debut > fin {
		debut = fin
	}
	lien := func(p int) string {
		u := url.Values{}
		u.Set("page", strconv.Itoa(p))
		if q != "" {
			u.Set("q", v.Get("q"))
		}
		if genre != "" {
			u.Set("genre", genre)
		}
		u.Set("sort", tri)
		u.Set("per", strconv.Itoa(per))
		return "/catalogue?" + u.Encode()
	}
	d := pageCatalogue{
		Base:  base("Catalogue", "catalogue", v.Get("q")),
		Games: res[debut:fin], Total: len(res), Page: page, TotalPages: pages, PerPage: per,
		PerPageChoices: []int{10, 20, 30}, Genre: genre, Platform: v.Get("platform"),
		Year: v.Get("year"), Sort: tri, Genres: genres(), Platforms: []string{"PC (Windows)"},
		HasPlayers: avecCensus,
	}
	if page > 1 {
		d.PrevURL = lien(page - 1)
	}
	if page < pages {
		d.NextURL = lien(page + 1)
	}
	render(w, 200, "catalogue.html", d)
}

func fiche(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		erreur(w, 400, "L'identifiant du jeu est invalide.")
		return
	}
	var j *Jeu
	for k := range jeux {
		if jeux[k].ID == id {
			j = &jeux[k]
		}
	}
	if j == nil {
		erreur(w, 404, "Ce jeu n'existe pas dans le catalogue.")
		return
	}
	d := pageFiche{
		Base:   base(j.Title, "catalogue", ""),
		Game:   *j,
		Detail: &JeuDetail{Description: "Description longue du jeu, fournie par la route /api/game?id= de FreeToGame."},
	}
	if avecCensus && j.Players > 0 {
		d.Census = &Census{Current: j.Players, Peak: j.Players * 109 / 100}
		var pts []string
		for k := 0; k < 30; k++ {
			val := 0.5 + 0.4*math.Sin(float64(k)/3+float64(id))
			pts = append(pts, fmt.Sprintf("%d,%d", 40+k*19, 160-int(val*120)))
		}
		d.ChartSVG = template.HTML(`<svg viewBox="0 0 600 200" role="img" aria-label="Joueurs par jour"><g stroke="#2c2460"><path d="M40 40H590M40 100H590M40 160H590"/></g><polyline class="courbe" points="` +
			strings.Join(pts, " ") + `"/></svg>`)
	}
	render(w, 200, "fiche.html", d)
}

func aPropos(w http.ResponseWriter, r *http.Request) {
	render(w, 200, "apropos.html", base("À propos", "apropos", ""))
}

// Suggestions pour la barre de recherche (lues par static/suggest.js)
func suggestions(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if q == "" || len(q) > 50 {
		http.Error(w, "paramètre invalide", 400)
		return
	}
	type S struct {
		ID      int    `json:"id"`
		Title   string `json:"title"`
		Genre   string `json:"genre"`
		Players int    `json:"players"`
	}
	var res []Jeu
	for _, j := range jeux {
		if strings.Contains(strings.ToLower(j.Title), q) {
			res = append(res, j)
		}
	}
	sort.SliceStable(res, func(a, b int) bool {
		ra, rb := rang(res[a].Title, q), rang(res[b].Title, q)
		if ra != rb {
			return ra < rb
		}
		return res[a].Title < res[b].Title
	})
	out := []S{}
	for _, j := range res {
		if len(out) == 6 {
			break
		}
		out = append(out, S{j.ID, j.Title, j.Genre, j.Players})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// Fausses miniatures (à la place des vraies images de FreeToGame)
func placeholder(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/placeholder/"), ".svg"))
	pal := [][2]string{{"#ff3d81", "#5a1d5f"}, {"#3df5ff", "#1d3f6b"}, {"#ffd84a", "#7a3b00"},
		{"#5dff7a", "#1b4b3a"}, {"#a99fd6", "#2c2460"}, {"#ff3d81", "#ffd84a"}}
	c := pal[id%len(pal)]
	w.Header().Set("Content-Type", "image/svg+xml")
	fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 365 206"><defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient></defs><rect width="365" height="206" fill="url(#g)"/><path transform="translate(139 79) scale(8)" fill="#fff" fill-opacity=".85" fill-rule="evenodd" d="M2 0h1v1h1v1h3V1h1V0h1v1h-1v1h1v1h1v3h-1v1h-1V6h-1v1H8V6H3v1H2V6H1v1H0V3h1V2h1V1H2zM3 3v1h1V3zm4 0v1h1V3z"/></svg>`, c[0], c[1])
}

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("../static"))))
	http.HandleFunc("/placeholder/", placeholder)
	http.HandleFunc("/suggestions", suggestions)
	http.HandleFunc("/catalogue", catalogue)
	http.HandleFunc("/jeu", fiche)
	http.HandleFunc("/a-propos", aPropos)
	http.HandleFunc("/", accueil)

	fmt.Println("Serveur de test sur http://localhost:8080  (Ctrl+C pour arrêter)")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
