package api

// census_index.go : l'index de The Game Census (games-index.csv).
// Problème : The Game Census n'utilise pas les mêmes identifiants que FreeToGame.
// Solution : on télécharge sa liste de jeux UNE fois par jour (puis on la garde en mémoire),
// et on retrouve l'identifiant Steam (app_id) à partir du NOM du jeu FreeToGame.
// Les données d'un jeu (joueurs, historique) sont dans census.go.

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const urlCensusIndex = "https://thegamecensus.com/data/games-index.csv"

// Le fichier CSV est gros : il lui faut plus que les 5 secondes du client habituel.
var clientIndex = &http.Client{Timeout: 30 * time.Second}

// La liste des jeux change peu : on la garde 24 h. Après un échec, on attend 5 minutes
// (le téléchargement peut durer 30 secondes : on ne l'impose pas à chaque visiteur).
var memoireIndex = nouvelleMemoire[int, map[string]EntreeIndex]("Census (index)", 24*time.Hour, 5*time.Minute)

// EntreeIndex : un jeu de l'index de The Game Census.
type EntreeIndex struct {
	AppID   int
	Gratuit bool
	Avis    int // avis positifs + négatifs : sert à départager deux jeux de même nom
}

// Normaliser met un titre sous une forme comparable :
// "Counter-Strike 2" et "COUNTER STRIKE 2™" deviennent tous les deux "counter strike 2".
func Normaliser(titre string) string {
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
func meilleure(a, b EntreeIndex) bool {
	if a.Gratuit != b.Gratuit {
		return a.Gratuit
	}
	return a.Avis > b.Avis
}

// chargerIndex télécharge et lit le CSV.
func chargerIndex() (map[string]EntreeIndex, error) {
	resp, err := ouvrir(clientIndex, urlCensusIndex)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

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
	for _, nom := range []string{"app_id", "name"} {
		if _, ok := col[nom]; !ok {
			return nil, fmt.Errorf("colonne %s introuvable", nom)
		}
	}

	champ := func(ligne []string, nom string) string {
		i, ok := col[nom]
		if !ok || i >= len(ligne) {
			return ""
		}
		return ligne[i]
	}

	index := map[string]EntreeIndex{}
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
		cle := Normaliser(champ(ligne, "name"))
		if err != nil || cle == "" {
			continue
		}
		pos, _ := strconv.Atoi(champ(ligne, "total_positive"))
		neg, _ := strconv.Atoi(champ(ligne, "total_negative"))
		e := EntreeIndex{AppID: id, Gratuit: champ(ligne, "is_free") == "true", Avis: pos + neg}

		if ancienne, existe := index[cle]; !existe || meilleure(e, ancienne) {
			index[cle] = e
		}
	}
	if len(index) == 0 {
		return nil, errors.New("CSV vide")
	}
	log.Println("Census : index chargé,", len(index), "jeux")
	return index, nil
}

// IndexCensus retourne l'index depuis la mémoire s'il est récent, sinon le retélécharge.
func IndexCensus() (map[string]EntreeIndex, error) {
	return memoireIndex.obtenir(0, chargerIndex)
}

// entreeCensus cherche un jeu FreeToGame dans l'index, par son titre.
// err != nil : l'index est indisponible. trouve == false : le jeu n'est pas sur Steam.
func entreeCensus(titre string) (e EntreeIndex, trouve bool, err error) {
	index, err := IndexCensus()
	if err != nil {
		return EntreeIndex{}, false, err
	}
	e, trouve = index[Normaliser(titre)]
	return e, trouve, nil
}

// SteamIDPourJeu retourne l'identifiant Steam (app_id) d'un jeu FreeToGame, retrouvé par son titre.
// Elle ne dépend pas des statistiques de joueurs : le lien Steam marche même si l'historique est en panne.
func SteamIDPourJeu(titre string) (int, bool) {
	e, trouve, err := entreeCensus(titre)
	return e.AppID, trouve && err == nil
}
