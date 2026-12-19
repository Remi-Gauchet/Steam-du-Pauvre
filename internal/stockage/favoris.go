package stockage

// favoris.go : le fichier donnees/favoris.json (une liste d'identifiants FreeToGame, ex : [12, 57, 340]).

// FichierFavoris : le chemin du fichier (affiché dans le terminal au démarrage).
const FichierFavoris = Dossier + "/favoris.json"

// ChargerFavoris relit la liste. Une erreur veut souvent dire « pas encore de fichier » :
// c'est normal au tout premier lancement.
func ChargerFavoris() ([]int, error) {
	var ids []int
	err := lireJSON(FichierFavoris, &ids)
	return ids, err
}

// SauvegarderFavoris écrit la liste dans le fichier.
func SauvegarderFavoris(ids []int) error {
	return ecrireJSON(FichierFavoris, ids)
}
