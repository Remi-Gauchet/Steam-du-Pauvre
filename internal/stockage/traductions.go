package stockage

// traductions.go : le fichier donnees/traductions.json (morceau anglais -> morceau français)
// et le fichier donnees/quota.json (heure avant laquelle on ne doit plus appeler MyMemory).

import "time"

const (
	fichierTraductions         = Dossier + "/traductions.json"
	fichierTraductionsAmorcage = "cache/traductions.json" // copie versionnée, partagée par GitHub
	fichierQuota               = Dossier + "/quota.json"
)

// ChargerTraductions relit les traductions déjà faites.
// Si le fichier n'existe pas encore, l'erreur vérifie os.IsNotExist (normal au premier lancement).
func ChargerTraductions() (map[string]string, error) {
	var lues map[string]string
	err := lireJSON(fichierTraductions, &lues)
	return lues, err
}

// ChargerTraductionsAmorcage relit la copie versionnée (cache/), présente dès le clone.
// Le serveur ne l'écrit jamais : on la met à jour en y copiant donnees/traductions.json à la main.
func ChargerTraductionsAmorcage() (map[string]string, error) {
	var lues map[string]string
	err := lireJSON(fichierTraductionsAmorcage, &lues)
	return lues, err
}

// SauvegarderTraductions écrit toutes les traductions dans le fichier.
func SauvegarderTraductions(t map[string]string) error {
	return ecrireJSON(fichierTraductions, t)
}

// ChargerBlocage relit l'heure de fin de pause. Même règle : os.IsNotExist si le fichier n'existe pas.
func ChargerBlocage() (time.Time, error) {
	var fin time.Time
	err := lireJSON(fichierQuota, &fin)
	return fin, err
}

// SauvegarderBlocage note l'heure de fin de pause.
func SauvegarderBlocage(fin time.Time) error {
	return ecrireJSON(fichierQuota, fin)
}
