package main

// census.go : la 2e API, The Game Census (https://thegamecensus.com).
// Elle donne, pour les jeux Steam : le nombre de joueurs en ligne, et l'historique jour par jour.
//
// Pour retrouver l'identifiant Census d'un jeu à partir de son titre FreeToGame,
// on utilise l'index de census_index.go.
//
// Règle d'or : si quelque chose se passe mal (jeu absent, API en panne...), on n'affiche
// aucune erreur au visiteur. La fiche du jeu s'affiche, simplement sans les blocs "joueurs".

import (
	"errors"
	"html/template"
	"log"
	"strconv"
	"time"
)

const (
	urlCensusJeu = "https://thegamecensus.com/v1/game/"
	urlCensusCCU = "https://thegamecensus.com/v1/ccu/"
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

// Census : le nombre de joueurs d'un jeu (2e API : The Game Census).
type Census struct {
	Current    int    // joueurs en ce moment : ccu.latest
	Peak       int    // pic sur 30 jours : ccu.peak_30d
	Date       string // jour du dernier relevé, ex : "20/11" : ccu.latest_at
	LibellePic string // ex : "Pic de la veille" ("" = "Pic sur 30 jours", la valeur de The Game Census)
	DatePic    string // date ajoutée après le libellé du pic, ex : "27/11" ("" = rien)
	Note       string // précision affichée sous le compteur, ex : "Toutes plateformes confondues" ("" = rien)
}

// DonneesCensus : tout ce que la fiche d'un jeu peut recevoir sur ses joueurs
// (de The Game Census, ou de la Fortnite Data API pour Fortnite). La fiche l'intègre telle quelle.
type DonneesCensus struct {
	Census      *Census       // nil si pas de nombre de joueurs
	ChartSVG    template.HTML // vide si pas assez d'historique
	Plus        *Extreme      // jour le plus joué (nil si pas de courbe)
	Moins       *Extreme      // jour le moins joué (nil si pas de courbe)
	TitreCourbe string        // titre du graphique ("" = titre habituel de The Game Census)
	Absent      bool          // true seulement si le jeu n'est pas référencé par The Game Census
}

// clé = identifiant Census (Steam) du jeu
var memoireCensus = nouvelleMemoire[int, DonneesCensus]("Census (jeu)", dureeCache, dureeEchec)

// CensusPourJeu cherche le jeu sur The Game Census à partir de son titre FreeToGame.
// Le booléen vaut false si on n'a rien à afficher (jeu absent, API en panne...) : ce n'est pas une erreur.
// Absent distingue le cas "jeu inconnu de Census" (on l'explique au visiteur) d'une simple panne (on reste discret).
func CensusPourJeu(titre string) (DonneesCensus, bool) {
	entree, trouve, err := entreeCensus(titre)
	if err != nil {
		return DonneesCensus{}, false
	}
	if !trouve {
		return DonneesCensus{Absent: true}, false // jeu pas référencé sur The Game Census (ex : jeu hors Steam)
	}
	d, err := memoireCensus.obtenir(entree.AppID, func() (DonneesCensus, error) {
		return chargerCensus(strconv.Itoa(entree.AppID))
	})
	return d, err == nil
}

// chargerCensus fait les deux appels à The Game Census pour un jeu.
func chargerCensus(id string) (DonneesCensus, error) {
	var jeu reponseJeu
	if err := getJSON(client, urlCensusJeu+id, &jeu); err != nil {
		return DonneesCensus{}, err
	}

	var d DonneesCensus
	if jeu.CCU.Latest > 0 || jeu.CCU.Peak30d > 0 {
		d.Census = &Census{Current: jeu.CCU.Latest, Peak: jeu.CCU.Peak30d}
		if t, err := time.Parse(time.RFC3339, jeu.CCU.LatestAt); err == nil {
			d.Census.Date = t.Format("02/01")
		}
	}

	// L'historique est un 2e appel : s'il échoue, on garde quand même le nombre de joueurs.
	var historique reponseCCU
	if err := getJSON(client, urlCensusCCU+id, &historique); err != nil {
		log.Println("Census (historique", id, ") :", err)
	} else {
		d.ChartSVG, d.Plus, d.Moins = courbeJours(preparerPoints(historique.Series))
	}

	if d.Census == nil && d.ChartSVG == "" {
		return DonneesCensus{}, errors.New("aucune donnée de joueurs")
	}
	return d, nil
}
