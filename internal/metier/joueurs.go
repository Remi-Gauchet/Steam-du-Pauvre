package metier

// joueurs.go : le nombre de joueurs en ligne de chaque jeu (2e API : The Game Census).
//
// Comment ça marche :
//  1. Au démarrage, on relit le fichier donnees/joueurs.json : le site a tout de suite des données.
//  2. En arrière-plan, on interroge Census jeu par jeu (les plus connus d'abord) et on publie
//     chaque résultat dès qu'il arrive.
//  3. On sauvegarde régulièrement dans le fichier, pour le prochain démarrage.
//
// The Game Census limite le nombre d'appels (erreur 429 "Too Many Requests") :
// on les envoie UN par UN, avec une pause, et si Census demande de ralentir, on attend puis on réessaie.

import (
	"cmp"
	"log"
	"maps"
	"slices"
	"sync"
	"time"

	"SteamDuPauvre/internal/api"
	"SteamDuPauvre/internal/stockage"
)

const (
	dureeJoueurs   = 15 * time.Minute       // au bout de ce délai, on rafraîchit les nombres de joueurs
	pauseDepart    = 200 * time.Millisecond // pause entre deux appels (5 appels par seconde au maximum)
	pauseMax       = 2 * time.Second        // si Census râle, la pause grandit, mais jamais plus que ça
	attenteMax     = 30 * time.Second       // on n'attend jamais plus longtemps qu'une 429
	essaisMax      = 3                      // nombre d'essais pour un même jeu
	sauvegardeTous = 20                     // on sauvegarde dans le fichier tous les 20 jeux chargés
)

var (
	joueursMu      sync.Mutex
	joueursParID   = map[int]int{} // clé = identifiant FreeToGame du jeu, valeur = joueurs en ligne
	joueursDate    time.Time       // date du dernier rafraîchissement terminé
	joueursEnCours bool            // true pendant qu'un rafraîchissement tourne (évite d'en lancer deux)
)

// ChargerSauvegardeJoueurs relit le fichier au démarrage (s'il existe).
func ChargerSauvegardeJoueurs() {
	s, chemin, err := stockage.ChargerJoueurs()
	if err != nil || len(s.Joueurs) == 0 {
		return // aucun fichier : le site se remplira au premier rafraîchissement
	}
	joueursMu.Lock()
	joueursParID = s.Joueurs
	joueursDate = s.Date
	joueursMu.Unlock()
	log.Println("Joueurs :", len(s.Joueurs), "jeux relus depuis", chemin)
}

// sauvegarderJoueurs écrit les données dans le fichier (voir stockage/joueurs.go).
func sauvegarderJoueurs() {
	joueursMu.Lock()
	s := stockage.SauvegardeJoueurs{Date: joueursDate, Joueurs: maps.Clone(joueursParID)}
	joueursMu.Unlock()
	if err := stockage.SauvegarderJoueurs(s); err != nil {
		log.Println("Joueurs : sauvegarde impossible :", err)
	}
}

// joueursDe interroge Census pour un jeu Steam, jusqu'à essaisMax fois si Census demande de ralentir (erreur 429).
// À chaque 429, la pause entre deux appels double (jusqu'à pauseMax) : *pause est partagée par toute la boucle.
func joueursDe(steamID int, pause *time.Duration) (joueurs int, ok bool) {
	for range essaisMax {
		time.Sleep(*pause)
		n, err := api.JoueursSteam(steamID)
		attente, ralentir := api.DemandeDeRalentir(err)
		if !ralentir {
			return n, err == nil // réussi, ou autre erreur : inutile de réessayer ce jeu
		}
		if *pause == pauseDepart { // la pause ne fait que grandir : ce message n'est écrit qu'une fois
			log.Println("Joueurs : Census demande de ralentir, on réduit le rythme")
		}
		*pause = min(*pause*2, pauseMax)
		time.Sleep(cmp.Or(min(attente, attenteMax), 3*time.Second)) // le délai demandé par Census, sinon 3 s
	}
	return 0, false
}

// aCharger : un jeu à interroger, avec de quoi savoir s'il est connu.
type aCharger struct {
	idJeu   int // identifiant FreeToGame
	steamID int // identifiant Steam
	avis    int // nombre d'avis Steam : sert à interroger les jeux les plus connus en premier
}

// jeuxSteam retourne les jeux présents dans l'index de Census, du plus connu au moins connu.
func jeuxSteam(jeux []Jeu, index map[string]api.EntreeIndex) []aCharger {
	var liste []aCharger
	for _, j := range jeux {
		// Fortnite n'est pas sur Steam : son nombre de joueurs vient d'Epic Games (api/fortnite.go).
		if e, ok := index[api.Normaliser(j.Title)]; ok && !api.EstFortnite(j.Title) {
			liste = append(liste, aCharger{idJeu: j.ID, steamID: e.AppID, avis: e.Avis})
		}
	}
	slices.SortStableFunc(liste, func(a, b aCharger) int { return cmp.Compare(b.avis, a.avis) })
	return liste
}

// rafraichirJoueurs interroge Epic Games pour Fortnite, puis Census pour chaque jeu présent sur Steam.
func rafraichirJoueurs() {
	// Quoi qu'il arrive, on indique à la fin que le rafraîchissement est terminé.
	defer func() {
		joueursMu.Lock()
		joueursEnCours = false
		joueursMu.Unlock()
	}()

	jeux, err := Collection()
	if err != nil {
		log.Println("Joueurs :", err)
		return
	}
	index, err := api.IndexCensus()
	if err != nil {
		log.Println("Joueurs :", err)
		return
	}

	if i := slices.IndexFunc(jeux, func(j Jeu) bool { return api.EstFortnite(j.Title) }); i >= 0 {
		if f, ok := api.FortnitePourJeu(); ok {
			publierJoueurs(jeux[i].ID, f.Census.Current)
		}
	}

	liste := jeuxSteam(jeux, index)
	debut := time.Now()
	pause := pauseDepart
	charges := 0
	for _, jeu := range liste {
		n, ok := joueursDe(jeu.steamID, &pause)
		if !ok {
			continue
		}
		publierJoueurs(jeu.idJeu, n) // les visiteurs voient ce jeu sans attendre la fin
		charges++
		if charges%sauvegardeTous == 0 {
			sauvegarderJoueurs() // sauvegarde en cours de route (la date reste l'ancienne)
		}
	}

	joueursMu.Lock()
	joueursDate = time.Now() // même en cas d'échec : on réessaie plus tard, pas à chaque visite
	joueursMu.Unlock()
	sauvegarderJoueurs()
	log.Printf("Joueurs : %d jeux sur %d chargés (%d échec(s)) en %s", charges, len(liste), len(liste)-charges, time.Since(debut).Round(time.Second))
}

// publierJoueurs enregistre le nombre de joueurs d'un jeu (visible tout de suite par les pages).
func publierJoueurs(idJeu, n int) {
	joueursMu.Lock()
	joueursParID[idJeu] = n
	joueursMu.Unlock()
}

// PrechargerIndexCensus télécharge la liste des jeux de The Game Census, pour que la première fiche
// consultée n'ait pas à l'attendre. À lancer avec « go » au démarrage.
func PrechargerIndexCensus() {
	_, _ = api.IndexCensus() // une erreur est déjà écrite dans le terminal par le cache
}

// LancerRafraichissementJoueurs démarre un rafraîchissement en arrière-plan.
// Ne fait rien si les données sont récentes ou si un rafraîchissement est déjà en cours.
func LancerRafraichissementJoueurs() {
	joueursMu.Lock()
	defer joueursMu.Unlock()
	if joueursEnCours || time.Since(joueursDate) < dureeJoueurs {
		return
	}
	joueursEnCours = true
	go rafraichirJoueurs()
}

// CollectionAvecJoueurs retourne une COPIE de la collection avec le champ Players rempli.
// Le booléen vaut false tant qu'aucun nombre de joueurs n'est connu.
func CollectionAvecJoueurs() ([]Jeu, bool, error) {
	jeux, err := Collection()
	if err != nil {
		return nil, false, err
	}

	LancerRafraichissementJoueurs() // sans effet si les données sont récentes

	copie := slices.Clone(jeux) // on ne touche jamais au cache de Collection()

	joueursMu.Lock()
	defer joueursMu.Unlock()
	for i := range copie {
		copie[i].Players = joueursParID[copie[i].ID] // 0 si le jeu n'est pas encore connu
	}
	return copie, len(joueursParID) > 0, nil
}
