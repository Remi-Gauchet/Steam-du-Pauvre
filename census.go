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
	"net/http"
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

// ---------- 3. Ce que main.go appelle ----------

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
		d.ChartSVG, d.Plus, d.Moins = courbeJours(preparerPoints(historique.Series))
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
