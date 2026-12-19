# STEAM du pauvre

Site web qui fait découvrir des **jeux vidéo gratuits** et montre s'ils sont encore joués, à partir de trois API publiques.  


## Prérequis et lancement

**Prérequis**

- [Go](https://go.dev/dl/), dans la version indiquée par la ligne `go` de `go.mod`.
- Une connexion Internet (les données viennent des API).
- Aucune clé d'API, aucun compte, aucune dépendance : bibliothèque standard de Go uniquement.

**Lancement depuis un clone propre**

```bash
git clone https://github.com/Remi-Gauchet/Steam-du-Pauvre.git
cd Steam-du-Pauvre
go run ./cmd/serveur
```

La commande se lance depuis la **racine du dépôt** : le serveur y lit les dossiers `templates/`, `static/` et `donnees/`.

Puis ouvrir <http://localhost:8080>. `Ctrl+C` arrête le serveur.


## Architecture

Le code Go est rangé en **quatre couches**. Chaque couche n'appelle que celles du dessous :

```
cmd/serveur/main.go   démarrage du serveur et liste des routes
internal/
  web/        reçoit les requêtes HTTP, remplit les gabarits HTML (pages, langue, cookies, graphiques SVG)
     ↓
  metier/     les règles du site : recherche, filtres, tri, pagination, joueurs, favoris, traduction
     ↓                ↓
  api/        stockage/
  appels aux API      lecture et écriture des fichiers JSON de donnees/
  externes
templates/    gabarits HTML
static/       CSS et images
```

- `web` n'importe que `metier` : il ne parle jamais directement à une API ni à un fichier.
- `metier` ne connaît ni le HTML ni les requêtes HTTP.
- `api` et `stockage` ne prennent aucune décision : ils récupèrent ou enregistrent des données.


## Routes principales

- `/` — Accueil
- `/catalogue` — Catalogue avec recherche, filtres, tri et pagination
- `/jeu?id=...` — Fiche d'un jeu
- `/favoris` — Liste des favoris (le cœur d'une fiche envoie `POST /favori`)
- `/faq` — Questions fréquentes
- `/a-propos` — Présentation de l'équipe


## API utilisées

Les API utilisées sont publiques et ne nécessitent pas de clé.
Leurs données sont récupérées et traitées en Go.

### FreeToGame
Nous fournit un catalogue de jeux gratuits, exclusivement PC.  
Documentation : <https://www.freetogame.com/api-doc>

| Route | Rôle |
|---|---|
| `https://www.freetogame.com/api/games` | Catalogue de jeux gratuits |
| `https://www.freetogame.com/api/game?id={id}` | Description, configuration minimale, image |

### The Game Census
Nous fournit des informations détaillées pour les jeux référencés sur Steam.  
Documentation : <https://thegamecensus.com/data>  
limite : 20 requêtes toutes les 10 secondes

| Route | Rôle |
|---|---|
| `https://thegamecensus.com/data/games-index.csv` | Liste des jeux, pour retrouver l'identifiant Steam à partir du titre FreeToGame. |
| `https://thegamecensus.com/v1/game/{app_id}` | Joueurs au dernier relevé et pic sur 30 jours. |
| `https://thegamecensus.com/v1/ccu/{app_id}` | Joueurs par jour (moyenne), pour la courbe. |

### Fortnite Data API
Nous fournit des informations pour Fortnite exclusivement.  
Documentation : <https://dev.epicgames.com/documentation/fortnite/using-fortnite-data-api-in-fortnite>

| Route | Rôle |
|---|---|
| `https://api.fortnite.com/ecosystem/v1/metrics/minute/in-client-peak-ccu` | Joueurs connectés au client Fortnite, **toutes plateformes confondues** |
| `https://api.fortnite.com/ecosystem/v1/metrics/day/in-client-peak-ccu` | Pic de joueurs par jour, sur 7 jours au maximum. |


### MyMemory (traduction des descriptions en français)
Traduit les descriptions des jeux (anglais -> français). Aucune clé n'est nécessaire.  
Documentation : <https://mymemory.translated.net/doc/spec.php>

| Route | Rôle |
|---|---|
| `https://api.mymemory.translated.net/get?q=...&langpair=en\|fr` | Traduit un morceau de texte (500 octets au maximum). |

Les traductions sont gardées dans `donnees/traductions.json` (ignoré par Git). Limite : environ 5000 caractères par jour,
environ 50000 si on définit la variable d'environnement `MYMEMORY_EMAIL` (adresse du groupe, jamais écrite dans le code).
Quand la limite est atteinte, le site affiche la description d'origine en anglais.

### Langue du site
Le site existe en français et en anglais : bouton EN/FR en haut à droite, ou `?lang=en` dans l'adresse (le choix est gardé dans un cookie).
Les textes sont dans les gabarits (français) et dans la table `anglais` de `internal/web/langue.go`.

## Limites connues

- Pas encore de tests automatisés.
- Les descriptions traduites dépendent de la limite journalière de MyMemory ; une description non traduite reste en anglais.
- Les statistiques dépendent de la disponibilité et des limites des API externes.
- L'historique Fortnite est limité à 7 jours par l'API d'Epic Games.


### Équipe

- **Rémi** : Backend Go. Intégration des API et fonctionnalités du catalogue.
- **Valentin** : FrontEnd. Interface HTML/CSS, pages du site et thème clair/sombre.
