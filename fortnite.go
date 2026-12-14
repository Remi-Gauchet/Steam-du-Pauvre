package main

// fortnite.go : les joueurs de Fortnite, via la Fortnite Data API d'Epic Games.
//
// Fortnite n'est pas sur Steam : The Game Census (census.go) ne connaît pas ses joueurs.
// On utilise les deux routes "in-client" d'Epic, qui comptent les joueurs connectés au CLIENT Fortnite
// (tous modes de jeu confondus, sans passer par les îles) :
//   - /metrics/minute/in-client-peak-ccu : un pic de joueurs simultanés (CCU) par tranche de 10 minutes ;
//   - /metrics/day/in-client-peak-ccu    : un pic par jour, sur 7 jours au maximum (limite de l'API).
//
// Si quelque chose se passe mal, la fiche s'affiche quand même,
// simplement sans les blocs "joueurs". Aucune erreur n'est montrée au visiteur.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"sort"
	"sync"
	"time"
)

const (
	urlFortniteMinute = "https://api.fortnite.com/ecosystem/v1/metrics/minute/in-client-peak-ccu"
	urlFortniteJour   = "https://api.fortnite.com/ecosystem/v1/metrics/day/in-client-peak-ccu"

	// Page dédiée de Fortnite sur l'Epic Games Store (bouton du bas de la fiche).
	lienEpicFortnite = "https://store.epicgames.com/fr/p/fortnite"

	joursFortnite = 7 // l'API ne remonte pas plus loin
	// FreeToGame ne connaît que PC et navigateur : on affiche les plateformes réelles de Fortnite.
	// Je ne peux pas vérifier la liste actuelle (le mobile varie selon les régions) : à contrôler sur la page Epic Games.
	plateformesFortnite = "PC, PlayStation, Xbox, Nintendo Switch, mobile"
)

// estFortnite dit si le jeu FreeToGame est Fortnite (on compare le titre "normalisé", voir census.go).
func estFortnite(titre string) bool {
	return normaliser(titre) == "fortnite"
}

// pointFortnite : une ligne de la réponse de l'API (une tranche de temps et son pic de joueurs).
// Pour la tranche en cours, l'API envoie "value": null, que Go lit comme 0.
type pointFortnite struct {
	Timestamp string  `json:"timestamp"`
	Value     float64 `json:"value"`
}

// serieFortnite appelle UNE route de l'API et retourne les points rangés du plus ancien au plus récent.
// Si depuis est vide, l'API choisit sa période par défaut.
func serieFortnite(adresse string, depuis, jusqua time.Time) ([]pointJour, error) {
	if !depuis.IsZero() {
		v := url.Values{}
		v.Set("from", depuis.UTC().Format(time.RFC3339))
		v.Set("to", jusqua.UTC().Format(time.RFC3339))
		adresse += "?" + v.Encode()
	}

	resp, err := client.Get(adresse)
	if err != nil {
		return nil, fmt.Errorf("appel impossible : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("l'API a répondu %d", resp.StatusCode)
	}

	var reponse struct {
		Intervals []pointFortnite `json:"intervals"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&reponse); err != nil { // 2 Mo maximum
		return nil, fmt.Errorf("JSON illisible : %w", err)
	}

	points := make([]pointJour, 0, len(reponse.Intervals))
	for _, p := range reponse.Intervals {
		t, err := time.Parse(time.RFC3339, p.Timestamp)
		if err != nil {
			continue // une ligne inattendue : on l'ignore
		}
		points = append(points, pointJour{Date: t, Joueurs: p.Value})
	}
	if len(points) == 0 {
		return nil, errors.New("aucune donnée de joueurs dans la réponse")
	}
	sort.Slice(points, func(a, b int) bool { return points[a].Date.Before(points[b].Date) })
	return points, nil
}

// ---------- Ce que main.go et joueurs.go appellent ----------

type fortniteEnCache struct {
	donnees DonneesCensus
	ok      bool
	date    time.Time
}

var (
	fortniteMu    sync.Mutex
	fortniteCache fortniteEnCache
	fortniteEchec time.Time // dernier échec complet : on attend avant de réessayer
)

// FortnitePourJeu retourne les joueurs de Fortnite sous la même forme que CensusPourJeu :
// la fiche n'a donc pas besoin de savoir d'où viennent les chiffres.
//   - Census.Current : joueurs connectés au dernier relevé ;
//   - Census.Peak : pic de la veille (le libellé est dans Census.LibellePic) ;
//   - ChartSVG, Plus, Moins : le graphique des pics quotidiens.
//
// Le booléen vaut false si on n'a rien à afficher (API en panne...) : ce n'est pas une erreur.
func FortnitePourJeu() (DonneesCensus, bool) {
	fortniteMu.Lock()
	defer fortniteMu.Unlock()

	if fortniteCache.ok && time.Since(fortniteCache.date) < dureeCache {
		return fortniteCache.donnees, true
	}
	// Échec récent : on ne bloque pas chaque visiteur 5 secondes de plus.
	if !fortniteEchec.IsZero() && time.Since(fortniteEchec) < dureeEchec {
		return fortniteCache.donnees, fortniteCache.ok // anciennes données si on en a, sinon rien
	}

	maintenant := time.Now()

	// 1. Joueurs connectés : la dernière tranche de 10 minutes qui contient des joueurs
	// (celle en cours n'est pas terminée : l'API la renvoie à null).
	recents, err := serieFortnite(urlFortniteMinute, time.Time{}, time.Time{})
	if err != nil {
		log.Println("Fortnite (joueurs connectés) :", err)
		fortniteEchec = time.Now()
		return fortniteCache.donnees, fortniteCache.ok
	}
	dernier := recents[len(recents)-1]
	for i := len(recents) - 1; i >= 0; i-- {
		if recents[i].Joueurs > 0 {
			dernier = recents[i]
			break
		}
	}

	var d DonneesCensus
	d.Census = &Census{
		Current: int(math.Round(dernier.Joueurs)),
		Date:    dernier.Date.Local().Format("02/01 15:04"),
		Note:    "Toutes plateformes confondues",
	}

	// 2. Le pic de la veille et le graphique : un 2e appel. S'il échoue,
	// on garde quand même le nombre de joueurs connectés.
	historiqueOK := true
	jours, err := serieFortnite(urlFortniteJour, maintenant.AddDate(0, 0, -joursFortnite), maintenant)
	if err != nil {
		log.Println("Fortnite (historique) :", err)
		historiqueOK = false
	} else {
		// La journée en cours n'est pas finie : son pic serait trop bas et fausserait
		// "le jour le moins joué". On ne garde que les journées terminées.
		complets := make([]pointJour, 0, len(jours))
		for _, p := range jours {
			if !p.Date.Add(24 * time.Hour).After(maintenant) {
				complets = append(complets, p)
			}
		}
		if len(complets) > 0 {
			veille := complets[len(complets)-1]
			d.Census.Peak = int(math.Round(veille.Joueurs))
			d.Census.LibellePic = "Pic de la veille" // le gabarit le traduit
			d.Census.DatePic = veille.Date.Format("02/01")
		}
		d.ChartSVG, d.Plus, d.Moins = courbeJours(complets)
	}

	fortniteEchec = time.Time{}
	date := time.Now()
	if !historiqueOK {
		// Données incomplètes : on ne les garde qu'une minute, pour que le graphique revienne vite.
		date = date.Add(-dureeCache + time.Minute)
	}
	fortniteCache = fortniteEnCache{donnees: d, ok: true, date: date}
	return d, true
}
