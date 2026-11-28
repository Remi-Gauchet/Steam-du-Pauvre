package main

// fortnite.go : les joueurs de Fortnite, via la Fortnite Data API d'Epic Games.
// Cette API ne donne pas "les joueurs à cet instant" mais le PIC de joueurs
// simultanés (CCU) de chaque tranche de temps :
//   - intervalle "minute" = tranches de 10 minutes : la dernière tranche sert de "joueurs en ligne" ;
//   - intervalle "day"    = un pic par jour, sur 7 jours au maximum (limite de l'API) : c'est l'historique.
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
	"slices"
	"sort"
	"sync"
	"time"
)

const (
	urlFortnite = "https://api.fortnite.com/ecosystem/v1/islands/"

	// Code de l'expérience Fortnite Battle Royale créée par Epic.
	codeFortniteBR = "experience_br"

	// Page dédiée de Fortnite sur l'Epic Games Store (bouton du bas de la fiche).
	lienEpicFortnite = "https://store.epicgames.com/fr/p/fortnite"

	joursFortnite = 7 // l'API ne remonte pas plus loin
)

// estFortnite dit si le jeu FreeToGame est Fortnite (on compare le titre "normalisé", voir census.go).
func estFortnite(titre string) bool {
	return normaliser(titre) == "fortnite"
}

// pointFortnite : une ligne de la réponse de l'API (une tranche de temps et son pic de joueurs).
type pointFortnite struct {
	Timestamp string  `json:"timestamp"`
	Value     float64 `json:"value"`
}

// extrairePoints cherche la liste de points dans la réponse JSON.
// Elle accepte une liste directe ou un objet qui contient la liste, quel que soit son nom
// (ça évite de dépendre du nom exact du champ).
func extrairePoints(corps []byte) []pointFortnite {
	var direct []pointFortnite
	if json.Unmarshal(corps, &direct) == nil && len(direct) > 0 && direct[0].Timestamp != "" {
		return direct
	}
	var objet map[string]json.RawMessage
	if json.Unmarshal(corps, &objet) != nil {
		return nil
	}
	for _, valeur := range objet {
		var liste []pointFortnite
		if json.Unmarshal(valeur, &liste) == nil && len(liste) > 0 && liste[0].Timestamp != "" {
			return liste
		}
	}
	return nil
}

// serieFortnite appelle l'API pour UN intervalle ("minute", "hour" ou "day") et retourne les points
// rangés du plus ancien au plus récent. Si depuis est vide, on laisse l'API choisir sa période par défaut.
func serieFortnite(intervalle string, depuis, jusqua time.Time) ([]pointJour, error) {
	adresse := urlFortnite + codeFortniteBR + "/metrics/" + intervalle + "/peak-ccu"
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

	corps, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20)) // 2 Mo maximum
	if err != nil {
		return nil, fmt.Errorf("lecture impossible : %w", err)
	}

	brut := extrairePoints(corps)
	if len(brut) == 0 {
		return nil, errors.New("aucune donnée de joueurs dans la réponse")
	}

	points := make([]pointJour, 0, len(brut))
	for _, p := range brut {
		t, err := time.Parse(time.RFC3339, p.Timestamp)
		if err != nil {
			continue // une ligne inattendue : on l'ignore
		}
		points = append(points, pointJour{Date: t, Joueurs: p.Value})
	}
	if len(points) == 0 {
		return nil, errors.New("dates illisibles dans la réponse")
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
// Le booléen vaut false si on n'a rien à afficher (code d'île vide, API en panne...) : ce n'est pas une erreur.
func FortnitePourJeu() (DonneesCensus, bool) {
	if codeFortniteBR == "" {
		return DonneesCensus{}, false
	}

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

	// 1. Joueurs "en ligne" : le pic de la dernière tranche de 10 minutes.
	recents, err := serieFortnite("minute", time.Time{}, time.Time{})
	if err != nil {
		log.Println("Fortnite (joueurs en ligne) :", err)
		fortniteEchec = time.Now()
		return fortniteCache.donnees, fortniteCache.ok
	}

	// On prend la dernière tranche qui contient des joueurs.
	dernier := recents[len(recents)-1]
	for _, recent := range slices.Backward(recents) {
		if recent.Joueurs > 0 {
			dernier = recent
			break
		}
	}
	actuel := int(math.Round(dernier.Joueurs))

	var d DonneesCensus
	d.Census = &Census{
		Current: actuel,
		Peak:    actuel, // remplacé plus bas par le vrai pic des 7 jours, si l'historique répond
		Date:    dernier.Date.Local().Format("02/01 15:04"),
		Periode: fmt.Sprintf("%d jours", joursFortnite),
	}

	// 2. L'historique : un pic par jour. L'historique est un 2e appel : s'il échoue,
	// on garde quand même le nombre de joueurs.
	historiqueOK := true
	jours, err := serieFortnite("day", maintenant.AddDate(0, 0, -joursFortnite), maintenant)
	if err != nil {
		log.Println("Fortnite (historique) :", err)
		historiqueOK = false
	} else {
		complets := make([]pointJour, 0, len(jours))
		for _, p := range jours {
			d.Census.Peak = max(d.Census.Peak, int(math.Round(p.Joueurs)))
			// La journée en cours n'est pas finie : son pic serait trop bas et fausserait
			// "le jour le moins joué". On ne dessine que les journées terminées.
			if !p.Date.Add(24 * time.Hour).After(maintenant) {
				complets = append(complets, p)
			}
		}
		d.ChartSVG = graphiqueJours(complets)
		if d.ChartSVG != "" {
			imax, imin := indicesExtremes(complets)
			d.Plus = &Extreme{Date: complets[imax].Date.Format("02/01"), Joueurs: espaces(int(math.Round(complets[imax].Joueurs)))}
			d.Moins = &Extreme{Date: complets[imin].Date.Format("02/01"), Joueurs: espaces(int(math.Round(complets[imin].Joueurs)))}
		}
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
