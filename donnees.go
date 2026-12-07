package main

import (
	"log"
	"sync"
	"time"
)

const dureeCache = 10 * time.Minute

var (
	cacheMu   sync.Mutex
	cacheJeux []Jeu
	cacheDate time.Time
)

// Collection retourne la liste des jeux, depuis la mémoire si elle est récente.
func Collection() ([]Jeu, error) {
	cacheMu.Lock()
	defer cacheMu.Unlock()

	if cacheJeux != nil && time.Since(cacheDate) < dureeCache {
		return cacheJeux, nil
	}

	jeux, err := ChargerJeux()
	if err != nil {
		log.Println("API :", err)
		if cacheJeux != nil {
			return cacheJeux, nil // données un peu anciennes, mais utiles
		}
		return nil, err
	}

	cacheJeux, cacheDate = jeux, time.Now()
	return jeux, nil
}

// JeuParID cherche un jeu précis dans la collection.
// Retourne (jeu, true, nil) si trouvé, (Jeu{}, false, nil) si inconnu.
func JeuParID(id int) (Jeu, bool, error) {
	jeux, err := Collection()
	if err != nil {
		return Jeu{}, false, err
	}
	for _, j := range jeux {
		if j.ID == id {
			return j, true, nil
		}
	}
	return Jeu{}, false, nil
}
