package api

// mymemory.go : l'API de traduction MyMemory (https://mymemory.translated.net), SANS clé.
// Ses limites : ~5000 caractères par jour en anonyme, et une requête de 500 octets maximum.
// Si on met une adresse e-mail dans la variable d'environnement MYMEMORY_EMAIL, la limite monte à ~50000
// caractères par jour (l'e-mail n'est JAMAIS écrit dans le code ni dans Git, et c'est une adresse du groupe).
//
// Ce fichier ne fait que l'appel. La file d'attente et les travailleurs sont dans metier/traduction.go.

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const adresseMyMemory = "https://api.mymemory.translated.net/get"

// ErrQuota : l'API dit que la limite du jour est atteinte.
var ErrQuota = errors.New("quota MyMemory atteint")

var clientTraduction = &http.Client{Timeout: 8 * time.Second} // jamais d'appel sans délai maximal

// TraduireMyMemory traduit UN morceau (anglais -> français, 500 octets au maximum).
func TraduireMyMemory(morceau string) (string, error) {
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
	if _, ok := EstErreurHTTP(err, http.StatusTooManyRequests); ok {
		return "", ErrQuota
	}
	if err != nil {
		return "", fmt.Errorf("MyMemory : %w", err)
	}
	texte := strings.TrimSpace(html.UnescapeString(r.ResponseData.TranslatedText))
	statut := strings.Trim(string(r.ResponseStatus), `" `)
	switch {
	// Quand la limite du jour est atteinte, MyMemory répond parfois « 200 » avec un message d'avertissement
	// À LA PLACE de la traduction : il ne faut surtout pas le garder comme si c'était une traduction.
	case r.QuotaFinished || EstAvertissement(texte) || statut == "429":
		return "", ErrQuota
	case statut != "200":
		return "", fmt.Errorf("MyMemory : statut %s", statut)
	case texte == "":
		return "", errors.New("MyMemory : traduction vide")
	}
	return texte, nil
}

// EstAvertissement : MyMemory renvoie parfois un message d'erreur à la place de la traduction.
func EstAvertissement(texte string) bool {
	return strings.Contains(strings.ToUpper(texte), "MYMEMORY WARNING")
}
