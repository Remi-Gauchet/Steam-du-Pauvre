package main

// histogramme.go : le graphique en bâtons 3D de la page d'accueil (un bâton par genre).
//
// Go fait tous les calculs : compter les jeux de chaque genre, ranger les bâtons du plus petit
// au plus grand, calculer leur hauteur et leurs couleurs.
// Le dessin en 3D, le changement de couleur et la petite étiquette au survol sont faits en CSS
// (section « Histogramme 3D » de style.css) : aucun JavaScript.

import (
	"cmp"
	"fmt"
	"html/template"
	"math"
	"slices"
	"strings"
)

// genresFusionnes : genres de FreeToGame qui veulent dire la même chose -> nom que l'on garde.
// La fusion est faite dès le chargement des jeux (voir ChargerJeux dans freetogame.go) :
// le graphique, le filtre du catalogue et les fiches affichent donc tous le même genre.
// Pour fusionner deux autres genres, il suffit d'ajouter une ligne ici.
var genresFusionnes = map[string]string{
	"ARPG":        "Action RPG", // ARPG = Action RPG en abrégé
	"Card":        "Card Game",  // affiché « Jeu de cartes » en français (voir genresFr dans langue.go)
	"Action Game": "Action",
	"MMOARPG":     "MMORPG", // un MMO action-RPG reste un MMORPG
}

// genreUnifie retourne le nom gardé pour un genre (le genre lui-même s'il n'a pas de doublon).
func genreUnifie(genre string) string {
	if nom, ok := genresFusionnes[genre]; ok {
		return nom
	}
	return genre
}

// Taille des bâtons, en pixels. Le plus grand genre mesure hauteurMax × largeurMax.
//
// La hauteur ET la largeur suivent la racine carrée du nombre de jeux (voir taille).
// Ainsi la SURFACE du bâton (hauteur × largeur) reste proportionnelle au nombre de jeux,
// tout en laissant voir les petits écarts : 1 jeu et 9 jeux ne se ressemblent plus.
// Les minimums évitent les bâtons trop petits pour être survolés.
const (
	hauteurMax = 220
	hauteurMin = 24
	largeurMax = 64
	largeurMin = 18
)

// Les deux couleurs du dégradé (rouge, vert, bleu) : bleu en bas à gauche, violet en haut à droite.
var (
	couleurBleu   = [3]float64{45, 108, 255}
	couleurViolet = [3]float64{186, 72, 255}
)

// Baton : un bâton du graphique, prêt pour le gabarit.
type Baton struct {
	Genre  string // nom FreeToGame (sert aussi au lien vers le catalogue)
	Nombre int    // nombre de jeux de ce genre
	// Style : l'attribut HTML entier, par exemple style="--h:120px;--bas:#2d6cff;--haut:#8a5bff".
	// Go l'écrit en entier (et pas seulement son contenu) pour que l'éditeur ne voie pas
	// de {{ }} au milieu du CSS : il les prendrait pour des erreurs.
	Style template.HTMLAttr
}

// batonsGenres compte les jeux de chaque genre et retourne les bâtons, du moins haut au plus haut.
func batonsGenres(jeux []Jeu) []Baton {
	// 1. Compter les jeux de chaque genre.
	compte := map[string]int{}
	for _, j := range jeux {
		if j.Genre != "" {
			compte[j.Genre]++
		}
	}

	// 2. Une liste de bâtons, et le plus grand nombre (pour l'échelle).
	batons := make([]Baton, 0, len(compte))
	nMax := 0
	for genre, n := range compte {
		batons = append(batons, Baton{Genre: genre, Nombre: n})
		nMax = max(nMax, n)
	}

	// 3. Du plus petit au plus grand. À égalité : ordre alphabétique (pour que l'ordre ne change pas à chaque visite).
	slices.SortFunc(batons, func(a, b Baton) int {
		return cmp.Or(cmp.Compare(a.Nombre, b.Nombre), strings.Compare(a.Genre, b.Genre))
	})

	// 4. Hauteur et couleurs de chaque bâton.
	for i := range batons {
		b := &batons[i]
		hauteur := taille(b.Nombre, nMax, hauteurMax, hauteurMin)
		largeur := taille(b.Nombre, nMax, largeurMax, largeurMin)

		// Position dans le graphique, de 0 à 1 : x de gauche à droite, y de bas en haut.
		x := 0.0
		if len(batons) > 1 {
			x = float64(i) / float64(len(batons)-1)
		}
		y := float64(hauteur) / hauteurMax

		// Le dégradé suit la diagonale : 0 en bas à gauche (bleu), 1 en haut à droite (violet).
		bas := melange(x / 2)
		haut := melange((x + y) / 2)
		// --r : la longueur de la barre dans le graphique couché du téléphone, de 0 à 1 (voir style.css).
		b.Style = template.HTMLAttr(fmt.Sprintf(`style="--h:%dpx;--l:%dpx;--r:%.3f;--bas:%s;--haut:%s"`,
			hauteur, largeur, y, bas, haut))
	}
	return batons
}

// taille retourne la hauteur (ou la largeur) d'un bâton de n jeux, en pixels.
// Racine carrée : 4 fois plus de jeux donne un bâton 2 fois plus haut et 2 fois plus large.
//
//	exemple avec nMax = 120 et maxi = 220 : 1 jeu -> 24 (le minimum), 9 jeux -> 60, 30 jeux -> 110, 120 jeux -> 220
func taille(n, nMax, maxi, mini int) int {
	return max(mini, int(math.Round(float64(maxi)*math.Sqrt(float64(n)/float64(nMax)))))
}

// melange retourne la couleur située à t (de 0 à 1) entre le bleu et le violet, au format "#rrggbb".
func melange(t float64) string {
	var c [3]int
	for k := range c {
		c[k] = int(math.Round(couleurBleu[k] + (couleurViolet[k]-couleurBleu[k])*t))
	}
	return fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2])
}
