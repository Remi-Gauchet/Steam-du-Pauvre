package main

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
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"
)

const (
	dureeJoueurs   = 15 * time.Minute       // au bout de ce délai, on rafraîchit les nombres de joueurs
	pauseDepart    = 200 * time.Millisecond // pause entre deux appels (5 appels par seconde au maximum)
	pauseMax       = 2 * time.Second        // si Census râle, la pause grandit, mais jamais plus que ça
	attenteMax     = 30 * time.Second       // on n'attend jamais plus longtemps qu'une 429
	essaisMax      = 3                      // nombre d'essais pour un même jeu
	sauvegardeTous = 20                     // on sauvegarde dans le fichier tous les 20 jeux chargés

	fichierJoueurs  = dossierDonnees + "/joueurs.json"
	fichierAmorcage = "cache/joueurs.json" // copie versionnée, lue si donnees/ n'existe pas encore
)

var (
	joueursMu      sync.Mutex
	joueursParID   = map[int]int{} // clé = identifiant FreeToGame du jeu, valeur = joueurs en ligne
	joueursDate    time.Time       // date du dernier rafraîchissement terminé
	joueursEnCours bool            // true pendant qu'un rafraîchissement tourne (évite d'en lancer deux)
)

// sauvegardeJoueurs : ce qu'on écrit dans donnees/joueurs.json.
type sauvegardeJoueurs struct {
	Date    time.Time   `json:"date"`
	Joueurs map[int]int `json:"joueurs"`
}

// chargerSauvegardeJoueurs relit le fichier au démarrage (s'il existe).
func chargerSauvegardeJoueurs() {
	var s sauvegardeJoueurs
	chemin := fichierJoueurs
	err := lireJSON(chemin, &s)
	if err != nil { // pas de fichier (clone propre) : on lit la copie d'amorçage
		chemin = fichierAmorcage
		err = lireJSON(chemin, &s)
	}
	if err != nil || len(s.Joueurs) == 0 {
		return // aucun des deux : le site se remplira au premier rafraîchissement
	}
	joueursMu.Lock()
	joueursParID = s.Joueurs
	joueursDate = s.Date
	joueursMu.Unlock()
	log.Println("Joueurs :", len(s.Joueurs), "jeux relus depuis", chemin)
}

// sauvegarderJoueurs écrit les données dans le fichier (voir ecrireJSON dans donnees.go).
func sauvegarderJoueurs() {
	joueursMu.Lock()
	s := sauvegardeJoueurs{Date: joueursDate, Joueurs: maps.Clone(joueursParID)}
	joueursMu.Unlock()
	if err := ecrireJSON(fichierJoueurs, s); err != nil {
		log.Println("Joueurs : sauvegarde impossible :", err)
	}
}

// joueursDe interroge Census pour un jeu Steam, jusqu'à essaisMax fois si Census demande de ralentir (erreur 429).
// À chaque 429, la pause entre deux appels double (jusqu'à pauseMax) : *pause est partagée par toute la boucle.
func joueursDe(steamID int, pause *time.Duration) (joueurs int, ok bool) {
	for range essaisMax {
		time.Sleep(*pause)
		var rep reponseJeu
		err := getJSON(client, urlCensusJeu+strconv.Itoa(steamID), &rep)
		e, ralentir := estErreurHTTP(err, http.StatusTooManyRequests)
		if !ralentir {
			return rep.CCU.Latest, err == nil // réussi, ou autre erreur : inutile de réessayer ce jeu
		}
		if *pause == pauseDepart { // la pause ne fait que grandir : ce message n'est écrit qu'une fois
			log.Println("Joueurs : Census demande de ralentir, on réduit le rythme")
		}
		*pause = min(*pause*2, pauseMax)
		time.Sleep(cmp.Or(min(e.Attente, attenteMax), 3*time.Second)) // le délai demandé par Census, sinon 3 s
	}
	return 0, false
}

// aCharger : un jeu à interroger, avec de quoi savoir s'il est connu.
type aCharger struct {
	idJeu   int // identifiant FreeToGame
	steamID int // identifiant Steam
	avis    int // nombre d'avis Steam : sert à interroger les jeux les plus connus en premier
}

// rafraichirJoueurs interroge Census pour chaque jeu présent sur Steam.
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
	index, err := IndexCensus()
	if err != nil {
		log.Println("Joueurs :", err)
		return
	}

	// La liste des jeux Steam, du plus connu au moins connu.
	liste := []aCharger{}
	for _, j := range jeux {
		if estFortnite(j.Title) {
			// Fortnite n'est pas sur Steam : son nombre de joueurs vient d'Epic Games (fortnite.go).
			if d, ok := FortnitePourJeu(); ok {
				publierJoueurs(j.ID, d.Census.Current)
			}
		} else if e, ok := index[normaliser(j.Title)]; ok {
			liste = append(liste, aCharger{idJeu: j.ID, steamID: e.AppID, avis: e.Avis})
		}
	}
	slices.SortStableFunc(liste, func(a, b aCharger) int { return cmp.Compare(b.avis, a.avis) })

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

// lancerRafraichissementJoueurs démarre un rafraîchissement en arrière-plan.
// Ne fait rien si les données sont récentes ou si un rafraîchissement est déjà en cours.
func lancerRafraichissementJoueurs() {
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

	lancerRafraichissementJoueurs() // sans effet si les données sont récentes

	copie := slices.Clone(jeux) // on ne touche jamais au cache de Collection()

	joueursMu.Lock()
	defer joueursMu.Unlock()
	for i := range copie {
		copie[i].Players = joueursParID[copie[i].ID] // 0 si le jeu n'est pas encore connu
	}
	return copie, len(joueursParID) > 0, nil
}
