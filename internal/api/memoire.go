package api

// memoire.go : UN seul cache en mémoire pour toutes les API
// (données récentes, sinon nouvel appel, sinon anciennes données).

import (
	"fmt"
	"log"
	"sync"
	"time"
)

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
