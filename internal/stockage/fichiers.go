// Package stockage lit et écrit les fichiers JSON du dossier donnees/ (favoris, joueurs, traductions).
//
// Il ne garde rien en mémoire et ne prend aucune décision : il sait seulement lire un fichier
// et l'écrire sans jamais le laisser à moitié écrit. C'est la couche metier qui décide QUOI sauvegarder.
package stockage

// fichiers.go : les deux outils communs, lireJSON et ecrireJSON.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Dossier : le dossier des données du serveur (ignoré par Git, voir .gitignore).
const Dossier = "donnees"

var fichiersMu sync.Mutex // une seule écriture de fichier à la fois

// lireJSON relit un fichier JSON dans dest.
func lireJSON(chemin string, dest any) error {
	data, err := os.ReadFile(chemin)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// ecrireJSON écrit v dans un fichier. On écrit d'abord un fichier temporaire, puis on le renomme :
// si le serveur s'arrête au mauvais moment, l'ancien fichier n'est jamais à moitié écrit.
func ecrireJSON(chemin string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fichiersMu.Lock()
	defer fichiersMu.Unlock()
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		return err
	}
	tmp := chemin + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, chemin)
}
