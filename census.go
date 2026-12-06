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
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	urlCensusJeu = "https://thegamecensus.com/v1/game/"
	urlCensusCCU = "https://thegamecensus.com/v1/ccu/"
)

// ---------- 1. Les données d'un jeu ----------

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

// ---------- 2. Ce que main.go appelle ----------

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
