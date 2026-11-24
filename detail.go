package main

// detail.go : la description longue d'un jeu (route /game?id= de FreeToGame).
// Même principe que donnes.go : on garde la réponse en mémoire pour ne pas rappeler l'API
// à chaque visite de la page. Ici il faut un cache PAR JEU, donc une map (id -> détail).

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const urlDetail = "https://www.freetogame.com/api/game?id="

type detailEnCache struct {
	detail *JeuDetail
	date   time.Time
}

var (
	detailsMu    sync.Mutex
	detailsCache = map[int]detailEnCache{}
)

// ChargerDetail appelle FreeToGame pour UN jeu et retourne sa description longue.
func ChargerDetail(id int) (*JeuDetail, error) {
	resp, err := client.Get(urlDetail + fmt.Sprint(id))
	if err != nil {
		return nil, fmt.Errorf("appel impossible : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("l'API a répondu %d", resp.StatusCode)
	}

	var d JeuDetail
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		return nil, fmt.Errorf("JSON illisible : %w", err)
	}
	return &d, nil
}

// DetailParID retourne le détail depuis la mémoire s'il est récent, sinon rappelle l'API.
// En cas d'échec, on renvoie l'ancienne version si on en a une, sinon l'erreur.
func DetailParID(id int) (*JeuDetail, error) {
	detailsMu.Lock()
	defer detailsMu.Unlock()

	if e, ok := detailsCache[id]; ok && time.Since(e.date) < dureeCache {
		return e.detail, nil
	}

	d, err := ChargerDetail(id)
	if err != nil {
		if e, ok := detailsCache[id]; ok {
			return e.detail, nil // données un peu anciennes, mais utiles
		}
		return nil, err
	}

	detailsCache[id] = detailEnCache{detail: d, date: time.Now()}
	return d, nil
}
