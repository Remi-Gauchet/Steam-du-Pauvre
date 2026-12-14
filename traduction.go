package main

// traduction.go : traduit en français les descriptions des jeux (qui sont en anglais dans FreeToGame).
//
// API utilisée : MyMemory (https://mymemory.translated.net), SANS clé : un « git clone » tout neuf marche.
// Ses limites : ~5000 caractères par jour en anonyme, et une requête de 500 octets maximum.
// Si on met une adresse e-mail dans la variable d'environnement MYMEMORY_EMAIL, la limite monte à ~50000
// caractères par jour (l'e-mail n'est JAMAIS écrit dans le code ni dans Git, et c'est une adresse du groupe, pas celle d'un visiteur).
//
// Principe :
//  1. un gabarit demande la traduction d'un texte (fonction tdesc) ;
//  2. si on l'a déjà (donnees/traductions.json), on l'affiche tout de suite ;
//  3. sinon on affiche l'ANGLAIS (la page ne ralentit jamais) et le texte est mis dans une file d'attente ;
//  4. un petit travailleur en arrière-plan traduit la file, UN morceau à la fois, avec une pause entre deux appels ;
//  5. au prochain rafraîchissement de la page, la traduction est là.
//
// On traduit morceau par morceau (400 octets au plus), car l'API refuse les textes plus longs.

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log"
	"maps"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	fichierTraductions = dossierDonnees + "/traductions.json"
	adresseMyMemory    = "https://api.mymemory.translated.net/get"
	tailleMorceauMax   = 400 // octets : l'API accepte 500 au maximum, on garde de la marge
	fileMax            = 300 // on ne met pas plus de 300 morceaux en attente
	pauseEntreAppels   = 300 * time.Millisecond
	nbTravailleurs     = 4         // traductions faites en même temps (une page = beaucoup de petites descriptions)
	pauseApresQuota    = time.Hour // quota fini : on arrête d'appeler l'API pendant une heure
	pauseApresAbandon  = 10 * time.Minute
	essaisTraduction   = 3
)

// errQuota : l'API dit que la limite du jour est atteinte.
var errQuota = errors.New("quota MyMemory atteint")

var clientTraduction = &http.Client{Timeout: 8 * time.Second} // jamais d'appel sans délai maximal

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

// traduireDescription retourne la traduction française d'un texte anglais.
// ok == false : pas encore prête (le texte est mis en file, on affichera l'original en attendant).
// enCours == true : au moins un morceau est VRAIMENT en attente de traduction (la page peut se rafraîchir toute seule).
func traduireDescription(texte string, prioritaire bool) (fr string, ok bool, enCours bool) {
	texte = strings.Join(strings.Fields(texte), " ")
	if texte == "" {
		return "", true, false
	}
	morceaux := decouper(texte)
	trad.mu.Lock()
	defer trad.mu.Unlock()

	resultat := make([]string, 0, len(morceaux))
	complet := true
	for _, m := range morceaux {
		if fr, ok := trad.cache[m]; ok {
			resultat = append(resultat, fr)
			continue
		}
		complet = false
		trad.enfilerSansVerrou(m, prioritaire)
		if trad.enAttente[m] { // pas abandonné, pas refusé (file pleine) : il sera bien traduit
			enCours = true
		}
	}
	if !complet {
		return texte, false, enCours
	}
	return strings.Join(resultat, " "), true, false
}

// descriptionTraduite : ce que le gabarit affiche. En anglais : le texte tel quel.
// En français : la traduction si on l'a, sinon l'original anglais en attendant.
// *attente passe à true si une traduction est en cours (voir render dans vues.go).
func descriptionTraduite(lang, texte string, prioritaire bool, attente *bool) string {
	if lang != "fr" {
		return texte
	}
	fr, _, enCours := traduireDescription(texte, prioritaire)
	if enCours {
		*attente = true
	}
	return fr
}

// quotaBloque : true si MyMemory a dit « limite du jour atteinte » (inutile alors de rafraîchir la page).
func quotaBloque() bool {
	trad.mu.Lock()
	defer trad.mu.Unlock()
	return time.Now().Before(trad.bloqueJusqua)
}

// noteDescription : la petite phrase sous la description (vide en anglais).
func noteDescription(lang, texte string) string {
	if lang != "fr" || strings.TrimSpace(texte) == "" {
		return ""
	}
	if _, ok, _ := traduireDescription(texte, true); ok {
		return "Description traduite automatiquement (MyMemory)."
	}
	return "Traduction en cours ou indisponible : description d'origine en anglais. Recharge la page dans un instant."
}

// enfilerSansVerrou : le mutex doit DÉJÀ être pris par l'appelant.
func (tr *traducteur) enfilerSansVerrou(morceau string, prioritaire bool) {
	if tr.enAttente[morceau] {
		return
	}
	if fin, ok := tr.abandon[morceau]; ok && time.Now().Before(fin) {
		return
	}
	if len(tr.haute)+len(tr.basse) >= fileMax {
		return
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
}

// ---------- Le travailleur en arrière-plan ----------

// lancerTraduction : à lancer avec « go » au démarrage (voir main.go).
func lancerTraduction() {
	chargerTraductions()
	for i := 1; i < nbTravailleurs; i++ {
		go travailleur()
	}
	travailleur()
}

// travailleur : prend un morceau dans la file, le traduit, recommence. Plusieurs tournent en même temps.
func travailleur() {
	for {
		trad.mu.Lock()
		attente := time.Until(trad.bloqueJusqua)
		if attente > 0 { // quota fini : on dort (par tranches d'une minute, pour rester réveillable)
			trad.mu.Unlock()
			if attente > time.Minute {
				attente = time.Minute
			}
			time.Sleep(attente)
			continue
		}
		morceau, ok := trad.prendreSansVerrou()
		trad.mu.Unlock()
		if !ok { // rien à faire : on dort jusqu'à la prochaine demande
			<-trad.reveil
			continue
		}

		fr, err := appelerMyMemory(morceau)

		trad.mu.Lock()
		switch {
		case err == nil:
			trad.cache[morceau] = fr
			delete(trad.enAttente, morceau)
			delete(trad.echecs, morceau)
		case errors.Is(err, errQuota):
			log.Println("traduction : quota MyMemory atteint, pause d'une heure")
			trad.bloqueJusqua = time.Now().Add(pauseApresQuota)
			trad.haute = append([]string{morceau}, trad.haute...) // on le retraduira plus tard
		default:
			log.Println("traduction :", err)
			trad.echecs[morceau]++
			if trad.echecs[morceau] >= essaisTraduction {
				delete(trad.enAttente, morceau)
				delete(trad.echecs, morceau)
				trad.abandon[morceau] = time.Now().Add(pauseApresAbandon)
			} else {
				trad.basse = append(trad.basse, morceau)
			}
		}
		var sauvegarde map[string]string
		if err == nil {
			sauvegarde = maps.Clone(trad.cache) // copie : on écrit le fichier sans bloquer les pages
		}
		trad.mu.Unlock()

		if sauvegarde != nil {
			if err := ecrireJSON(fichierTraductions, sauvegarde); err != nil {
				log.Println("traductions :", err)
			}
		}
		time.Sleep(pauseEntreAppels)
	}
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

// ---------- L'appel à MyMemory ----------

// appelerMyMemory traduit UN morceau (anglais -> français).
func appelerMyMemory(morceau string) (string, error) {
	v := url.Values{}
	v.Set("q", morceau)
	v.Set("langpair", "en|fr")
	if mail := os.Getenv("MYMEMORY_EMAIL"); mail != "" {
		v.Set("de", mail) // optionnel : multiplie la limite du jour par 10
	}
	var r struct {
		ResponseData struct {
			TranslatedText string `json:"translatedText"`
		} `json:"responseData"`
		QuotaFinished  bool            `json:"quotaFinished"`
		ResponseStatus json.RawMessage `json:"responseStatus"` // tantôt 200, tantôt "200"
	}
	err := getJSON(clientTraduction, adresseMyMemory+"?"+v.Encode(), &r)
	if _, ok := estErreurHTTP(err, http.StatusTooManyRequests); ok {
		return "", errQuota
	}
	if err != nil {
		return "", fmt.Errorf("MyMemory : %w", err)
	}
	texte := strings.TrimSpace(html.UnescapeString(r.ResponseData.TranslatedText))
	// Quand la limite du jour est atteinte, MyMemory répond parfois « 200 » avec un message d'avertissement
	// À LA PLACE de la traduction : il ne faut surtout pas le garder comme si c'était une traduction.
	if r.QuotaFinished || estAvertissement(texte) {
		return "", errQuota
	}
	if statut := strings.Trim(string(r.ResponseStatus), `" `); statut == "429" {
		return "", errQuota
	} else if statut != "200" {
		return "", fmt.Errorf("MyMemory : statut %s", statut)
	}
	if texte == "" {
		return "", errors.New("MyMemory : traduction vide")
	}
	return texte, nil
}

// ---------- Le fichier donnees/traductions.json ----------

// estAvertissement : MyMemory renvoie parfois un message d'erreur à la place de la traduction.
func estAvertissement(texte string) bool {
	return strings.Contains(strings.ToUpper(texte), "MYMEMORY WARNING")
}

// chargerTraductions relit les traductions déjà faites (le fichier est écrit par le travailleur).
func chargerTraductions() {
	var lues map[string]string
	if err := lireJSON(fichierTraductions, &lues); err != nil {
		if !os.IsNotExist(err) { // pas encore de fichier : normal au premier lancement
			log.Println("traductions.json illisible, on repart de zéro :", err)
		}
		return
	}
	trad.mu.Lock()
	for en, fr := range lues {
		if !estAvertissement(fr) { // on ne reprend jamais un message d'erreur
			trad.cache[en] = fr
		}
	}
	trad.mu.Unlock()
	log.Println("traductions relues :", len(lues))
}
