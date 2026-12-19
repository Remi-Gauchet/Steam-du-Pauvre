// Package metier contient les règles du site : ce que fait le catalogue (recherche, filtres, tri,
// pagination), le suivi des joueurs, les favoris, la traduction des descriptions.
//
// Il utilise la couche api (pour les données) et la couche stockage (pour les fichiers),
// mais ne sait rien du HTML ni des requêtes HTTP : c'est le travail de la couche web.
package metier

// catalogue.go : la recherche, les filtres, le tri et la pagination du catalogue.
// Ces fonctions reçoivent une liste de jeux et la transforment : elles n'appellent aucune API.

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"SteamDuPauvre/internal/api"
)

// Les types de la couche api, renommés ici : la couche web n'a besoin d'importer QUE metier.
type (
	Jeu           = api.Jeu
	JeuDetail     = api.JeuDetail
	Census        = api.Census
	PointJour     = api.PointJour
	Frequentation = api.Frequentation
)

// Les erreurs que la couche metier peut renvoyer. La couche web choisit la page à afficher
// pour chacune (voir web/erreurs.go) : ici, on dit seulement CE QUI s'est passé.
var (
	ErrCatalogueIndisponible = errors.New("catalogue FreeToGame indisponible") // l'API ne répond pas
	ErrJeuIntrouvable        = errors.New("jeu introuvable")                   // l'identifiant n'est pas dans le catalogue
	ErrFavoriNonEnregistre   = errors.New("favori non enregistré")             // le fichier favoris.json n'a pas pu être écrit
)

// Tris : les valeurs de tri acceptées dans l'adresse (?sort=...).
var Tris = []string{"nom", "date", "ancien", "joueurs"}

// Criteres : ce que le visiteur a demandé (lu et vérifié par la couche web).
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
	PrevURL, NextURL string // vides s'il n'y a pas de page voisine (remplis par la couche web)
}

// Collection retourne la liste des jeux (depuis le cache de la couche api si elle est récente).
// Attention : c'est la liste du cache, il ne faut jamais la modifier (voir CollectionAvecJoueurs).
// En cas d'échec, l'erreur « enveloppe » ErrCatalogueIndisponible : errors.Is la reconnaît,
// et le message garde le détail de l'API pour le terminal.
func Collection() ([]Jeu, error) {
	jeux, err := api.Jeux()
	if err != nil {
		return nil, fmt.Errorf("%w : %w", ErrCatalogueIndisponible, err)
	}
	return jeux, nil
}

// JeuParID cherche un jeu précis dans la collection.
// Erreurs possibles : ErrCatalogueIndisponible (l'API ne répond pas) ou ErrJeuIntrouvable.
func JeuParID(id int) (Jeu, error) {
	jeux, err := Collection()
	if err != nil {
		return Jeu{}, err
	}
	for _, j := range jeux {
		if j.ID == id {
			return j, nil
		}
	}
	return Jeu{}, ErrJeuIntrouvable
}

// DetailParID retourne la description longue d'un jeu.
func DetailParID(id int) (*JeuDetail, error) {
	return api.Detail(id)
}

// Filtrer retourne une NOUVELLE liste avec les jeux qui passent la recherche ET tous les filtres :
// le cache n'est jamais modifié.
func Filtrer(liste []Jeu, c Criteres) []Jeu {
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

// Trier range la liste : "date" = plus récents d'abord, "ancien" = plus anciens d'abord,
// "joueurs" = plus joués d'abord. À égalité (et pour "nom"), ordre alphabétique.
func Trier(liste []Jeu, tri string) {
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

// Premiers retourne les n premiers jeux selon un tri. On trie une COPIE : la liste reçue ne bouge pas.
func Premiers(jeux []Jeu, tri string, n int) []Jeu {
	copie := slices.Clone(jeux)
	Trier(copie, tri)
	return copie[:min(n, len(copie))]
}

// Paginer découpe la liste en pages. Les liens précédent / suivant sont ajoutés par la couche web.
func Paginer(liste []Jeu, c Criteres) Resultat {
	total := len(liste)
	nbPages := max(1, (total+c.PerPage-1)/c.PerPage) // au moins une page, même vide
	numero := min(c.Page, nbPages)
	debut := (numero - 1) * c.PerPage
	fin := min(debut+c.PerPage, total)
	return Resultat{Games: liste[debut:fin], Page: numero, TotalPages: nbPages, Total: total}
}

// Distincts liste chaque valeur d'un champ une seule fois, triée (pour les menus déroulants).
// Les combinaisons comme "PC (Windows), Web Browser" sont séparées en deux valeurs.
func Distincts(jeux []Jeu, champ func(Jeu) string) []string {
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

func Genres(j Jeu) string      { return j.Genre }
func Plateformes(j Jeu) string { return j.Platform }

// CompteParGenre compte les jeux de chaque genre (pour l'histogramme de l'accueil).
func CompteParGenre(jeux []Jeu) map[string]int {
	compte := map[string]int{}
	for _, j := range jeux {
		if j.Genre != "" {
			compte[j.Genre]++
		}
	}
	return compte
}
