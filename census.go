package main

// census.go : la 2e API, The Game Census (https://thegamecensus.com).
// Elle donne, pour les jeux Steam : le nombre de joueurs en ligne, et l'historique jour par jour.
//
// Problème : The Game Census n'utilise pas les mêmes identifiants que FreeToGame.
// Solution : on télécharge sa liste de jeux (games-index.csv) UNE fois par jour,
// et on retrouve l'identifiant Census à partir du NOM du jeu FreeToGame.
//
// Règle d'or : si quelque chose se passe mal (jeu absent, API en panne...), on n'affiche
// aucune erreur au visiteur. La fiche du jeu s'affiche, simplement sans les blocs "joueurs".

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	urlCensusIndex = "https://thegamecensus.com/data/games-index.csv"
	urlCensusJeu   = "https://thegamecensus.com/v1/game/"
	urlCensusCCU   = "https://thegamecensus.com/v1/ccu/"

	dureeIndex = 24 * time.Hour  // la liste des jeux change peu
	dureeEchec = 5 * time.Minute // après un échec, on attend avant de réessayer
	maxJours   = 365             // on affiche au plus un an d'historique
)

// Le fichier CSV est gros : il lui faut plus de 5 secondes (le délai du client de freetogame.go).
var clientIndex = &http.Client{Timeout: 30 * time.Second}

// ---------- 1. L'index : nom du jeu -> identifiant Census ----------

type entreeIndex struct {
	AppID   int
	Gratuit bool
	Avis    int // avis positifs + négatifs : sert à départager deux jeux de même nom
}

var (
	indexMu     sync.Mutex
	indexCensus map[string]entreeIndex // clé = nom "normalisé"
	indexDate   time.Time
	indexEchec  time.Time
)

// normaliser met un titre sous une forme comparable :
// "Counter-Strike 2" et "COUNTER STRIKE 2™" deviennent tous les deux "counter strike 2".
func normaliser(titre string) string {
	var b strings.Builder
	separe := false
	for _, r := range strings.ToLower(titre) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			separe = false
		} else if b.Len() > 0 && !separe { // ponctuation, ™, ® ... : on les remplace par un espace
			b.WriteByte(' ')
			separe = true
		}
	}
	return strings.TrimSpace(b.String())
}

// meilleure dit si a doit être préféré à b quand deux jeux ont le même nom.
// FreeToGame ne liste que des jeux gratuits : on préfère donc la version gratuite, puis la plus connue.
func meilleure(a, b entreeIndex) bool {
	if a.Gratuit != b.Gratuit {
		return a.Gratuit
	}
	return a.Avis > b.Avis
}

// chargerIndex télécharge et lit le CSV.
func chargerIndex() (map[string]entreeIndex, error) {
	resp, err := clientIndex.Get(urlCensusIndex)
	if err != nil {
		return nil, fmt.Errorf("appel impossible : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("l'API a répondu %d", resp.StatusCode)
	}

	lecteur := csv.NewReader(resp.Body)
	lecteur.FieldsPerRecord = -1 // on ne s'inquiète pas si une ligne a une colonne de plus ou de moins
	lecteur.LazyQuotes = true

	// La 1re ligne donne le nom des colonnes : on retrouve chacune par son nom, pas par sa position.
	entete, err := lecteur.Read()
	if err != nil {
		return nil, fmt.Errorf("CSV illisible : %w", err)
	}
	col := map[string]int{}
	for i, nom := range entete {
		col[strings.TrimPrefix(strings.TrimSpace(nom), "\ufeff")] = i
	}
	if _, ok := col["app_id"]; !ok {
		return nil, errors.New("colonne app_id introuvable")
	}
	if _, ok := col["name"]; !ok {
		return nil, errors.New("colonne name introuvable")
	}

	champ := func(ligne []string, nom string) string {
		i, ok := col[nom]
		if !ok || i >= len(ligne) {
			return ""
		}
		return ligne[i]
	}

	index := map[string]entreeIndex{}
	for {
		ligne, err := lecteur.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			var pe *csv.ParseError
			if errors.As(err, &pe) {
				continue // une ligne abîmée : on la saute
			}
			return nil, fmt.Errorf("CSV illisible : %w", err)
		}

		id, err := strconv.Atoi(champ(ligne, "app_id"))
		if err != nil {
			continue
		}
		cle := normaliser(champ(ligne, "name"))
		if cle == "" {
			continue
		}
		pos, _ := strconv.Atoi(champ(ligne, "total_positive"))
		neg, _ := strconv.Atoi(champ(ligne, "total_negative"))
		e := entreeIndex{AppID: id, Gratuit: champ(ligne, "is_free") == "true", Avis: pos + neg}

		if ancienne, existe := index[cle]; !existe || meilleure(e, ancienne) {
			index[cle] = e
		}
	}
	if len(index) == 0 {
		return nil, errors.New("CSV vide")
	}
	return index, nil
}

// IndexCensus retourne l'index depuis la mémoire s'il est récent, sinon le retélécharge.
func IndexCensus() (map[string]entreeIndex, error) {
	indexMu.Lock()
	defer indexMu.Unlock()

	if indexCensus != nil && time.Since(indexDate) < dureeIndex {
		return indexCensus, nil
	}
	// Échec récent : on ne bloque pas chaque visiteur 30 secondes de plus.
	if !indexEchec.IsZero() && time.Since(indexEchec) < dureeEchec {
		if indexCensus != nil {
			return indexCensus, nil
		}
		return nil, errors.New("index Census indisponible (nouvel essai bientôt)")
	}

	index, err := chargerIndex()
	if err != nil {
		log.Println("Census (index) :", err)
		indexEchec = time.Now()
		if indexCensus != nil {
			return indexCensus, nil // données un peu anciennes, mais utiles
		}
		return nil, err
	}

	indexCensus, indexDate, indexEchec = index, time.Now(), time.Time{}
	log.Println("Census : index chargé,", len(index), "jeux")
	return index, nil
}

// ---------- 2. Les données d'un jeu ----------

// reponseJeu : ce qu'on lit dans https://thegamecensus.com/v1/game/{id}
type reponseJeu struct {
	CCU struct {
		Latest   int    `json:"latest"`
		LatestAt string `json:"latest_at"`
		Peak30d  int    `json:"peak_30d"`
	} `json:"ccu"`
}

// jourCCU : une ligne de https://thegamecensus.com/v1/ccu/{id}
type jourCCU struct {
	Date string  `json:"date"` // "2026-08-06"
	Avg  float64 `json:"avg"`  // moyenne de joueurs ce jour-là
}

type reponseCCU struct {
	Series []jourCCU `json:"series"`
}

// getJSON appelle une adresse et range la réponse JSON dans dest.
func getJSON(adresse string, dest any) error {
	resp, err := client.Get(adresse)
	if err != nil {
		return fmt.Errorf("appel impossible : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("l'API a répondu %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(dest); err != nil {
		return fmt.Errorf("JSON illisible : %w", err)
	}
	return nil
}

// ---------- 3. L'historique jour par jour ----------

// pointJour : un jour de la courbe.
type pointJour struct {
	Date    time.Time
	Joueurs float64 // nombre moyen de joueurs ce jour-là (champ "avg" de l'API)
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
	sort.Slice(points, func(a, b int) bool { return points[a].Date.Before(points[b].Date) })

	if len(points) > maxJours {
		points = points[len(points)-maxJours:]
	}
	return points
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

// ---------- 4. Le graphique (SVG dessiné par Go) ----------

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

// graphiqueJours dessine la courbe jour par jour. Retourne "" s'il y a moins de 2 jours (rien à relier).
func graphiqueJours(points []pointJour) template.HTML {
	if len(points) < 2 {
		return ""
	}
	premierJour, dernierJour := points[0].Date, points[len(points)-1].Date
	duree := dernierJour.Sub(premierJour).Hours()
	if duree <= 0 {
		return ""
	}

	// Le cadre du dessin : x va de 90 à 580, y de 20 (haut) à 160 (bas).
	// La marge de gauche est large pour loger des nombres comme "1 000 000".
	const gauche, droite, haut, bas = 90.0, 580.0, 20.0, 160.0

	// Échelle verticale : de la plus petite à la plus grande valeur, avec un peu de marge.
	vmin, vmax := points[0].Joueurs, points[0].Joueurs
	for _, p := range points {
		if p.Joueurs < vmin {
			vmin = p.Joueurs
		}
		if p.Joueurs > vmax {
			vmax = p.Joueurs
		}
	}
	marge := (vmax - vmin) * 0.1
	if marge == 0 {
		marge = vmax*0.1 + 1
	}
	vmin, vmax = vmin-marge, vmax+marge
	if vmin < 0 {
		vmin = 0
	}

	// x et y convertissent une date / une valeur en position dans le dessin.
	x := func(d time.Time) float64 {
		return gauche + d.Sub(premierJour).Hours()/duree*(droite-gauche)
	}
	y := func(valeur float64) float64 {
		return bas - (valeur-vmin)/(vmax-vmin)*(bas-haut)
	}

	// Les deux jours extrêmes.
	imax, imin := indicesExtremes(points)
	jourMax, jourMin := points[imax], points[imin]
	yMax, yMin := y(jourMax.Joueurs), y(jourMin.Joueurs)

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
	mois := time.Date(premierJour.Year(), premierJour.Month(), 1, 0, 0, 0, 0, time.UTC)
	if mois.Before(premierJour) {
		mois = mois.AddDate(0, 1, 0)
	}
	for ; !mois.After(dernierJour); mois = mois.AddDate(0, 1, 0) {
		fmt.Fprintf(&b, `<path d="M%.1f %.0fV%.0f"/>`, x(mois), haut, bas+5)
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
	mois = time.Date(premierJour.Year(), premierJour.Month(), 1, 0, 0, 0, 0, time.UTC)
	if mois.Before(premierJour) {
		mois = mois.AddDate(0, 1, 0)
	}
	for ; !mois.After(dernierJour); mois = mois.AddDate(0, 1, 0) {
		fmt.Fprintf(&b, `<text x="%.1f" y="180" text-anchor="middle">%s</text>`, x(mois), moisCourts[mois.Month()-1])
	}

	// Première et dernière date de l'historique, sur une ligne à part.
	fmt.Fprintf(&b, `<text x="%.0f" y="201" text-anchor="start">%s</text>`, gauche, premierJour.Format("02/01"))
	fmt.Fprintf(&b, `<text x="%.0f" y="201" text-anchor="end">%s</text>`, droite, dernierJour.Format("02/01"))

	// --- Les extrêmes : un trait pointillé de l'axe jusqu'au point, et la valeur exacte écrite sur l'axe.
	extreme := func(p pointJour, yp float64, couleur string) {
		fmt.Fprintf(&b, `<path d="M%.0f %.1fH%.1f" fill="none" stroke-dasharray="4 4" style="stroke:%s"/>`, gauche, yp, x(p.Date), couleur)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.1f" text-anchor="end" style="fill:%s">%s</text>`, gauche-6, yp+5, couleur, espaces(int(math.Round(p.Joueurs))))
	}
	extreme(jourMax, yMax, couleurVert)
	extreme(jourMin, yMin, couleurRouge)

	// --- La courbe
	coords := make([]string, 0, len(points))
	for _, p := range points {
		coords = append(coords, fmt.Sprintf("%.1f,%.1f", x(p.Date), y(p.Joueurs)))
	}
	fmt.Fprintf(&b, `<polyline class="courbe" points="%s"/>`, strings.Join(coords, " "))

	// --- Un carré sur chacun des deux jours extrêmes, par-dessus la courbe.
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="10" height="10" style="fill:%s"/>`, x(jourMax.Date)-5, yMax-5, couleurVert)
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="10" height="10" style="fill:%s"/>`, x(jourMin.Date)-5, yMin-5, couleurRouge)

	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}

// ---------- 5. Ce que main.go appelle ----------

// DonneesCensus : tout ce que la fiche d'un jeu peut recevoir de The Game Census.
type DonneesCensus struct {
	Census   *Census       // nil si pas de nombre de joueurs
	ChartSVG template.HTML // vide si pas assez d'historique
	Plus     *Extreme      // jour le plus joué (nil si pas de courbe)
	Moins    *Extreme      // jour le moins joué (nil si pas de courbe)
	Absent   bool          // true seulement si le jeu n'est pas référencé par The Game Census
}

type censusEnCache struct {
	donnees DonneesCensus
	date    time.Time
}

var (
	censusMu    sync.Mutex
	censusCache = map[int]censusEnCache{} // clé = identifiant Census du jeu
)

// CensusPourJeu cherche le jeu sur The Game Census à partir de son titre FreeToGame.
// Le booléen vaut false si on n'a rien à afficher (jeu absent, API en panne...) : ce n'est pas une erreur.
// Absent distingue le cas "jeu inconnu de Census" (on l'explique au visiteur) d'une simple panne (on reste discret).
func CensusPourJeu(titre string) (DonneesCensus, bool) {
	index, err := IndexCensus()
	if err != nil {
		return DonneesCensus{}, false
	}
	entree, trouve := index[normaliser(titre)]
	if !trouve {
		return DonneesCensus{Absent: true}, false // jeu pas référencé sur The Game Census (ex : jeu hors Steam)
	}

	censusMu.Lock()
	defer censusMu.Unlock()

	if e, ok := censusCache[entree.AppID]; ok && time.Since(e.date) < dureeCache {
		return e.donnees, true
	}

	id := strconv.Itoa(entree.AppID)

	var jeu reponseJeu
	if err := getJSON(urlCensusJeu+id, &jeu); err != nil {
		log.Println("Census (jeu", id, ") :", err)
		return DonneesCensus{}, false
	}

	var d DonneesCensus
	if jeu.CCU.Latest > 0 || jeu.CCU.Peak30d > 0 {
		c := &Census{Current: jeu.CCU.Latest, Peak: jeu.CCU.Peak30d}
		if t, err := time.Parse(time.RFC3339, jeu.CCU.LatestAt); err == nil {
			c.Date = t.Format("02/01")
		}
		d.Census = c
	}

	// L'historique est un 2e appel : s'il échoue, on garde quand même le nombre de joueurs.
	var historique reponseCCU
	if err := getJSON(urlCensusCCU+id, &historique); err != nil {
		log.Println("Census (historique", id, ") :", err)
	} else {
		points := preparerPoints(historique.Series)
		d.ChartSVG = graphiqueJours(points)
		if d.ChartSVG != "" {
			imax, imin := indicesExtremes(points)
			d.Plus = &Extreme{Date: points[imax].Date.Format("02/01"), Joueurs: espaces(int(math.Round(points[imax].Joueurs)))}
			d.Moins = &Extreme{Date: points[imin].Date.Format("02/01"), Joueurs: espaces(int(math.Round(points[imin].Joueurs)))}
		}
	}

	if d.Census == nil && d.ChartSVG == "" {
		return DonneesCensus{}, false
	}
	censusCache[entree.AppID] = censusEnCache{donnees: d, date: time.Now()}
	return d, true
}

// SteamIDPourJeu retourne l'identifiant Steam (app_id) d'un jeu FreeToGame, retrouvé par son titre.
// Le booléen vaut false si le jeu n'est pas sur Steam (ou si l'index Census est indisponible).
// Elle ne dépend pas des statistiques de joueurs : le lien Steam marche même si l'historique est en panne.
func SteamIDPourJeu(titre string) (int, bool) {
	index, err := IndexCensus()
	if err != nil {
		return 0, false
	}
	entree, trouve := index[normaliser(titre)]
	if !trouve {
		return 0, false
	}
	return entree.AppID, true
}
