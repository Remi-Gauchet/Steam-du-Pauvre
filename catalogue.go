package main

// catalogue.go : la recherche, les filtres, le tri et la pagination du catalogue.
// Rien ici n'appelle d'API : ces fonctions reçoivent une liste de jeux et la transforment.

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

const (
	anneeMin = 1970
	anneeMax = 2100
)

// Criteres : ce que le visiteur a demandé dans l'adresse.
type Criteres struct {
	Q, Genre, Platform string
	Year               int // 0 = pas de filtre
	Sort               string
	Page, PerPage      int
}

// Resultat : une page de jeux, et de quoi construire les liens.
type Resultat struct {
	Games            []Jeu
	Page, TotalPages int
	Total            int
	PrevURL, NextURL string // vides s'il n'y a pas de page voisine
}

// lireCriteres lit et valide les paramètres de l'adresse.
// Le booléen vaut false si l'un d'eux est invalide (=> erreur 400).
func lireCriteres(q url.Values) (Criteres, bool) {
	c := Criteres{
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

	okTri := slices.Contains([]string{"", "nom", "date", "ancien", "joueurs"}, c.Sort)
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

// filtrer retourne une NOUVELLE liste avec les jeux qui passent la recherche ET tous les filtres :
// le cache n'est jamais modifié.
func filtrer(liste []Jeu, c Criteres) []Jeu {
	q := strings.ToLower(c.Q)
	dateMin := ""
	if c.Year != 0 {
		dateMin = fmt.Sprintf("%04d-01-01", c.Year) // dates AAAA-MM-JJ : comparables comme du texte
	}

	resultat := []Jeu{}
	for _, j := range liste {
		switch {
		case q != "" && !strings.Contains(strings.ToLower(j.Title), q) &&
			!strings.Contains(strings.ToLower(j.ShortDescription), q):
		case c.Genre != "" && j.Genre != c.Genre:
		case c.Platform != "" && !strings.Contains(j.Platform, c.Platform):
		case j.ReleaseDate < dateMin:
		default: // aucune condition éliminatoire : le jeu est gardé
			resultat = append(resultat, j)
		}
	}
	return resultat
}

// trier range la liste : "date" = plus récents d'abord, "ancien" = plus anciens d'abord,
// "joueurs" = plus joués d'abord. À égalité (et pour "nom"), ordre alphabétique.
func trier(liste []Jeu, tri string) {
	slices.SortStableFunc(liste, func(a, b Jeu) int {
		var c int
		switch tri {
		case "date":
			c = cmp.Compare(b.ReleaseDate, a.ReleaseDate)
		case "ancien":
			c = cmp.Compare(a.ReleaseDate, b.ReleaseDate)
		case "joueurs":
			c = cmp.Compare(b.Players, a.Players)
		}
		if c != 0 {
			return c
		}
		return cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})
}

// paginer découpe la liste en pages et construit les liens précédent/suivant.
func paginer(liste []Jeu, c Criteres, q url.Values) Resultat {
	total := len(liste)
	nbPages := max(1, (total+c.PerPage-1)/c.PerPage) // au moins une page, même vide
	numero := min(c.Page, nbPages)
	debut := (numero - 1) * c.PerPage
	fin := min(debut+c.PerPage, total)

	r := Resultat{Games: liste[debut:fin], Page: numero, TotalPages: nbPages, Total: total}

	lien := func(n int) string {
		v := maps.Clone(q) // on garde la recherche, les filtres et le tri
		v.Set("page", strconv.Itoa(n))
		return "/catalogue?" + v.Encode()
	}
	if numero > 1 {
		r.PrevURL = lien(numero - 1)
	}
	if numero < nbPages {
		r.NextURL = lien(numero + 1)
	}
	return r
}

// distincts liste chaque valeur d'un champ une seule fois, triée (pour les menus déroulants).
// Les combinaisons comme "PC (Windows), Web Browser" sont séparées en deux valeurs.
func distincts(jeux []Jeu, champ func(Jeu) string) []string {
	vus := map[string]bool{}
	for _, j := range jeux {
		for _, v := range strings.Split(champ(j), ",") {
			if v = strings.TrimSpace(v); v != "" {
				vus[v] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(vus))
}

func genres(j Jeu) string      { return j.Genre }
func plateformes(j Jeu) string { return j.Platform }
