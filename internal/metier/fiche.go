package metier

// fiche.go : les règles de la fiche d'un jeu.
// D'où viennent ses joueurs (The Game Census ou Fortnite Data API) et vers quel magasin mène le bouton du bas.

import (
	"fmt"

	"SteamDuPauvre/internal/api"
)

const (
	// Page dédiée de Fortnite sur l'Epic Games Store (bouton du bas de la fiche).
	lienEpicFortnite = "https://store.epicgames.com/fr/p/fortnite"

	// FreeToGame ne connaît que PC et navigateur : on affiche les plateformes réelles de Fortnite.
	// Je ne peux pas vérifier la liste actuelle (le mobile varie selon les régions) : à contrôler sur la page Epic Games.
	plateformesFortnite = "PC, PlayStation, Xbox, Nintendo Switch, mobile"
)

// Source : l'API qui a fourni les joueurs d'une fiche (ajoutée dans le pied de page).
type Source int

const (
	SourceAucune   Source = iota // rien à afficher (API en panne, jeu absent...)
	SourceCensus                 // The Game Census
	SourceFortnite               // Fortnite Data API d'Epic Games
)

// InfosFiche : tout ce que la fiche d'un jeu affiche en plus du jeu lui-même.
type InfosFiche struct {
	Jeu           Jeu           // le jeu, avec les plateformes corrigées pour Fortnite
	Frequentation Frequentation // joueurs et historique (vide si Source == SourceAucune, sauf Absent)
	Source        Source
	Lien, Libelle string // le bouton du bas : Epic Games, Steam, ou FreeToGame par défaut
}

// PreparerFiche rassemble les joueurs et le lien magasin d'un jeu.
// Si une API ne répond pas, la fiche reste utilisable : les blocs joueurs sont simplement vides.
func PreparerFiche(jeu Jeu) InfosFiche {
	infos := InfosFiche{Jeu: jeu}

	if api.EstFortnite(jeu.Title) {
		// Fortnite n'est pas sur Steam : ses joueurs viennent de la Fortnite Data API.
		infos.Jeu.Platform = plateformesFortnite // remplace "PC (Windows)" de FreeToGame
		f, ok := api.FortnitePourJeu()
		infos.Frequentation = f
		if ok {
			infos.Source = SourceFortnite
		}
		infos.Lien, infos.Libelle = lienEpicFortnite, "Voir sur Epic Games"
		return infos
	}

	// 2e API : The Game Census (Absent = jeu inconnu : le gabarit affiche une petite note).
	f, ok := api.CensusPourJeu(jeu.Title)
	infos.Frequentation = f
	if ok {
		infos.Source = SourceCensus
	}
	infos.Lien, infos.Libelle = jeu.FreeToGameProfileURL, "Voir sur FreeToGame"
	if steamID, surSteam := api.SteamIDPourJeu(jeu.Title); surSteam {
		infos.Lien = fmt.Sprintf("https://store.steampowered.com/app/%d", steamID)
		infos.Libelle = "Voir sur Steam"
	}
	return infos
}
