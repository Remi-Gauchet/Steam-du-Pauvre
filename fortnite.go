package main

// fortnite.go : les joueurs de Fortnite, via la Fortnite Data API d'Epic Games.
//
// Fortnite n'est pas sur Steam : The Game Census (census.go) ne connaît pas ses joueurs.
// L'API d'Epic donne ses chiffres ÎLE PAR ÎLE (Battle Royale, LEGO Fortnite...) : pour avoir un
// vrai ordre de grandeur, on additionne les îles listées dans ilesFortnite.
//
// Cette API ne donne pas "les joueurs à cet instant" mais le PIC de joueurs simultanés (CCU)
// de chaque tranche de temps :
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
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	urlFortnite = "https://api.fortnite.com/ecosystem/v1/islands/"

	// Page dédiée de Fortnite sur l'Epic Games Store (bouton du bas de la fiche).
	lienEpicFortnite = "https://store.epicgames.com/fr/p/fortnite"

	joursFortnite = 7 // l'API ne remonte pas plus loin
)

// ileFortnite : une île dont on additionne les joueurs.
type ileFortnite struct {
	Nom  string // affiché sous le compteur
	Code string // code de l'île dans la Fortnite Data API (route GET /islands)
}

// ilesFortnite : la PREMIÈRE île sert de référence pour choisir la tranche de 10 minutes à lire.
// Pour en ajouter une, copie une ligne et mets son nom et son code.
var ilesFortnite = []ileFortnite{
	{"Battle Royale", "experience_br"},
	{"Reload", "experience_reload"},
	{"OG", "experience_og"},
	// Pour ajouter une île : {"Nom affiché", "code de l'île"},
}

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

// serieFortnite appelle l'API pour UNE île et UN intervalle ("minute", "hour" ou "day") et retourne
// les points rangés du plus ancien au plus récent. Si depuis est vide, l'API choisit sa période par défaut.
func serieFortnite(code, intervalle string, depuis, jusqua time.Time) ([]pointJour, error) {
	adresse := urlFortnite + code + "/metrics/" + intervalle + "/peak-ccu"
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
// Le booléen vaut false si on n'a rien à afficher (aucune île, API en panne...) : ce n'est pas une erreur.
func FortnitePourJeu() (DonneesCensus, bool) {
	if len(ilesFortnite) == 0 {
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

	// 1. Joueurs "en ligne". On choisit la tranche de 10 minutes avec l'île de référence :
	// la dernière tranche qui contient des joueurs (celle en cours n'est pas terminée, l'API la renvoie à 0).
	reference, err := serieFortnite(ilesFortnite[0].Code, "minute", time.Time{}, time.Time{})
	if err != nil {
		log.Println("Fortnite (joueurs en ligne) :", err)
		fortniteEchec = time.Now()
		return fortniteCache.donnees, fortniteCache.ok
	}
	ref := reference[len(reference)-1]
	for i := len(reference) - 1; i >= 0; i-- {
		if reference[i].Joueurs > 0 {
			ref = reference[i]
			break
		}
	}

	// On additionne les autres îles POUR LA MÊME TRANCHE : un joueur n'est que sur une île à la fois,
	// donc la somme des joueurs simultanés est juste. Une île qui ne répond pas est simplement ignorée.
	total := ref.Joueurs
	detail := []string{ilesFortnite[0].Nom + " " + espaces(int(math.Round(ref.Joueurs)))}
	for _, ile := range ilesFortnite[1:] {
		serie, err := serieFortnite(ile.Code, "minute", time.Time{}, time.Time{})
		if err != nil {
			log.Println("Fortnite (joueurs en ligne,", ile.Nom, ") :", err)
			continue
		}
		for _, p := range serie {
			if p.Date.Equal(ref.Date) {
				total += p.Joueurs
				detail = append(detail, ile.Nom+" "+espaces(int(math.Round(p.Joueurs))))
				break
			}
		}
	}
	actuel := int(math.Round(total))

	var d DonneesCensus
	d.Census = &Census{
		Current: actuel,
		Peak:    actuel, // remplacé plus bas par le vrai pic des 7 jours, si l'historique répond
		Date:    ref.Date.Local().Format("02/01 15:04"),
		Periode: fmt.Sprintf("%d jours", joursFortnite),
	}
	if len(ilesFortnite) > 1 {
		d.Census.Detail = strings.Join(detail, " · ")
	}

	// 2. L'historique : un pic par jour et par île, additionnés jour par jour.
	// (La somme des pics est un peu au-dessus du vrai pic, car les îles ne culminent pas à la même heure.)
	// L'historique est un 2e appel : s'il échoue, on garde quand même le nombre de joueurs.
	sommes := map[int64]float64{} // clé = début du jour (secondes Unix)
	historiqueOK := true
	for _, ile := range ilesFortnite {
		jours, err := serieFortnite(ile.Code, "day", maintenant.AddDate(0, 0, -joursFortnite), maintenant)
		if err != nil {
			log.Println("Fortnite (historique,", ile.Nom, ") :", err)
			historiqueOK = false // une île manque : la somme serait fausse, on ne dessine rien
			break
		}
		for _, p := range jours {
			sommes[p.Date.Unix()] += p.Joueurs
		}
	}

	if historiqueOK {
		jours := make([]pointJour, 0, len(sommes))
		for t, v := range sommes {
			jours = append(jours, pointJour{Date: time.Unix(t, 0).UTC(), Joueurs: v})
		}
		sort.Slice(jours, func(a, b int) bool { return jours[a].Date.Before(jours[b].Date) })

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
