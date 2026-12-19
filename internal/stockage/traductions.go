package stockage

// traductions.go : le fichier donnees/traductions.json (morceau anglais -> morceau français).

const fichierTraductions = Dossier + "/traductions.json"

// ChargerTraductions relit les traductions déjà faites.
// Si le fichier n'existe pas encore, l'erreur vérifie os.IsNotExist (normal au premier lancement).
func ChargerTraductions() (map[string]string, error) {
	var lues map[string]string
	err := lireJSON(fichierTraductions, &lues)
	return lues, err
}

// SauvegarderTraductions écrit toutes les traductions dans le fichier.
func SauvegarderTraductions(t map[string]string) error {
	return ecrireJSON(fichierTraductions, t)
}
