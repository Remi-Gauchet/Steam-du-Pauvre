package web

// faq.go : la page « FAQ » (le globe de post-it). Les questions des visiteurs sont écrites ici,
// et Go calcule la position de chaque post-it sur la sphère : le CSS n'a plus qu'à les afficher.

import (
	"math"
	"net/http"
	"slices"
)

// PostIt : une question de visiteur, et sa place sur le globe.
type PostIt struct {
	Index    int
	Question string
	Reponse  string
	Lon, Lat float64 // les deux angles (en degrés) envoyés au CSS : --lon et --lat
}

type pageFAQ struct {
	Base
	PostIts []PostIt
}

// questionsVisiteurs : à compléter avec Valentin.
var questionsVisiteurs = []PostIt{
	{Question: "Quelles plateformes sont disponibles pour ces jeux ?",
		Reponse: "Notre site se concentre sur le PC et le navigateur."},
	{Question: "Où trouver les prix de ces jeux ?",
		Reponse: "Nulle part. Tous les jeux listés sont gratuits !"},
	{Question: "Mon jeu préféré n'apparaît pas dans la liste des plus joués !",
		Reponse: "Tous les jeux référencés ne communiquent pas leurs statistiques aussi librement. Nous nous efforçons d'en récupérer un maximum."},
	{Question: "Pourquoi y a-t-il si peu de jeux référencés ?",
		Reponse: "Pour l'instant, notre catalogue de jeux s'appuie sur le site FreeToGame."},
	{Question: "Pourquoi le jeu que j'ai choisi n'a-t-il pas de graphique ?",
		Reponse: "Tous les jeux référencés ne communiquent pas forcément leurs statistiques."},
}

// postIts : les questions, chacune déjà placée sur le globe.
// Calculé une seule fois au démarrage : les questions ne changent pas.
var postIts = placerSurSphere(questionsVisiteurs)

// placerSurSphere répartit les post-it de façon régulière sur une sphère (la « spirale de Fibonacci ») :
// chaque post-it avance de l'angle d'or en longitude, et descend d'un pas régulier en hauteur.
// On limite la latitude (amplitude) pour que les post-it restent lisibles, loin des pôles.
func placerSurSphere(questions []PostIt) []PostIt {
	const angleOr = 137.508                                             // degrés
	const amplitude = 0.55                                              // 1 = jusqu'aux pôles ; 0.55 = environ ±33°
	arrondi := func(x float64) float64 { return math.Round(x*10) / 10 } // un chiffre après la virgule
	places := slices.Clone(questions)
	for i := range places {
		y := (1 - 2*(float64(i)+0.5)/float64(len(places))) * amplitude
		places[i].Index = i
		places[i].Lat = arrondi(math.Asin(y) * 180 / math.Pi)
		places[i].Lon = arrondi(math.Mod(float64(i)*angleOr, 360))
	}
	return places
}

// FAQ : GET /faq.
func FAQ(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, "faq.html", pageFAQ{Base: base(r, "FAQ", "faq"), PostIts: postIts})
}
