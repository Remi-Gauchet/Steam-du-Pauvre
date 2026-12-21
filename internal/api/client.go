// Package api est la couche la plus basse du site : elle parle aux API externes
// (FreeToGame, The Game Census, Fortnite Data API, MyMemory) et rien d'autre.
//
// Elle appelle une adresse, décode le JSON et retourne des structures Go.
// Elle ne connaît ni les pages HTML, ni les fichiers de donnees/, ni les règles du catalogue.
package api

// client.go : UN seul endroit pour appeler une API (délai, code HTTP, décodage JSON).

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	dureeCache    = 10 * time.Minute // une réponse d'API reste « fraîche » 10 minutes
	dureeEchec    = 30 * time.Second // après un échec, on attend avant de rappeler l'API
	tailleMaxJSON = 16 << 20         // 16 Mo : aucune de nos réponses n'en approche
)

// client : délai limite de 5 secondes pour la réponse des API.
var client = &http.Client{Timeout: 5 * time.Second}

// erreurHTTP : l'API a répondu, mais pas « 200 OK ».
type erreurHTTP struct {
	code    int
	attente time.Duration // pour une 429 : le temps que l'API demande d'attendre (en-tête Retry-After)
}

func (e *erreurHTTP) Error() string { return fmt.Sprintf("l'API a répondu %d", e.code) }

// DemandeDeRalentir dit si l'API a répondu 429 « Too Many Requests », et combien de temps elle demande d'attendre
// (0 si elle ne l'a pas précisé).
func DemandeDeRalentir(err error) (attente time.Duration, ralentir bool) {
	var e *erreurHTTP
	if errors.As(err, &e) && e.code == http.StatusTooManyRequests {
		return e.attente, true
	}
	return 0, false
}

// ouvrir appelle une adresse et vérifie le code HTTP. L'appelant doit fermer resp.Body.
func ouvrir(c *http.Client, adresse string) (*http.Response, error) {
	resp, err := c.Get(adresse)
	if err != nil {
		return nil, fmt.Errorf("appel impossible : %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		e := &erreurHTTP{code: resp.StatusCode}
		if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 {
			e.attente = time.Duration(s) * time.Second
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
