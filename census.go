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

	dureeIndex   = 24 * time.Hour  // la liste des jeux change peu
	dureeEchec   = 5 * time.Minute // après un échec, on attend avant de réessayer
	maxSemaines  = 52              // on affiche au plus un an
	joursSemaine = 7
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

// ---------- 3. Moyenne par semaine ----------

// PointSemaine : une semaine du graphique.
type PointSemaine struct {
	Debut   string  // premier jour de la semaine, "2026-08-06"
	Moyenne float64 // moyenne des joueurs sur ces 7 jours
}

// moyennesParSemaine découpe l'historique en blocs de 7 jours, en partant du jour le plus RÉCENT,
// et calcule la moyenne de chaque bloc. Ainsi chaque point est une vraie semaine complète ;
// les jours en trop au début (une semaine incomplète) sont ignorés.
func moyennesParSemaine(serie []jourCCU) []PointSemaine {
	sort.Slice(serie, func(a, b int) bool { return serie[a].Date < serie[b].Date }) // du plus ancien au plus récent

	points := []PointSemaine{}
	for fin := len(serie); fin-joursSemaine >= 0; fin -= joursSemaine {
		bloc := serie[fin-joursSemaine : fin]
		somme := 0.0
		for _, j := range bloc {
			somme += j.Avg
		}
		points = append(points, PointSemaine{Debut: bloc[0].Date, Moyenne: somme / joursSemaine})
	}

	// On a construit du plus récent au plus ancien : on retourne la liste.
	for i, j := 0, len(points)-1; i < j; i, j = i+1, j-1 {
		points[i], points[j] = points[j], points[i]
	}
	if len(points) > maxSemaines {
		points = points[len(points)-maxSemaines:]
	}
	return points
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

// jourCourt transforme "2026-08-06" en "06/08".
func jourCourt(date string) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return t.Format("02/01")
}

// pasGraduation choisit l'écart entre deux graduations, parmi des valeurs "rondes" (1, 2 ou 5 × 10, 100, 1000...).
// etendue = écart entre la plus petite et la plus grande valeur du graphique. On vise environ 5 graduations.
//   etendue 50 000  -> pas de 10 000      etendue 500 -> pas de 100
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

// graphiqueSemaines dessine la courbe. Retourne "" s'il y a moins de 2 semaines (rien à relier).
func graphiqueSemaines(points []PointSemaine) template.HTML {
	if len(points) < 2 {
		return ""
	}

	// Le cadre du dessin : x va de 90 à 580, y de 20 (haut) à 160 (bas).
	// La marge de gauche est large pour loger des nombres comme "1 000 000".
	const gauche, droite, haut, bas = 90.0, 580.0, 20.0, 160.0

	// Échelle verticale : de la plus petite à la plus grande valeur, avec un peu de marge.
	vmin, vmax := points[0].Moyenne, points[0].Moyenne
	for _, p := range points {
		if p.Moyenne < vmin {
			vmin = p.Moyenne
		}
		if p.Moyenne > vmax {
			vmax = p.Moyenne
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

	// y renvoie la hauteur (dans le dessin) d'une valeur.
	y := func(valeur float64) float64 {
		return bas - (valeur-vmin)/(vmax-vmin)*(bas-haut)
	}

	var b strings.Builder
	b.WriteString(`<svg viewBox="0 0 600 200" role="img" aria-label="Moyenne hebdomadaire des joueurs">`)

	// Graduation : un trait + un nombre rond à chaque multiple du "pas" qui tombe dans le graphique.
	pas := pasGraduation(vmax - vmin)
	premier := math.Ceil(vmin / pas)
	dernier := math.Floor(vmax / pas)
	b.WriteString(`<g stroke="#2c2460">`)
	for k := premier; k <= dernier; k++ {
		fmt.Fprintf(&b, `<path d="M%.0f %.1fH%.0f"/>`, gauche, y(k*pas), droite)
	}
	b.WriteString(`</g>`)
	for k := premier; k <= dernier; k++ {
		fmt.Fprintf(&b, `<text x="%.0f" y="%.1f" text-anchor="end">%s</text>`, gauche-6, y(k*pas)+5, espaces(int(k*pas)))
	}

	// dates sous la courbe (première et dernière semaine)
	fmt.Fprintf(&b, `<text x="%.0f" y="188" text-anchor="start">%s</text>`, gauche, jourCourt(points[0].Debut))
	fmt.Fprintf(&b, `<text x="%.0f" y="188" text-anchor="end">%s</text>`, droite, jourCourt(points[len(points)-1].Debut))

	// la courbe
	var coords []string
	for i, p := range points {
		x := gauche + float64(i)*(droite-gauche)/float64(len(points)-1)
		coords = append(coords, fmt.Sprintf("%.1f,%.1f", x, y(p.Moyenne)))
	}
	fmt.Fprintf(&b, `<polyline class="courbe" points="%s"/>`, strings.Join(coords, " "))
	b.WriteString(`</svg>`)

	return template.HTML(b.String())
}

// ---------- 5. Ce que main.go appelle ----------

// DonneesCensus : tout ce que la fiche d'un jeu peut recevoir de The Game Census.
type DonneesCensus struct {
	Census   *Census       // nil si pas de nombre de joueurs
	ChartSVG template.HTML // vide si pas assez d'historique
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
		d.ChartSVG = graphiqueSemaines(moyennesParSemaine(historique.Series))
	}

	if d.Census == nil && d.ChartSVG == "" {
		return DonneesCensus{}, false
	}
	censusCache[entree.AppID] = censusEnCache{donnees: d, date: time.Now()}
	return d, true
}
