package main

import (
	"fmt"
	"net/url"
	"sort"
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
		Page:     1,
		PerPage:  10,
	}

	if len(c.Q) > 50 {
		return c, false
	}

	if v := q.Get("year"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < anneeMin || n > anneeMax {
			return c, false
		}
		c.Year = n
	}

	switch c.Sort {
	case "", "nom", "date", "ancien", "joueurs":
	default:
		return c, false
	}

	if v := q.Get("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return c, false
		}
		c.Page = n
	}

	switch q.Get("per") {
	case "", "10":
	case "20":
		c.PerPage = 20
	case "30":
		c.PerPage = 30
	default:
		return c, false
	}

	return c, true
}

// correspond dit si un jeu passe la recherche ET tous les filtres.
func correspond(j Jeu, c Criteres) bool {
	if c.Q != "" {
		q := strings.ToLower(c.Q)
		if !strings.Contains(strings.ToLower(j.Title), q) &&
			!strings.Contains(strings.ToLower(j.ShortDescription), q) {
			return false
		}
	}
	if c.Genre != "" && j.Genre != c.Genre {
		return false
	}
	if c.Platform != "" && !strings.Contains(j.Platform, c.Platform) {
		return false
	}
	// dates AAAA-MM-JJ : comparables comme du texte
	if c.Year != 0 && j.ReleaseDate < fmt.Sprintf("%04d-01-01", c.Year) {
		return false
	}
	return true
}

// filtrer retourne une NOUVELLE liste : le cache n'est jamais modifié.
func filtrer(liste []Jeu, c Criteres) []Jeu {
	resultat := []Jeu{}
	for _, j := range liste {
		if correspond(j, c) {
			resultat = append(resultat, j)
		}
	}
	return resultat
}

// trier range la liste : "date" = plus récents d'abord, "ancien" = plus anciens d'abord, sinon ordre alphabétique.
func trier(liste []Jeu, tri string) {
	titre := func(j Jeu) string { return strings.ToLower(j.Title) }

	switch tri {
	case "ancien":
		sort.SliceStable(liste, func(i, j int) bool {
			if liste[i].ReleaseDate != liste[j].ReleaseDate {
				return liste[i].ReleaseDate < liste[j].ReleaseDate
			}
			return titre(liste[i]) < titre(liste[j])
		})
	case "date":
		sort.SliceStable(liste, func(i, j int) bool {
			if liste[i].ReleaseDate != liste[j].ReleaseDate {
				return liste[i].ReleaseDate > liste[j].ReleaseDate
			}
			return titre(liste[i]) < titre(liste[j])
		})
	case "joueurs":
		sort.SliceStable(liste, func(i, j int) bool {
			if liste[i].Players != liste[j].Players {
				return liste[i].Players > liste[j].Players
			}
			return titre(liste[i]) < titre(liste[j])
		})
	default:
		sort.SliceStable(liste, func(i, j int) bool {
			return titre(liste[i]) < titre(liste[j])
		})
	}
}

// paginer découpe la liste en pages et construit les liens précédent/suivant.
func paginer(liste []Jeu, c Criteres, q url.Values) Resultat {
	total := len(liste)
	nbPages := (total + c.PerPage - 1) / c.PerPage
	if nbPages == 0 {
		nbPages = 1
	}
	numero := min(c.Page, nbPages)
	debut := (numero - 1) * c.PerPage
	fin := min(debut+c.PerPage, total)

	r := Resultat{Games: liste[debut:fin], Page: numero, TotalPages: nbPages, Total: total}

	lien := func(n int) string {
		v := url.Values{}
		for cle, val := range q { // on garde la recherche, les filtres et le tri
			v[cle] = val
		}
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

// distincts liste les valeurs différentes d'un champ (pour les menus déroulants).
func distincts(jeux []Jeu, champ func(Jeu) string) []string {
	vus := map[string]bool{}
	liste := []string{}
	for _, j := range jeux {
		if v := champ(j); v != "" && !vus[v] {
			vus[v] = true
			liste = append(liste, v)
		}
	}
	sort.Strings(liste)
	return liste
}

// plateformes liste chaque plateforme une seule fois, en séparant les combinaisons.
func plateformes(jeux []Jeu) []string {
	vus := map[string]bool{}
	liste := []string{}
	for _, j := range jeux {
		for _, p := range strings.Split(j.Platform, ",") {
			p = strings.TrimSpace(p)
			if p != "" && !vus[p] {
				vus[p] = true
				liste = append(liste, p)
			}
		}
	}
	sort.Strings(liste)
	return liste
}
