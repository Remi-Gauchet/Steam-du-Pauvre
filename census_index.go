package main

// census_index.go : l'index de The Game Census (games-index.csv).
// Problème : The Game Census n'utilise pas les mêmes identifiants que FreeToGame.
// Solution : on télécharge sa liste de jeux UNE fois par jour (puis on la garde en mémoire),
// et on retrouve l'identifiant Steam (app_id) à partir du NOM du jeu FreeToGame.
// Les données d'un jeu (joueurs, courbe) sont dans census.go.

import (
	"encoding/csv"
	"errors"
	"fmt"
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
