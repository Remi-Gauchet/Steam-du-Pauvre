package metier

// traduction.go : traduit en français les descriptions des jeux (qui sont en anglais dans FreeToGame).
//
// L'appel à l'API MyMemory est dans api/mymemory.go, le fichier donnees/traductions.json dans stockage/traductions.go.
// Ici : la file d'attente et les travailleurs.
//
// Principe :
//  1. un gabarit demande la traduction d'un texte (fonction tdesc, voir web/langue.go) ;
//  2. si on l'a déjà (donnees/ ou cache/traductions.json), on l'affiche tout de suite ;
//  3. sinon on affiche l'ANGLAIS (la page ne ralentit jamais) et le texte est mis dans une file d'attente ;
//  4. un petit travailleur en arrière-plan traduit la file, UN morceau à la fois, avec une pause entre deux appels ;
//  5. au prochain rafraîchissement de la page, la traduction est là.
//
// On traduit morceau par morceau (400 octets au plus), car l'API refuse les textes plus longs.

import (
	"errors"
	"log"
	"maps"
	"os"
	"strings"
	"sync"
	"time"

	"SteamDuPauvre/internal/api"
	"SteamDuPauvre/internal/stockage"
)

const (
	tailleMorceauMax  = 400 // octets : l'API accepte 500 au maximum, on garde de la marge
	fileMax           = 300 // on ne met pas plus de 300 morceaux en attente
	pauseEntreAppels  = 300 * time.Millisecond
	nbTravailleurs    = 4              // traductions faites en même temps (une page = beaucoup de petites descriptions)
	pauseApresQuota   = 24 * time.Hour // quota fini : on arrête d'appeler l'API pendant 24 heures
	pauseApresAbandon = 10 * time.Minute
	essaisTraduction  = 3
)

// traducteur : tout ce qui est partagé entre les pages (qui demandent) et le travailleur (qui traduit).
// Le mutex évite que deux goroutines touchent aux mêmes tables en même temps.
type traducteur struct {
	mu           sync.Mutex
	cache        map[string]string    // morceau anglais -> morceau français
	haute, basse []string             // files d'attente : haute = fiche d'un jeu, basse = cartes de la liste
	enAttente    map[string]bool      // morceaux déjà dans une file (évite les doublons)
	echecs       map[string]int       // nombre d'échecs de chaque morceau
	abandon      map[string]time.Time // morceaux abandonnés (réessayés plus tard)
	bloqueJusqua time.Time            // quota fini : pas d'appel avant cette heure
	reveil       chan struct{}        // réveille le travailleur quand il y a du travail
}

var trad = &traducteur{
	cache:     map[string]string{},
	enAttente: map[string]bool{},
	echecs:    map[string]int{},
	abandon:   map[string]time.Time{},
	reveil:    make(chan struct{}, nbTravailleurs),
}

// ---------- Découper un texte ----------

// decouper coupe un texte en morceaux de 400 octets au plus, de préférence à la fin d'une phrase.
func decouper(texte string) []string {
	var morceaux []string
	var cur strings.Builder
	envoyer := func() {
		if cur.Len() > 0 {
			morceaux = append(morceaux, cur.String())
			cur.Reset()
		}
	}
	for _, mot := range strings.Fields(texte) {
		if cur.Len() > 0 && cur.Len()+1+len(mot) > tailleMorceauMax {
			envoyer()
		}
		if cur.Len() > 0 {
			cur.WriteByte(' ')
		}
		cur.WriteString(mot)
		// assez long et fin de phrase : on coupe ici
		if cur.Len() > 250 && strings.HasSuffix(mot, ".") {
			envoyer()
		}
	}
	envoyer()
	return morceaux
}

// ---------- Ce que les gabarits appellent ----------

// TraduireDescription retourne la traduction française d'un texte anglais.
// ok == false : pas encore prête (le texte est mis en file, on affichera l'original en attendant).
// enCours == true : au moins un morceau est VRAIMENT en attente de traduction (la page peut se rafraîchir toute seule).
func TraduireDescription(texte string, prioritaire bool) (fr string, ok bool, enCours bool) {
	morceaux := decouper(texte)
	trad.mu.Lock()
	defer trad.mu.Unlock()

	var traduits []string
	for _, m := range morceaux {
		if fr, ok := trad.cache[m]; ok {
			traduits = append(traduits, fr)
		} else if trad.enfilerSansVerrou(m, prioritaire) {
			enCours = true
		}
	}
	if len(traduits) < len(morceaux) {
		return strings.Join(morceaux, " "), false, enCours
	}
	return strings.Join(traduits, " "), true, false
}

// QuotaBloque : true si MyMemory a dit « limite du jour atteinte » (inutile alors de rafraîchir la page).
func QuotaBloque() bool {
	trad.mu.Lock()
	defer trad.mu.Unlock()
	return time.Now().Before(trad.bloqueJusqua)
}

// enfilerSansVerrou met un morceau en file. Elle retourne true s'il sera bien traduit,
// false s'il est refusé (abandonné récemment, ou file pleine).
// Le mutex doit DÉJÀ être pris par l'appelant.
func (tr *traducteur) enfilerSansVerrou(morceau string, prioritaire bool) bool {
	if tr.enAttente[morceau] {
		return true
	}
	if time.Now().Before(tr.abandon[morceau]) || len(tr.haute)+len(tr.basse) >= fileMax {
		return false
	}
	tr.enAttente[morceau] = true
	if prioritaire {
		tr.haute = append(tr.haute, morceau)
	} else {
		tr.basse = append(tr.basse, morceau)
	}
	select {
	case tr.reveil <- struct{}{}: // réveille un travailleur
	default: // ils sont déjà tous réveillés
	}
	return true
}

// ---------- Le travailleur en arrière-plan ----------

// LancerTraduction relit les traductions déjà faites, puis démarre les travailleurs en arrière-plan.
func LancerTraduction() {
	chargerTraductions()
	chargerBlocage() // avant les travailleurs : ils ne doivent pas appeler l'API si on est encore bloqué
	for range nbTravailleurs {
		go travailleur()
	}
}

// travailleur : prend un morceau dans la file, le traduit, recommence. Plusieurs tournent en même temps.
func travailleur() {
	for {
		trad.mu.Lock()
		attente := time.Until(trad.bloqueJusqua)
		if attente > 0 { // quota fini : on dort (par tranches d'une minute, pour rester réveillable)
			trad.mu.Unlock()
			time.Sleep(min(attente, time.Minute))
			continue
		}
		morceau, ok := trad.prendreSansVerrou()
		trad.mu.Unlock()
		if !ok { // rien à faire : on dort jusqu'à la prochaine demande
			<-trad.reveil
			continue
		}

		fr, err := api.TraduireMyMemory(morceau)
		if err == nil {
			trad.garder(morceau, fr)
		} else {
			trad.noterEchec(morceau, err)
		}
		time.Sleep(pauseEntreAppels)
	}
}

// garder retient une traduction, puis sauvegarde toutes les traductions dans le fichier.
func (tr *traducteur) garder(morceau, fr string) {
	tr.mu.Lock()
	tr.cache[morceau] = fr
	delete(tr.enAttente, morceau)
	delete(tr.echecs, morceau)
	copie := maps.Clone(tr.cache) // copie : on écrit le fichier sans bloquer les pages
	tr.mu.Unlock()

	if err := stockage.SauvegarderTraductions(copie); err != nil {
		log.Println("traductions :", err)
	}
}

// noterEchec remet le morceau en file pour plus tard, ou l'abandonne après trop d'échecs.
func (tr *traducteur) noterEchec(morceau string, err error) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	if errors.Is(err, api.ErrQuota) {
		tr.bloqueJusqua = time.Now().Add(pauseApresQuota)
		log.Println("traduction : quota MyMemory atteint, pause jusqu'au", tr.bloqueJusqua.Format("02/01 à 15:04"))
		// on note l'heure sur le disque : la pause continue même si on redémarre le serveur
		if err := stockage.SauvegarderBlocage(tr.bloqueJusqua); err != nil {
			log.Println("traductions :", err)
		}
		tr.haute = append([]string{morceau}, tr.haute...) // on le retraduira plus tard
		return
	}
	log.Println("traduction :", err)
	tr.echecs[morceau]++
	if tr.echecs[morceau] < essaisTraduction {
		tr.basse = append(tr.basse, morceau)
		return
	}
	delete(tr.enAttente, morceau)
	delete(tr.echecs, morceau)
	tr.abandon[morceau] = time.Now().Add(pauseApresAbandon)
}

// prendreSansVerrou retire le prochain morceau de la file (celles de la fiche d'abord).
func (tr *traducteur) prendreSansVerrou() (string, bool) {
	for _, file := range []*[]string{&tr.haute, &tr.basse} {
		if len(*file) > 0 {
			m := (*file)[0]
			*file = (*file)[1:]
			return m, true
		}
	}
	return "", false
}

// ---------- Les fichiers donnees/traductions.json et donnees/quota.json ----------

// chargerBlocage relit l'heure de fin de pause, si le quota avait été atteint avant l'arrêt du serveur.
func chargerBlocage() {
	fin, err := stockage.ChargerBlocage()
	if err != nil {
		if !os.IsNotExist(err) { // pas de fichier : le quota n'a jamais été atteint
			log.Println("quota.json illisible :", err)
		}
		return
	}
	if time.Now().Before(fin) {
		trad.mu.Lock()
		trad.bloqueJusqua = fin
		trad.mu.Unlock()
		log.Println("traduction : quota MyMemory atteint, pas d'appel avant le", fin.Format("02/01 à 15:04"))
	}
}

// chargerTraductions réunit deux fichiers :
//   - donnees/traductions.json : ce que CE PC a traduit (ignoré par Git) ;
//   - cache/traductions.json : la copie versionnée, présente dès le clone.
//
// Les deux se complètent. Si un morceau est dans les deux, cache/ gagne :
// une traduction corrigée à la main dans cache/ est donc bien affichée.
func chargerTraductions() {
	locales, errLocales := stockage.ChargerTraductions()
	if errLocales != nil && !os.IsNotExist(errLocales) { // pas encore de fichier : normal au premier lancement
		log.Println("donnees/traductions.json illisible :", errLocales)
	}
	partagees, err := stockage.ChargerTraductionsAmorcage()
	if err != nil && !os.IsNotExist(err) {
		log.Println("cache/traductions.json illisible :", err)
	}

	toutes := map[string]string{}
	for _, lues := range []map[string]string{locales, partagees} { // partagees en dernier : elle gagne
		for en, fr := range lues {
			if !api.EstAvertissement(fr) { // on ne reprend jamais un message d'erreur
				toutes[en] = fr
			}
		}
	}

	trad.mu.Lock()
	trad.cache = maps.Clone(toutes) // une copie : les travailleurs modifieront trad.cache
	trad.mu.Unlock()
	log.Printf("Traductions : %d relues (%d dans donnees/, %d dans cache/)", len(toutes), len(locales), len(partagees))

	// donnees/ contient ainsi toujours TOUT : le copier vers cache/ ne fait rien perdre.
	// (Si donnees/ est illisible, on n'y touche pas ici.)
	if (errLocales == nil || os.IsNotExist(errLocales)) && !maps.Equal(toutes, locales) {
		if err := stockage.SauvegarderTraductions(toutes); err != nil {
			log.Println("traductions :", err)
		}
	}
}
