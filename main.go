package main

// main.go : le serveur web.
// Son rôle : recevoir les adresses (/, /catalogue, /jeu...), appeler les bonnes fonctions
// (Collection, lireCriteres, filtrer, trier, paginer), puis envoyer le résultat au gabarit HTML.
// Il ne fait AUCUN calcul compliqué lui-même : tout est dans catalogue.go, donnees.go et freetogame.go.

import (
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"
)

// ---------- Petits outils ----------

const messageAPI = "Impossible de récupérer les jeux pour le moment."

// premiers retourne les n premiers jeux selon un tri. On trie une COPIE : la liste reçue ne bouge pas.
func premiers(jeux []Jeu, tri string, n int) []Jeu {
	copie := slices.Clone(jeux)
	trier(copie, tri)
	return copie[:min(n, len(copie))]
}

// jeuxOuErreur retourne les jeux avec leur nombre de joueurs (voir CollectionAvecJoueurs).
// Si FreeToGame ne répond pas, la page d'erreur est déjà envoyée et ok vaut false : la page appelante s'arrête.
func jeuxOuErreur(w http.ResponseWriter, r *http.Request) (jeux []Jeu, avecJoueurs, ok bool) {
	jeux, avecJoueurs, err := CollectionAvecJoueurs()
	if err != nil {
		erreur(w, r, http.StatusBadGateway, messageAPI)
	}
	return jeux, avecJoueurs, err == nil
}

// jeuOuErreur cherche un jeu par son identifiant. S'il est introuvable (404) ou si FreeToGame
// ne répond pas (502), la page d'erreur est déjà envoyée et ok vaut false.
func jeuOuErreur(w http.ResponseWriter, r *http.Request, id int) (Jeu, bool) {
	jeu, trouve, err := JeuParID(id)
	switch {
	case err != nil:
		erreur(w, r, http.StatusBadGateway, messageAPI)
	case !trouve:
		erreur(w, r, http.StatusNotFound, "Ce jeu n'existe pas dans le catalogue.")
	}
	return jeu, err == nil && trouve
}

// ---------- Les pages ----------

// accueil : la page d'entrée. Comme "/" attrape toutes les adresses inconnues,
// c'est ici qu'on renvoie la vraie erreur 404.
func accueil(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erreur(w, r, http.StatusNotFound, "Cette adresse n'existe pas.")
		return
	}
	jeux, avecJoueurs, ok := jeuxOuErreur(w, r)
	if !ok {
		return
	}

	// Les 6 jeux les plus joués : tant que les nombres de joueurs ne sont pas chargés,
	// la liste reste vide et la section est masquée.
	var populaires []Jeu
	if avecJoueurs {
		populaires = premiers(jeux, "joueurs", 6)
	}

	// Le genre le plus fourni : on compte les jeux par genre.
	compte := map[string]int{}
	topGenre := ""
	for _, j := range jeux {
		compte[j.Genre]++
		if compte[j.Genre] > compte[topGenre] {
			topGenre = j.Genre
		}
	}

	listeGenres := distincts(jeux, genres)
	render(w, http.StatusOK, "index.html", pageIndex{
		Base:        base(r, "Accueil", "accueil"),
		TotalGames:  len(jeux),
		TotalGenres: len(listeGenres),
		TopGenre:    topGenre,
		Nouveautes:  premiers(jeux, "date", 6),
		Populaires:  populaires,
		Genres:      listeGenres,
	})
}

// catalogue : recherche + filtres + tri + pagination.
func catalogue(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query() // tout ce qu'il y a après le "?" dans l'adresse

	// 1. On lit et on vérifie ce que le visiteur a demandé.
	c, ok := lireCriteres(q)
	if !ok {
		erreur(w, r, http.StatusBadRequest, "Un des paramètres de recherche est invalide.")
		return
	}

	// 2. On récupère les jeux, avec leur nombre de joueurs (depuis le cache si possible).
	jeux, avecJoueurs, ok := jeuxOuErreur(w, r)
	if !ok {
		return
	}

	// Tri par défaut (quand le visiteur n'a rien choisi) : les plus joués d'abord.
	// Tant que les nombres de joueurs ne sont pas chargés, on garde l'ordre alphabétique.
	if c.Sort == "" {
		c.Sort = "nom"
		if avecJoueurs {
			c.Sort = "joueurs"
		}
	}

	// 3. Le travail de catalogue.go : filtrer, trier, découper en pages.
	liste := filtrer(jeux, c)
	trier(liste, c.Sort)

	// 4. On remplit la "fiche de données" que catalogue.html attend (voir vues.go).
	b := base(r, "Catalogue", "catalogue")
	b.Query = c.Q
	render(w, http.StatusOK, "catalogue.html", pageCatalogue{
		Base:           b,
		Resultat:       paginer(liste, c, q),
		PerPage:        c.PerPage,
		PerPageChoices: []int{10, 20, 30},
		Genre:          c.Genre,
		Platform:       c.Platform,
		Year:           q.Get("year"), // en texte : le champ du formulaire peut rester vide
		Sort:           c.Sort,
		HasPlayers:     avecJoueurs,
		Genres:         distincts(jeux, genres),
		Platforms:      distincts(jeux, plateformes),
	})
}

// fiche : la page d'un seul jeu (/jeu?id=123).
func fiche(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		erreur(w, r, http.StatusBadRequest, "L'identifiant du jeu est invalide.")
		return
	}
	jeu, ok := jeuOuErreur(w, r, id)
	if !ok {
		return
	}

	// La description longue vient d'un 2e appel à FreeToGame. S'il échoue, ce n'est pas grave :
	// on affiche quand même la page (Detail reste nil et le gabarit garde la description courte).
	detail, _ := DetailParID(id) // l'erreur est déjà écrite dans le terminal par le cache (donnees.go)

	page := pageFiche{
		Base:      base(r, jeu.Title, "catalogue"),
		Game:      jeu,
		Detail:    detail,
		EstFavori: estFavori(id),
	}

	// Les joueurs et la courbe. Si le jeu est absent (ou si l'API ne répond pas), on reçoit false :
	// les blocs restent vides et le gabarit les masque simplement, sans erreur.
	// AvecFortnite / AvecCensus ajoutent la source utilisée dans le pied de page.
	// Le bouton du bas mène au magasin du jeu : Epic Games, Steam, ou FreeToGame par défaut.
	if estFortnite(jeu.Title) {
		// Fortnite n'est pas sur Steam : ses joueurs viennent de la Fortnite Data API (fortnite.go).
		page.Game.Platform = plateformesFortnite // remplace "PC (Windows)" de FreeToGame
		page.DonneesCensus, page.AvecFortnite = FortnitePourJeu()
		page.LienBouton, page.LibelleLien = lienEpicFortnite, "Voir sur Epic Games"
	} else {
		// 2e API : The Game Census (Absent = jeu inconnu : le gabarit affiche une petite note).
		page.DonneesCensus, page.AvecCensus = CensusPourJeu(jeu.Title)
		page.LienBouton, page.LibelleLien = jeu.FreeToGameProfileURL, "Voir sur FreeToGame"
		if steamID, surSteam := SteamIDPourJeu(jeu.Title); surSteam {
			page.LienBouton = fmt.Sprintf("https://store.steampowered.com/app/%d", steamID)
			page.LibelleLien = "Voir sur Steam"
		}
	}

	render(w, http.StatusOK, "fiche.html", page)
}

// aPropos : page statique, pas besoin de données.
func aPropos(w http.ResponseWriter, r *http.Request) {
	render(w, http.StatusOK, "apropos.html", base(r, "À propos", "apropos"))
}

// ---------- Démarrage ----------

func main() {
	// On télécharge la liste des jeux de The Game Census dès le démarrage, en arrière-plan,
	// pour que la première fiche consultée n'ait pas à l'attendre.
	go IndexCensus()

	// Nombre de joueurs de chaque jeu : on relit d'abord la sauvegarde sur le disque (instantané),
	// puis on rafraîchit en arrière-plan si elle est trop vieille (voir joueurs.go).
	chargerSauvegardeJoueurs()
	chargerFavoris()                // la liste de favoris, relue depuis donnees/favoris.json
	lancerRafraichissementJoueurs() // démarre lui-même en arrière-plan
	go lancerTraduction()           // traduit les descriptions en français, en arrière-plan (voir traduction.go)

	// Les fichiers du dossier static/ (style.css) sont servis tels quels.
	statique := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	http.HandleFunc("/static/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache") // le navigateur revérifie à chaque fois : pas de vieux CSS
		statique.ServeHTTP(w, r)
	})

	http.HandleFunc("/theme", handleTheme)   // bouton « Mode clair / Mode sombre » (cookie, voir vues.go)
	http.HandleFunc("/langue", handleLangue) // bouton « EN / FR » (cookie, voir vues.go)
	http.HandleFunc("/catalogue", catalogue)
	http.HandleFunc("/jeu", fiche)
	http.HandleFunc("/favori", basculerFavori) // le cœur de la fiche envoie son formulaire ici (POST)
	http.HandleFunc("/favoris", pageFavoris)   // la page « Voir mes favoris »
	http.HandleFunc("/a-propos", aPropos)
	http.HandleFunc("/faq", faq)
	http.HandleFunc("/", accueil) // doit rester en dernier dans la lecture : c'est le "fourre-tout"

	fmt.Println("Serveur lancé sur http://localhost:8080  (Ctrl+C pour l'arrêter)")
	// avecLangue retient ?lang=en dans le cookie pour toutes les pages
	log.Fatal(http.ListenAndServe(":8080", avecLangue(http.DefaultServeMux)))
}
