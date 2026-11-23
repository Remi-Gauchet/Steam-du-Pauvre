package main

import (
	"fmt"
	"net/url"
)

func afficherPage(titre string, q url.Values, jeux []Jeu) {
	fmt.Println("===", titre)
	c, ok := lireCriteres(q)
	if !ok {
		fmt.Println("=> paramètre invalide (400)")
		return
	}
	liste := filtrer(jeux, c)
	trier(liste, c.Sort)
	r := paginer(liste, c, q)
	fmt.Printf("%d résultats, page %d/%d\n", r.Total, r.Page, r.TotalPages)
	for _, j := range r.Games {
		fmt.Println(" -", j.Title, "|", j.Genre, "|", j.Platform, "|", j.ReleaseDate)
	}
	fmt.Println("précédent :", r.PrevURL, "| suivant :", r.NextURL)
}

func main() {
	jeux, err := Collection()
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}

	fmt.Println("Genres :", distincts(jeux, func(j Jeu) string { return j.Genre }))
	fmt.Println("Plateformes :", plateformes(jeux))

	afficherPage("sans critère", url.Values{}, jeux)
	afficherPage("recherche war", url.Values{"q": {"war"}}, jeux)
	afficherPage("combiné", url.Values{"genre": {"MMORPG"}, "year": {"2015"}, "sort": {"date"}}, jeux)
	afficherPage("page 2 de 20", url.Values{"per": {"20"}, "page": {"2"}, "q": {"war"}}, jeux)
	afficherPage("année invalide", url.Values{"year": {"abc"}}, jeux)
	afficherPage("aucun résultat", url.Values{"q": {"zzzzzz"}}, jeux)
}
