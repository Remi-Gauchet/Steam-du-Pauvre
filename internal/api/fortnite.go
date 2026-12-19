package api

// fortnite.go : les joueurs de Fortnite, via la Fortnite Data API d'Epic Games.
//
// Fortnite n'est pas sur Steam : The Game Census (census.go) ne connaît pas ses joueurs.
// On utilise les deux routes "in-client" d'Epic, qui comptent les joueurs connectés au CLIENT Fortnite
// (tous modes de jeu confondus, sans passer par les îles) :
//   - /metrics/minute/in-client-peak-ccu : un pic de joueurs simultanés (CCU) par tranche de 10 minutes ;
//   - /metrics/day/in-client-peak-ccu    : un pic par jour, sur 7 jours au maximum (limite de l'API).

import (
	"errors"
	"math"
	"net/url"
	"slices"
	"time"
)

const (
	urlFortniteMinute = "https://api.fortnite.com/ecosystem/v1/metrics/minute/in-client-peak-ccu"
	urlFortniteJour   = "https://api.fortnite.com/ecosystem/v1/metrics/day/in-client-peak-ccu"

	joursFortnite = 7 // l'API ne remonte pas plus loin
)

// Deux caches séparés : si l'historique tombe en panne, le nombre de joueurs connectés reste affiché
// (et l'historique est réessayé tout seul, sans attendre l'expiration de l'autre).
var (
	memoireFortniteConnectes = nouvelleMemoire[int, PointJour]("Fortnite (joueurs connectés)", dureeCache, dureeEchec)
	memoireFortniteJours     = nouvelleMemoire[int, []PointJour]("Fortnite (historique)", dureeCache, dureeEchec)
)

// EstFortnite dit si le jeu FreeToGame est Fortnite (on compare le titre "normalisé", voir census_index.go).
func EstFortnite(titre string) bool {
	return Normaliser(titre) == "fortnite"
}

// serieFortnite appelle UNE route de l'API et retourne les points rangés du plus ancien au plus récent.
// Si depuis est vide, l'API choisit sa période par défaut.
func serieFortnite(adresse string, depuis, jusqua time.Time) ([]PointJour, error) {
	if !depuis.IsZero() {
		v := url.Values{}
		v.Set("from", depuis.UTC().Format(time.RFC3339))
		v.Set("to", jusqua.UTC().Format(time.RFC3339))
		adresse += "?" + v.Encode()
	}

	// Pour la tranche en cours, l'API envoie "value": null, que Go lit comme 0.
	var reponse struct {
		Intervals []struct {
			Timestamp string  `json:"timestamp"`
			Value     float64 `json:"value"`
		} `json:"intervals"`
	}
	if err := getJSON(client, adresse, &reponse); err != nil {
		return nil, err
	}

	points := make([]PointJour, 0, len(reponse.Intervals))
	for _, p := range reponse.Intervals {
		if t, err := time.Parse(time.RFC3339, p.Timestamp); err == nil { // une ligne inattendue est ignorée
			points = append(points, PointJour{Date: t, Joueurs: p.Value})
		}
	}
	if len(points) == 0 {
		return nil, errors.New("aucune donnée de joueurs dans la réponse")
	}
	trierPoints(points)
	return points, nil
}

// derniersConnectes : la dernière tranche de 10 minutes qui contient des joueurs
// (celle en cours n'est pas terminée : l'API la renvoie à null).
func derniersConnectes() (PointJour, error) {
	recents, err := serieFortnite(urlFortniteMinute, time.Time{}, time.Time{})
	if err != nil {
		return PointJour{}, err
	}
	for i := len(recents) - 1; i >= 0; i-- {
		if recents[i].Joueurs > 0 {
			return recents[i], nil
		}
	}
	return recents[len(recents)-1], nil
}

// joursTermines : le pic de chaque jour, sur 7 jours. La journée en cours n'est pas finie :
// son pic serait trop bas et fausserait "le jour le moins joué". On ne garde que les journées terminées.
func joursTermines() ([]PointJour, error) {
	maintenant := time.Now()
	jours, err := serieFortnite(urlFortniteJour, maintenant.AddDate(0, 0, -joursFortnite), maintenant)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(jours, func(p PointJour) bool {
		return p.Date.Add(24 * time.Hour).After(maintenant)
	}), nil
}

// FortnitePourJeu retourne les joueurs de Fortnite sous la même forme que CensusPourJeu :
// la fiche n'a donc pas besoin de savoir d'où viennent les chiffres.
//   - Census.Current : joueurs connectés au dernier relevé ;
//   - Census.Peak : pic de la veille (le libellé est dans Census.LibellePic) ;
//   - Points : les pics quotidiens, pour le graphique.
//
// Le booléen vaut false si on n'a rien à afficher (API en panne...) : ce n'est pas une erreur.
func FortnitePourJeu() (Frequentation, bool) {
	dernier, err := memoireFortniteConnectes.obtenir(0, derniersConnectes)
	if err != nil {
		return Frequentation{}, false
	}
	f := Frequentation{
		Census: &Census{
			Current: int(math.Round(dernier.Joueurs)),
			Date:    dernier.Date.Local().Format("02/01 15:04"),
			Note:    "Toutes plateformes confondues",
		},
		TitreCourbe: "Pic de joueurs par jour",
	}

	// Le pic de la veille et l'historique : s'ils manquent, on garde quand même les joueurs connectés.
	if jours, err := memoireFortniteJours.obtenir(0, joursTermines); err == nil && len(jours) > 0 {
		veille := jours[len(jours)-1]
		f.Census.Peak = int(math.Round(veille.Joueurs))
		f.Census.LibellePic = "Pic de la veille" // le gabarit le traduit
		f.Census.DatePic = veille.Date.Format("02/01")
		f.Points = jours
	}
	return f, true
}
