package metier

// fiche.go : les règles de la fiche d'un jeu.
// D'où viennent ses joueurs (The Game Census ou Fortnite Data API) et vers quel magasin mène le bouton du bas.

import (
	"cmp"
	"fmt"

	"SteamDuPauvre/internal/api"
)

const (
	// Page dédiée de Fortnite sur l'Epic Games Store (bouton du bas de la fiche).
	lienEpicFortnite = "https://store.epicgames.com/fr/p/fortnite"

	// FreeToGame ne connaît que PC et navigateur : on affiche les plateformes réelles de Fortnite.
	// Le mobile varie selon les régions : en cas de doute, vérifier la liste sur la page Epic Games.
	plateformesFortnite = "PC, PlayStation, Xbox, Nintendo Switch, mobile"
)

// InfosFiche : tout ce que la fiche d'un jeu affiche en plus du jeu lui-même.
type InfosFiche struct {
	Jeu           Jeu           // le jeu, avec les plateformes corrigées pour Fortnite
	Description   string        // la description longue, ou la courte si FreeToGame ne répond pas
	Frequentation Frequentation // joueurs et historique (vide si aucune API n'a répondu, sauf Absent)
	Lien, Libelle string        // le bouton du bas : Epic Games, Steam, ou FreeToGame par défaut

	// L'API qui a fourni les joueurs (ajoutée dans le pied de page). Les deux sont false si on n'a rien à afficher.
	AvecCensus, AvecFortnite bool
}

// PreparerFiche rassemble la description, les joueurs et le lien magasin d'un jeu.
// Si une API ne répond pas, la fiche reste utilisable : les blocs joueurs sont simplement vides.
func PreparerFiche(jeu Jeu) InfosFiche {
	// La description longue vient d'un 2e appel à FreeToGame. S'il échoue, l'erreur est déjà écrite
	// dans le terminal par le cache (api/memoire.go) : on garde la description courte.
	description, _ := api.Description(jeu.ID)
	infos := InfosFiche{Jeu: jeu, Description: cmp.Or(description, jeu.ShortDescription)}

	if api.EstFortnite(jeu.Title) {
		// Fortnite n'est pas sur Steam : ses joueurs viennent de la Fortnite Data API.
		infos.Jeu.Platform = plateformesFortnite // remplace "PC (Windows)" de FreeToGame
		infos.Frequentation, infos.AvecFortnite = api.FortnitePourJeu()
		infos.Lien, infos.Libelle = lienEpicFortnite, "Voir sur Epic Games"
		return infos
	}

	// 2e API : The Game Census (Absent = jeu inconnu : le gabarit affiche une petite note).
	infos.Frequentation, infos.AvecCensus = api.CensusPourJeu(jeu.Title)
	infos.Lien, infos.Libelle = jeu.FreeToGameProfileURL, "Voir sur FreeToGame"
	if steamID, surSteam := api.SteamIDPourJeu(jeu.Title); surSteam {
		infos.Lien = fmt.Sprintf("https://store.steampowered.com/app/%d", steamID)
		infos.Libelle = "Voir sur Steam"
	}
	return infos
}
