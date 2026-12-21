package web

// erreurs.go : TOUTES les erreurs que le visiteur peut voir, au même endroit.
//
// Le principe :
//  1. chaque problème a un nom (une « erreur sentinelle ») : ErrIDInvalide, metier.ErrJeuIntrouvable... ;
//  2. une page qui rencontre un problème appelle simplement afficherErreur(w, r, err) ;
//  3. la table « reponses » ci-dessous choisit le code HTTP et le message affiché sur la page « GAME OVER ».
//
// Pour ajouter une erreur : déclarer son nom ici (ou dans metier), puis ajouter sa ligne dans reponses.

import (
	"errors"
	"log"
	"net/http"

	"SteamDuPauvre/internal/metier"
)

// Les erreurs propres à la couche web : la requête du visiteur est invalide.
// (Les erreurs de la couche metier, comme metier.ErrJeuIntrouvable, sont déclarées dans metier/catalogue.go.)
var (
	ErrPageInconnue       = errors.New("adresse inconnue")
	ErrRechercheInvalide  = errors.New("paramètre de recherche invalide")
	ErrIDInvalide         = errors.New("identifiant de jeu invalide")
	ErrMethodeInterdite   = errors.New("méthode HTTP interdite") // ex : GET sur /favori, qui n'accepte que POST
	ErrFormulaireInvalide = errors.New("formulaire illisible")
	ErrFavoriInvalide     = errors.New("demande de favori invalide")
	ErrThemeInvalide      = errors.New("thème invalide")
	ErrLangueInvalide     = errors.New("langue invalide")
)

// reponses : pour chaque erreur, le code HTTP et le message montré au visiteur.
// Les messages sont en français : le gabarit erreur.html les traduit (voir la table anglais de langue.go).
// C'est une liste (et pas une map) : on la parcourt toujours dans le même ordre.
var reponses = []struct {
	err     error
	code    int
	message string
}{
	// 400 : la demande du visiteur est mal formée
	{ErrRechercheInvalide, http.StatusBadRequest, "Un des paramètres de recherche est invalide."},
	{ErrIDInvalide, http.StatusBadRequest, "L'identifiant du jeu est invalide."},
	{ErrFormulaireInvalide, http.StatusBadRequest, "Le formulaire est invalide."},
	{ErrFavoriInvalide, http.StatusBadRequest, "La demande de favori est invalide."},
	{ErrThemeInvalide, http.StatusBadRequest, "Thème invalide."},
	{ErrLangueInvalide, http.StatusBadRequest, "Langue invalide."},
	// 404 : ce qu'il demande n'existe pas
	{ErrPageInconnue, http.StatusNotFound, "Cette adresse n'existe pas."},
	{metier.ErrJeuIntrouvable, http.StatusNotFound, "Ce jeu n'existe pas dans le catalogue."},
	// 405 : bonne adresse, mauvaise méthode
	{ErrMethodeInterdite, http.StatusMethodNotAllowed, "Cette adresse sert uniquement au bouton cœur."},
	// 500 : un problème chez nous
	{metier.ErrFavoriNonEnregistre, http.StatusInternalServerError, "Impossible d'enregistrer le favori."},
	// 502 : l'API externe ne répond pas
	{metier.ErrCatalogueIndisponible, http.StatusBadGateway, "Impossible de récupérer les jeux pour le moment."},
}

// reponsePour retrouve le code et le message d'une erreur.
// errors.Is reconnaît aussi une erreur « enveloppée » (ex : fmt.Errorf("%w : ...", metier.ErrFavoriNonEnregistre)).
// Une erreur absente de la table est un oubli : on répond 500, avec un message prudent.
func reponsePour(err error) (code int, message string) {
	for _, r := range reponses {
		if errors.Is(err, r.err) {
			return r.code, r.message
		}
	}
	return http.StatusInternalServerError, "Une erreur inattendue est survenue."
}

// afficherErreur affiche la page « GAME OVER » qui correspond à l'erreur.
// Les erreurs 500 sont écrites dans le terminal (les 502 le sont déjà par le cache de la couche api).
func afficherErreur(w http.ResponseWriter, r *http.Request, err error) {
	code, message := reponsePour(err)
	if code == http.StatusInternalServerError {
		log.Println(r.Method, r.URL.Path, ":", err)
	}
	render(w, r, code, "erreur.html", pageErreur{Base: base(r, "Erreur", ""), Code: code, Message: message})
}
