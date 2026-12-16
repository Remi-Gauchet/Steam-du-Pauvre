package main

// donnees.go : les outils partagés par toutes les API et tous les fichiers du site.
//   - getJSON / ouvrir : UN seul endroit pour appeler une API (délai, code HTTP, décodage JSON) ;
//   - memoire : UN seul cache en mémoire (données récentes, sinon nouvel appel, sinon anciennes données) ;
//   - lireJSON / ecrireJSON : lire et écrire un fichier de donnees/ sans jamais le laisser à moitié écrit.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

const (
	dossierDonnees = "donnees"
	dureeCache     = 10 * time.Minute // une réponse d'API reste « fraîche » 10 minutes
	dureeEchec     = 30 * time.Second // après un échec, on attend avant de rappeler l'API
	tailleMaxJSON  = 16 << 20         // 16 Mo : aucune de nos réponses n'en approche
)

// client : délai limite de 5 secondes pour la réponse des API.
var client = &http.Client{Timeout: 5 * time.Second}

// ---------- 1. Appeler une API ----------

// erreurHTTP : l'API a répondu, mais pas « 200 OK ».
type erreurHTTP struct {
	Code    int
	Attente time.Duration // pour une 429 : le temps que l'API demande d'attendre (en-tête Retry-After)
}

func (e *erreurHTTP) Error() string { return fmt.Sprintf("l'API a répondu %d", e.Code) }

// ouvrir appelle une adresse et vérifie le code HTTP. L'appelant doit fermer resp.Body.
func ouvrir(c *http.Client, adresse string) (*http.Response, error) {
	resp, err := c.Get(adresse)
	if err != nil {
		return nil, fmt.Errorf("appel impossible : %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		e := &erreurHTTP{Code: resp.StatusCode}
		if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 {
			e.Attente = time.Duration(s) * time.Second
		}
		return nil, e
	}
	return resp, nil
}

// getJSON appelle une adresse et range la réponse JSON dans dest.
func getJSON(c *http.Client, adresse string, dest any) error {
	resp, err := ouvrir(c, adresse)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(io.LimitReader(resp.Body, tailleMaxJSON)).Decode(dest); err != nil {
		return fmt.Errorf("JSON illisible : %w", err)
	}
	return nil
}

// ---------- 2. Le cache en mémoire ----------

// memoire garde en mémoire le résultat d'un appel, pour chaque clé (l'identifiant d'un jeu, par exemple).
type memoire[K comparable, V any] struct {
	nom        string        // pour les messages du terminal
	duree      time.Duration // durée pendant laquelle une donnée est « fraîche »
	pauseEchec time.Duration // après un échec, on ne rappelle pas l'API avant ce délai

	mu      sync.Mutex
	entrees map[K]entree[V]
}

type entree[V any] struct {
	valeur V
	ok     bool      // true si valeur contient une vraie donnée
	date   time.Time // date du dernier appel réussi
	echec  time.Time // date du dernier échec
}

func nouvelleMemoire[K comparable, V any](nom string, duree, pauseEchec time.Duration) *memoire[K, V] {
	return &memoire[K, V]{nom: nom, duree: duree, pauseEchec: pauseEchec, entrees: map[K]entree[V]{}}
}

// obtenir retourne la donnée de la clé :
//  1. depuis la mémoire si elle est récente ;
//  2. sinon en appelant charger ;
//  3. si charger échoue : l'ancienne donnée si on en a une (un peu vieille, mais utile), sinon l'erreur.
//
// Après un échec, on attend pauseEchec avant de réessayer : les visiteurs n'attendent pas l'API à chaque page.
func (m *memoire[K, V]) obtenir(cle K, charger func() (V, error)) (V, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	e := m.entrees[cle]
	if e.ok && time.Since(e.date) < m.duree {
		return e.valeur, nil // 1. donnée récente
	}
	if time.Since(e.echec) >= m.pauseEchec { // pas d'échec récent : on peut rappeler l'API
		v, err := charger()
		if err == nil {
			m.entrees[cle] = entree[V]{valeur: v, ok: true, date: time.Now()}
			return v, nil // 2. nouvelle donnée
		}
		log.Println(m.nom, ":", err)
		e.echec = time.Now()
		m.entrees[cle] = e
		if !e.ok {
			var rien V
			return rien, err
		}
	}
	if e.ok {
		return e.valeur, nil // 3. ancienne donnée, faute de mieux
	}
	var rien V
	return rien, fmt.Errorf("%s indisponible (nouvel essai bientôt)", m.nom)
}

// ---------- 3. Les fichiers de donnees/ ----------

var fichiersMu sync.Mutex // une seule écriture de fichier à la fois

// lireJSON relit un fichier JSON dans dest.
func lireJSON(chemin string, dest any) error {
	data, err := os.ReadFile(chemin)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// ecrireJSON écrit v dans un fichier. On écrit d'abord un fichier temporaire, puis on le renomme :
// si le serveur s'arrête au mauvais moment, l'ancien fichier n'est jamais à moitié écrit.
func ecrireJSON(chemin string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fichiersMu.Lock()
	defer fichiersMu.Unlock()
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		return err
	}
	tmp := chemin + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, chemin)
}

// estErreurHTTP dit si err vient d'une réponse HTTP avec ce code (ex : 429), et la retourne.
func estErreurHTTP(err error, code int) (*erreurHTTP, bool) {
	var e *erreurHTTP
	if errors.As(err, &e) && e.Code == code {
		return e, true
	}
	return nil, false
}
