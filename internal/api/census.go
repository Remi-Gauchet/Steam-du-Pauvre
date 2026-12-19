package api

// census.go : la 2e API, The Game Census (https://thegamecensus.com).
// Elle donne, pour les jeux Steam : le nombre de joueurs en ligne, et l'historique jour par jour.
//
// Pour retrouver l'identifiant Census d'un jeu à partir de son titre FreeToGame,
// on utilise l'index de census_index.go.
//
// Cette couche retourne des CHIFFRES (Frequentation) : le dessin du graphique est fait par la couche web.

import (
	"errors"
	"log"
	"slices"
	"strconv"
	"time"
)

const (
	urlCensusJeu = "https://thegamecensus.com/v1/game/"
	urlCensusCCU = "https://thegamecensus.com/v1/ccu/"

	maxJours = 365 // on garde au plus un an d'historique
)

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

// Census : le nombre de joueurs d'un jeu (The Game Census, ou Fortnite Data API pour Fortnite).
type Census struct {
	Current    int    // joueurs en ce moment : ccu.latest
	Peak       int    // pic sur 30 jours : ccu.peak_30d
	Date       string // jour du dernier relevé, ex : "20/11" : ccu.latest_at
	LibellePic string // ex : "Pic de la veille" ("" = "Pic sur 30 jours", la valeur de The Game Census)
	DatePic    string // date ajoutée après le libellé du pic, ex : "27/11" ("" = rien)
	Note       string // précision affichée sous le compteur, ex : "Toutes plateformes confondues" ("" = rien)
}

// PointJour : un jour de l'historique des joueurs.
type PointJour struct {
	Date    time.Time
	Joueurs float64 // nombre de joueurs ce jour-là (moyenne pour Census, pic pour Fortnite)
}

// Frequentation : tout ce qu'on sait sur les joueurs d'un jeu, sous forme de chiffres.
type Frequentation struct {
	Census      *Census     // nil si pas de nombre de joueurs
	Points      []PointJour // l'historique, du plus ancien au plus récent (peut être vide)
	TitreCourbe string      // titre du graphique ("" = titre habituel de The Game Census)
	Absent      bool        // true seulement si le jeu n'est pas référencé par The Game Census
}

// clé = identifiant Census (Steam) du jeu
var memoireCensus = nouvelleMemoire[int, Frequentation]("Census (jeu)", dureeCache, dureeEchec)

// CensusPourJeu cherche le jeu sur The Game Census à partir de son titre FreeToGame.
// Le booléen vaut false si on n'a rien à afficher (jeu absent, API en panne...) : ce n'est pas une erreur.
// Absent distingue le cas "jeu inconnu de Census" (on l'explique au visiteur) d'une simple panne (on reste discret).
func CensusPourJeu(titre string) (Frequentation, bool) {
	entree, trouve, err := entreeCensus(titre)
	if err != nil {
		return Frequentation{}, false
	}
	if !trouve {
		return Frequentation{Absent: true}, false // jeu pas référencé sur The Game Census (ex : jeu hors Steam)
	}
	f, err := memoireCensus.obtenir(entree.AppID, func() (Frequentation, error) {
		return chargerCensus(strconv.Itoa(entree.AppID))
	})
	return f, err == nil
}

// chargerCensus fait les deux appels à The Game Census pour un jeu.
func chargerCensus(id string) (Frequentation, error) {
	var jeu reponseJeu
	if err := getJSON(client, urlCensusJeu+id, &jeu); err != nil {
		return Frequentation{}, err
	}

	var f Frequentation
	if jeu.CCU.Latest > 0 || jeu.CCU.Peak30d > 0 {
		f.Census = &Census{Current: jeu.CCU.Latest, Peak: jeu.CCU.Peak30d}
		if t, err := time.Parse(time.RFC3339, jeu.CCU.LatestAt); err == nil {
			f.Census.Date = t.Format("02/01")
		}
	}

	// L'historique est un 2e appel : s'il échoue, on garde quand même le nombre de joueurs.
	var historique reponseCCU
	if err := getJSON(client, urlCensusCCU+id, &historique); err != nil {
		log.Println("Census (historique", id, ") :", err)
	} else {
		f.Points = preparerPoints(historique.Series)
	}

	if f.Census == nil && len(f.Points) < 2 {
		return Frequentation{}, errors.New("aucune donnée de joueurs")
	}
	return f, nil
}

// JoueursSteam fait UN appel à The Game Census et retourne les joueurs en ligne d'un jeu Steam.
// Aucune nouvelle tentative ici : c'est la couche metier qui décide quand réessayer (voir metier/joueurs.go).
func JoueursSteam(steamID int) (int, error) {
	var rep reponseJeu
	err := getJSON(client, urlCensusJeu+strconv.Itoa(steamID), &rep)
	return rep.CCU.Latest, err
}

// preparerPoints lit les dates, range les jours du plus ancien au plus récent
// et ne garde que la dernière année.
func preparerPoints(serie []jourCCU) []PointJour {
	points := make([]PointJour, 0, len(serie))
	for _, j := range serie {
		t, err := time.Parse("2006-01-02", j.Date)
		if err != nil {
			continue // une ligne inattendue : on l'ignore
		}
		points = append(points, PointJour{Date: t, Joueurs: j.Avg})
	}
	trierPoints(points)

	if len(points) > maxJours {
		points = points[len(points)-maxJours:]
	}
	return points
}

// trierPoints range les jours du plus ancien au plus récent.
func trierPoints(points []PointJour) {
	slices.SortFunc(points, func(a, b PointJour) int { return a.Date.Compare(b.Date) })
}
