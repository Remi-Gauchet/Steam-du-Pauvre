package main

// graphique.go : tout ce qui concerne le graphique des joueurs jour par jour (SVG dessiné par Go).
//
// Les fichiers qui ont des chiffres à tracer (census.go pour les jeux Steam, fortnite.go pour Fortnite)
// n'ont qu'une chose à faire : construire une liste de pointJour et appeler courbeJours.
// Le dessin, les graduations et les deux jours extrêmes sont gérés ici.

import (
	"fmt"
	"html/template"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// maxJours : on affiche au plus un an d'historique.
const maxJours = 365

// pointJour : un jour de la courbe.
type pointJour struct {
	Date    time.Time
	Joueurs float64 // nombre de joueurs ce jour-là (moyenne pour Census, pic pour Fortnite)
}

// Extreme : un jour remarquable de la courbe, déjà mis en forme pour l'affichage.
type Extreme struct {
	Date    string // ex : "12/08"
	Joueurs string // ex : "37 000"
}

// courbeJours est la fonction à appeler : elle dessine la courbe et retrouve le jour le plus joué
// et le jour le moins joué. S'il y a moins de 2 jours, le dessin est vide et les deux extrêmes valent nil.
func courbeJours(points []pointJour) (svg template.HTML, plus, moins *Extreme) {
	if len(points) < 2 || !points[len(points)-1].Date.After(points[0].Date) {
		return "", nil, nil // moins de 2 jours différents : rien à relier
	}
	imax, imin := indicesExtremes(points)
	return graphiqueJours(points, imax, imin), nouvelExtreme(points[imax]), nouvelExtreme(points[imin])
}

// nouvelExtreme met un jour en forme pour l'affichage.
func nouvelExtreme(p pointJour) *Extreme {
	return &Extreme{Date: p.Date.Format("02/01"), Joueurs: espaces(int(math.Round(p.Joueurs)))}
}

// preparerPoints lit les dates, range les jours du plus ancien au plus récent
// et ne garde que la dernière année.
func preparerPoints(serie []jourCCU) []pointJour {
	points := make([]pointJour, 0, len(serie))
	for _, j := range serie {
		t, err := time.Parse("2006-01-02", j.Date)
		if err != nil {
			continue // une ligne inattendue : on l'ignore
		}
		points = append(points, pointJour{Date: t, Joueurs: j.Avg})
	}
	trierPoints(points)

	if len(points) > maxJours {
		points = points[len(points)-maxJours:]
	}
	return points
}

// trierPoints range les jours du plus ancien au plus récent.
func trierPoints(points []pointJour) {
	slices.SortFunc(points, func(a, b pointJour) int { return a.Date.Compare(b.Date) })
}

// premiersDuMois retourne le 1er de chaque mois compris entre debut et fin (pour les graduations).
func premiersDuMois(debut, fin time.Time) []time.Time {
	var mois []time.Time
	m := time.Date(debut.Year(), debut.Month(), 1, 0, 0, 0, 0, time.UTC)
	if m.Before(debut) {
		m = m.AddDate(0, 1, 0)
	}
	for ; !m.After(fin); m = m.AddDate(0, 1, 0) {
		mois = append(mois, m)
	}
	return mois
}

// indicesExtremes retourne la position du jour le plus joué et celle du jour le moins joué.
func indicesExtremes(points []pointJour) (imax, imin int) {
	for i, p := range points {
		if p.Joueurs > points[imax].Joueurs {
			imax = i
		}
		if p.Joueurs < points[imin].Joueurs {
			imin = i
		}
	}
	return imax, imin
}

// espaces écrit 1234567 sous la forme "1 234 567".
func espaces(n int) string {
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(c)
	}
	return b.String()
}

// moisCourts : les noms de mois affichés sous la courbe (assez courts pour tenir 12 fois côte à côte).
var moisCourts = [...]string{"janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."}

// pasGraduation choisit l'écart entre deux graduations, parmi des valeurs "rondes" (1, 2 ou 5 × 10, 100, 1000...).
// etendue = écart entre la plus petite et la plus grande valeur du graphique. On vise environ 5 graduations.
//
//	etendue 50 000  -> pas de 10 000      etendue 500 -> pas de 100
func pasGraduation(etendue float64) float64 {
	brut := etendue / 5
	if brut <= 0 {
		return 1
	}
	puissance := math.Pow(10, math.Floor(math.Log10(brut))) // 1, 10, 100, 1000...
	n := brut / puissance                                   // entre 1 et 10
	switch {
	case n <= 1:
		return puissance
	case n <= 2:
		return 2 * puissance
	case n <= 5:
		return 5 * puissance
	default:
		return 10 * puissance
	}
}

// Les couleurs des extrêmes. Elles sont écrites "en ligne" dans le SVG (un style placé directement
// sur l'élément l'emporte sur style.css). Après la virgule : la couleur de secours, utilisée si la variable
// n'existe pas (par exemple si le navigateur affiche encore une ancienne version de style.css).
const (
	couleurVert  = "var(--vert,#5dff7a)"
	couleurRouge = "var(--rouge,#ff4d4d)"
)

// graphiqueJours dessine la courbe jour par jour (au moins 2 jours différents : courbeJours le vérifie).
// imax et imin : positions du jour le plus joué et du jour le moins joué.
func graphiqueJours(points []pointJour, imax, imin int) template.HTML {
	premierJour, dernierJour := points[0].Date, points[len(points)-1].Date
	duree := dernierJour.Sub(premierJour).Hours()
	jourMax, jourMin := points[imax], points[imin]

	// Le cadre du dessin : x va de 90 à 580, y de 20 (haut) à 160 (bas).
	// La marge de gauche est large pour loger des nombres comme "1 000 000".
	const gauche, droite, haut, bas = 90.0, 580.0, 20.0, 160.0

	// Échelle verticale : de la plus petite à la plus grande valeur, avec un peu de marge.
	vmin, vmax := jourMin.Joueurs, jourMax.Joueurs
	marge := (vmax - vmin) * 0.1
	if marge == 0 {
		marge = vmax*0.1 + 1
	}
	vmin, vmax = max(vmin-marge, 0), vmax+marge

	// x et y convertissent une date / une valeur en position dans le dessin.
	x := func(d time.Time) float64 {
		return gauche + d.Sub(premierJour).Hours()/duree*(droite-gauche)
	}
	y := func(valeur float64) float64 {
		return bas - (valeur-vmin)/(vmax-vmin)*(bas-haut)
	}
	yMax, yMin := y(jourMax.Joueurs), y(jourMin.Joueurs)
	mois := premiersDuMois(premierJour, dernierJour)

	var b strings.Builder
	b.WriteString(`<svg viewBox="0 0 600 206" role="img" aria-label="Nombre moyen de joueurs par jour">`)

	// --- Graduation verticale : un trait + un nombre rond à chaque multiple du "pas".
	pas := pasGraduation(vmax - vmin)
	premier := math.Ceil(vmin / pas)
	dernier := math.Floor(vmax / pas)
	b.WriteString(`<g stroke="#2c2460">`)
	for k := premier; k <= dernier; k++ {
		fmt.Fprintf(&b, `<path d="M%.0f %.1fH%.0f"/>`, gauche, y(k*pas), droite)
	}
	// --- Graduation horizontale : un trait vertical au 1er de chaque mois.
	for _, m := range mois {
		fmt.Fprintf(&b, `<path d="M%.1f %.0fV%.0f"/>`, x(m), haut, bas+5)
	}
	b.WriteString(`</g>`)

	// Nombres ronds à gauche. On saute ceux qui toucheraient la valeur exacte d'un extrême.
	for k := premier; k <= dernier; k++ {
		yk := y(k * pas)
		if math.Abs(yk-yMax) < 16 || math.Abs(yk-yMin) < 16 {
			continue
		}
		fmt.Fprintf(&b, `<text x="%.0f" y="%.1f" text-anchor="end">%s</text>`, gauche-6, yk+5, espaces(int(k*pas)))
	}

	// Noms de mois sous le graphique.
	for _, m := range mois {
		fmt.Fprintf(&b, `<text x="%.1f" y="180" text-anchor="middle">%s</text>`, x(m), moisCourts[m.Month()-1])
	}

	// Première et dernière date de l'historique, sur une ligne à part.
	fmt.Fprintf(&b, `<text x="%.0f" y="201" text-anchor="start">%s</text>`, gauche, premierJour.Format("02/01"))
	fmt.Fprintf(&b, `<text x="%.0f" y="201" text-anchor="end">%s</text>`, droite, dernierJour.Format("02/01"))

	// Les deux extrêmes : le plus joué en vert, le moins joué en rouge.
	extremes := []struct {
		p       pointJour
		yp      float64
		couleur string
	}{{jourMax, yMax, couleurVert}, {jourMin, yMin, couleurRouge}}

	// --- Un trait pointillé de l'axe jusqu'au point, et la valeur exacte écrite sur l'axe.
	for _, e := range extremes {
		fmt.Fprintf(&b, `<path d="M%.0f %.1fH%.1f" fill="none" stroke-dasharray="4 4" style="stroke:%s"/>`, gauche, e.yp, x(e.p.Date), e.couleur)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.1f" text-anchor="end" style="fill:%s">%s</text>`, gauche-6, e.yp+5, e.couleur, espaces(int(math.Round(e.p.Joueurs))))
	}

	// --- La courbe
	coords := make([]string, 0, len(points))
	for _, p := range points {
		coords = append(coords, fmt.Sprintf("%.1f,%.1f", x(p.Date), y(p.Joueurs)))
	}
	fmt.Fprintf(&b, `<polyline class="courbe" points="%s"/>`, strings.Join(coords, " "))

	// --- Un carré sur chacun des deux jours extrêmes, par-dessus la courbe.
	for _, e := range extremes {
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="10" height="10" style="fill:%s"/>`, x(e.p.Date)-5, e.yp-5, e.couleur)
	}

	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}
