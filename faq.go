package main

// faq.go : la page « FAQ » (le globe de post-it). Les questions des visiteurs sont écrites ici,
// et Go calcule la position de chaque post-it sur la sphère : le CSS n'a plus qu'à les afficher.

import (
	"math"
	"net/http"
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

// placerSurSphere répartit n points de façon régulière sur une sphère (la « spirale de Fibonacci ») :
// chaque point avance de l'angle d'or en longitude, et descend d'un pas régulier en hauteur.
// On limite la latitude (amplitude) pour que les post-it restent lisibles, loin des pôles.
func placerSurSphere(n int) (lon, lat []float64) {
	const angleOr = 137.508 // degrés
	const amplitude = 0.55  // 1 = jusqu'aux pôles ; 0.55 = environ ±33°
	lon = make([]float64, n)
	lat = make([]float64, n)
	for i := 0; i < n; i++ {
		y := (1 - 2*(float64(i)+0.5)/float64(n)) * amplitude
		lat[i] = math.Round(math.Asin(y)*180/math.Pi*10) / 10
		lon[i] = math.Round(math.Mod(float64(i)*angleOr, 360)*10) / 10
	}
	return lon, lat
}

func faq(w http.ResponseWriter, r *http.Request) {
	lon, lat := placerSurSphere(len(questionsVisiteurs))
	postits := make([]PostIt, len(questionsVisiteurs))
	for i, q := range questionsVisiteurs {
		q.Index, q.Lon, q.Lat = i, lon[i], lat[i]
		postits[i] = q
	}
	render(w, http.StatusOK, "faq.html", pageFAQ{
		Base:    Base{Titre: "FAQ", Nav: "faq", Theme: themeDe(r), Langue: langueDe(r)},
		PostIts: postits,
	})
}
