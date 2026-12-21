package web

// langue.go : le site en français ET en anglais (bonus B8 du sujet : ?lang=en).
//
// Comment ça marche (sans JavaScript, comme le thème clair/sombre) :
//   - le choix est gardé dans un cookie "lang" posé par Go (route /langue), ou par ?lang=en dans l'adresse
//     (voir langueDe et AvecLangue dans vues.go, à côté du thème qui marche pareil) ;
//   - les textes du site sont écrits en FRANÇAIS dans les gabarits : {{t "Catalogue"}} ;
//   - en anglais, t cherche le texte français dans la table "anglais" ci-dessous.
//     Si le texte n'y est pas, on affiche le français : la page ne casse jamais.
//
// Pour ajouter un texte : l'écrire dans le gabarit avec {{t "..."}}, puis ajouter la ligne
// "texte français": "English text" dans la table "anglais".

import (
	"strings"

	"SteamDuPauvre/internal/metier"
)

// t traduit un texte du site (écrit en français) dans la langue demandée.
func t(lang, texte string) string {
	if lang != "en" {
		return texte
	}
	return traduitOuTel(anglais, texte)
}

// traduitOuTel cherche un texte dans une table de traduction ; s'il n'y est pas, on le garde tel quel.
func traduitOuTel(table map[string]string, texte string) string {
	if tr, ok := table[texte]; ok {
		return tr
	}
	return texte
}

// descriptionTraduite : ce que le gabarit affiche. En anglais : le texte tel quel.
// En français : la traduction si on l'a, sinon l'original anglais en attendant (voir metier/traduction.go).
// *attente passe à true si une traduction est en cours (voir render dans vues.go).
func descriptionTraduite(lang, texte string, prioritaire bool, attente *bool) string {
	if lang != "fr" {
		return texte
	}
	fr, _, enCours := metier.TraduireDescription(texte, prioritaire)
	if enCours {
		*attente = true
	}
	return fr
}

// noteDescription : la petite phrase sous la description (vide en anglais).
func noteDescription(lang, texte string) string {
	if lang != "fr" || strings.TrimSpace(texte) == "" {
		return ""
	}
	if _, ok, _ := metier.TraduireDescription(texte, true); ok {
		return "Description traduite automatiquement (MyMemory)."
	}
	return "Traduction en cours ou indisponible : description d'origine en anglais. Recharge la page dans un instant."
}

// genresFr : nom d'un genre FreeToGame (en anglais) -> affichage en français.
// Seul l'AFFICHAGE change : l'adresse et le filtre gardent la valeur d'origine (?genre=Shooter).
var genresFr = map[string]string{
	"Shooter": "Jeu de tir", "Strategy": "Stratégie", "Racing": "Course", "Sports": "Sport",
	"Sandbox": "Bac à sable", "Open World": "Monde ouvert", "Survival": "Survie",
	"Turn-Based": "Tour par tour", "First Person": "Vue subjective", "Third-Person": "Vue à la 3e personne",
	"Top-Down": "Vue de dessus", "Tank": "Chars", "Space": "Espace", "Sailing": "Navigation",
	"Side Scroller": "Défilement latéral", "Superhero": "Super-héros", "Permadeath": "Mort définitive",
	"Card Game": "Jeu de cartes", "Sci-Fi": "Science-fiction", "Fighting": "Combat",
	"Military": "Militaire", "Martial Arts": "Arts martiaux", "Flight": "Vol", "Low-Spec": "Petite config",
	"Horror": "Horreur", "Fantasy": "Fantastique", "Social": "Social", "Zombie": "Zombie", "Pixel": "Pixel",
	"Voxel": "Voxel", "Anime": "Anime", "Action": "Action", "Action RPG": "Action RPG", "Tower Defense": "Tower defense",
	"Battle Royale": "Battle royale", "Moba": "MOBA",
}

// tg : nom d'un genre pour l'affichage (en français seulement : en anglais on garde l'original).
func tg(lang, genre string) string {
	if lang != "fr" {
		return genre
	}
	return traduitOuTel(genresFr, genre)
}

// tp : plateformes ("PC (Windows)", "Web Browser", ou les deux séparées par une virgule).
func tp(lang, plateforme string) string {
	if lang != "fr" {
		return plateforme
	}
	return strings.ReplaceAll(plateforme, "Web Browser", "Navigateur web")
}

// anglais : texte français -> texte anglais.
var anglais = map[string]string{
	// --- haut et bas de page ---
	"Retour à l'accueil":  "Back to home",
	"Menu principal":      "Main menu",
	"Accueil":             "Home",
	"Catalogue":           "Catalogue",
	"À propos":            "About",
	"FAQ":                 "FAQ",
	"Chercher un jeu…":    "Search a game…",
	"Rechercher un jeu":   "Search for a game",
	"Lancer la recherche": "Run search",
	"Mode clair":          "Light mode",
	"Mode sombre":         "Dark mode",
	"Voir mes favoris":    "My favourites",
	"Données :":           "Data:",
	"et":                  "and",
	"licence CC BY 4.0":   "CC BY 4.0 licence",
	"Descriptions traduites automatiquement avec": "Descriptions automatically translated with",

	// --- accueil ---
	"Quel jeu gratuit va manger ta soirée ?":                                                              "Which free game will eat your evening?",
	"Tous les jeux gratuits sur PC au même endroit : cherche, filtre et trouve le jeu qui te correspond.": "All the free PC games in one place: search, filter and find the game that suits you.",
	"Voir le catalogue":           "See the catalogue",
	"Chiffre clé":                 "Key figure",
	"catalogue FreeToGame":        "FreeToGame catalogue",
	"Quel est ton style de jeu ?": "What is your play style?",
	"jeu":                         "game", "jeux": "games",
	"Nombre de jeux par genre":                      "Number of games per genre",
	"Clique sur un bâton pour filtrer le catalogue": "Click a bar to filter the catalogue",
	"Jeux référencés":                               "Games listed",
	"Dernières sorties":                             "Latest releases",
	"Les plus joués":                                "Most played",

	// --- catalogue ---
	"Titre ou description": "Title or description",
	"ex : counter":         "e.g. counter",
	"Genre":                "Genre",
	"Tous":                 "All",
	"Plateforme":           "Platform",
	"Toutes":               "All",
	"Sorti après (année)":  "Released after (year)",
	"ex : 2020":            "e.g. 2020",
	"Trier par":            "Sort by",
	"Plus joués":           "Most played",
	"Nom (A-Z)":            "Name (A-Z)",
	"Plus récents":         "Newest",
	"Plus anciens":         "Oldest",
	"Par page":             "Per page",
	"Chercher":             "Search",
	"Reset":                "Reset",
	"jeu(x) trouvé(s)":     "game(s) found",
	"Page":                 "Page",
	"Pagination":           "Pagination",
	"« Précédent":          "« Previous",
	"Suivant »":            "Next »",
	"Aucun jeu trouvé":     "No game found",
	"Essaie un autre début de titre, ou retire un filtre.": "Try another beginning of a title, or remove a filter.",
	"Tout afficher": "Show everything",

	// --- carte d'un jeu ---
	"Image du jeu": "Game image",
	"en ligne":     "online",
	"Sortie :":     "Released:",

	// --- fiche d'un jeu ---
	"Fiche du jeu":                  "Game sheet",
	"Éditeur":                       "Publisher",
	"Développeur":                   "Developer",
	"Sortie":                        "Release",
	"Joueurs en ligne":              "Players online",
	"au dernier relevé":             "at the last reading",
	"Pic sur 30 jours":              "30-day peak",
	"Pic de la veille":              "Yesterday's peak",
	"Toutes plateformes confondues": "All platforms combined",
	"Voir sur Epic Games":           "See on Epic Games",
	"Voir sur Steam":                "See on Steam",
	"Voir sur FreeToGame":           "See on FreeToGame",
	"À propos du jeu":               "About the game",
	"Joueurs quotidiens (moyenne)":  "Daily players (average)",
	"Pic de joueurs par jour":       "Peak players per day",
	"Jour le plus joué":             "Busiest day",
	"Jour le moins joué":            "Quietest day",
	"avec":                          "with",
	"joueurs":                       "players",
	"Retirer des favoris":           "Remove from favourites",
	"Ajouter aux favoris":           "Add to favourites",
	"Retirer":                       "Remove",
	"Ajouter":                       "Add",
	"des favoris":                   "from favourites",
	"aux favoris":                   "to favourites",
	"Pas de statistiques de joueurs pour ce jeu : il n'est pas référencé sur Steam (The Game Census).": "No player statistics for this game: it is not listed on Steam (The Game Census).",

	// --- courbe des joueurs ---
	"Nombre moyen de joueurs par jour": "Average number of players per day",
	"janv.":                            "Jan", "févr.": "Feb", "mars": "Mar", "avr.": "Apr", "mai": "May", "juin": "Jun",
	"juil.": "Jul", "août": "Aug", "sept.": "Sep", "oct.": "Oct", "nov.": "Nov", "déc.": "Dec",

	// --- favoris ---
	"Favori":      "Favourite",
	"Favoris":     "Favourites",
	"Mes favoris": "My favourites",
	"Cette liste est commune à tous les visiteurs du site.":             "This list is shared by all the visitors of the site.",
	"Aucun favori pour le moment":                                       "No favourites yet",
	"Ouvre la fiche d'un jeu et clique sur le cœur pour l'ajouter ici.": "Open a game's page and click the heart to add it here.",

	// --- FAQ ---
	"Les questions que vous nous posez le plus. Le globe tourne tout seul : survolez-le pour l'arrêter, et cliquez sur un post-it pour lire la réponse.": "The questions you ask us the most. The globe spins by itself: hover over it to stop it, and click a sticky note to read the answer.",
	"Questions fréquentes": "Frequently asked questions",
	"Fermer":               "Close",
	"Quelles plateformes sont disponibles pour ces jeux ?":          "Which platforms are available for these games?",
	"Notre site se concentre sur le PC et le navigateur.":           "Our site focuses on PC and browser games.",
	"Où trouver les prix de ces jeux ?":                             "Where can I find the prices of these games?",
	"Nulle part. Tous les jeux listés sont gratuits !":              "Nowhere. All the listed games are free!",
	"Mon jeu préféré n'apparaît pas dans la liste des plus joués !": "My favourite game is not in the most played list!",
	"Tous les jeux référencés ne communiquent pas leurs statistiques aussi librement. Nous nous efforçons d'en récupérer un maximum.": "Not every listed game shares its statistics so freely. We do our best to collect as many as we can.",
	"Pourquoi y a-t-il si peu de jeux référencés ?":                              "Why are so few games listed?",
	"Pour l'instant, notre catalogue de jeux s'appuie sur le site FreeToGame.":   "For now, our game catalogue relies on the FreeToGame website.",
	"Pourquoi le jeu que j'ai choisi n'a-t-il pas de graphique ?":                "Why does the game I picked have no chart?",
	"Tous les jeux référencés ne communiquent pas forcément leurs statistiques.": "Not every listed game necessarily shares its statistics.",

	// --- erreurs ---
	"Erreur":                      "Error",
	"Thème invalide.":             "Invalid theme.",
	"Langue invalide.":            "Invalid language.",
	"Cette adresse n'existe pas.": "This address does not exist.",
	"Impossible de récupérer les jeux pour le moment.": "Unable to retrieve the games right now.",
	"Un des paramètres de recherche est invalide.":     "One of the search parameters is invalid.",
	"L'identifiant du jeu est invalide.":               "The game identifier is invalid.",
	"Ce jeu n'existe pas dans le catalogue.":           "This game is not in the catalogue.",
	"Cette adresse sert uniquement au bouton cœur.":    "This address is only used by the heart button.",
	"Le formulaire est invalide.":                      "The form is invalid.",
	"La demande de favori est invalide.":               "The favourite request is invalid.",
	"Impossible d'enregistrer le favori.":              "Unable to save the favourite.",
	"Une erreur inattendue est survenue.":              "An unexpected error occurred.",
}
