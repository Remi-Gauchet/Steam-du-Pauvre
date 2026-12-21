// Le serveur web de Steam du Pauvre.
//
// Ce fichier ne fait que « brancher » les couches entre elles :
//   - il lance les tâches de fond de la couche metier (joueurs, favoris, traductions) ;
//   - il relie chaque adresse (/, /catalogue, /jeu...) à sa page dans la couche web.
//
// Les quatre couches (voir internal/) :
//
//	web      → reçoit les requêtes HTTP et remplit les gabarits HTML
//	metier   → les règles du site (catalogue, joueurs, favoris, traduction)
//	api      → les appels aux API externes (FreeToGame, The Game Census, Fortnite, MyMemory)
//	stockage → les fichiers JSON du dossier donnees/
//
// Chaque couche n'appelle que celles du dessous : web → metier → api / stockage.
//
// Lancement, depuis la racine du dépôt : go run ./cmd/serveur
package main

import (
	"fmt"
	"log"
	"net/http"

	"SteamDuPauvre/internal/metier"
	"SteamDuPauvre/internal/web"
)

func main() {
	// On télécharge la liste des jeux de The Game Census dès le démarrage, en arrière-plan,
	// pour que la première fiche consultée n'ait pas à l'attendre.
	go metier.PrechargerIndexCensus()

	// Nombre de joueurs de chaque jeu : on relit d'abord la sauvegarde sur le disque (instantané),
	// puis on rafraîchit en arrière-plan si elle est trop vieille (voir metier/joueurs.go).
	metier.ChargerSauvegardeJoueurs()
	metier.ChargerFavoris()                // la liste de favoris, relue depuis donnees/favoris.json
	metier.LancerRafraichissementJoueurs() // démarre lui-même en arrière-plan
	metier.LancerTraduction()              // traduit les descriptions en français, en arrière-plan

	mux := http.NewServeMux()
	mux.Handle("/static/", web.Statique())        // style.css et les images, servis tels quels
	mux.HandleFunc("/theme", web.HandleTheme)     // bouton « Mode clair / Mode sombre » (cookie, voir web/vues.go)
	mux.HandleFunc("/langue", web.HandleLangue)   // bouton « EN / FR » (cookie, voir web/vues.go)
	mux.HandleFunc("/catalogue", web.Catalogue)   // recherche, filtres, tri, pagination
	mux.HandleFunc("/jeu", web.Fiche)             // la fiche d'un jeu
	mux.HandleFunc("/favori", web.BasculerFavori) // le cœur de la fiche envoie son formulaire ici (POST)
	mux.HandleFunc("/coeur", web.Coeur)           // le cœur seul, affiché dans une iframe sur la fiche
	mux.HandleFunc("/favoris", web.PageFavoris)   // la page « Voir mes favoris »
	mux.HandleFunc("/a-propos", web.APropos)
	mux.HandleFunc("/faq", web.FAQ)
	mux.HandleFunc("/", web.Accueil) // le "fourre-tout" : renvoie aussi la 404 des adresses inconnues

	fmt.Println("Serveur lancé sur http://localhost:8080  (Ctrl+C pour l'arrêter)")
	// AvecLangue retient ?lang=en dans le cookie pour toutes les pages
	log.Fatal(http.ListenAndServe(":8080", web.AvecLangue(mux)))
}
