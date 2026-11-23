package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func catalogue(w http.ResponseWriter, r *http.Request) {
	jeux, err := Collection()
	if err != nil {
		http.Error(w, "Impossible de récupérer les jeux", http.StatusInternalServerError)
		return
	}

	data := struct {
		Titre string
		Query string
		Page  string
		Games []Jeu
	}{
		Titre: "Catalogue",
		Query: "",
		Page:  "catalogue",
		Games: jeux,
	}

	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/catalogue.html",
		"templates/carte.html",
	)
	if err != nil {
		fmt.Println("Erreur de chargement des templates :", err)
		http.Error(w, "Erreur de chargement des templates", http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "catalogue.html", data)
	if err != nil {
		fmt.Println("Erreur d'affichage du template :", err)
		return
	}
}

func main() {
	http.HandleFunc("/catalogue", catalogue)

	fmt.Println("Serveur lancé sur http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Erreur serveur :", err)
	}
}
