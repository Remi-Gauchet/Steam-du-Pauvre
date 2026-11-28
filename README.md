# STEAM du pauvre

Site web qui fait découvrir des **jeux vidéo gratuits** et montre s'ils sont **encore joués**, à partir de trois API publiques.  
Projet en équipe du module *Développement Web & Consommation d'API*.


## Prérequis et lancement

**Prérequis**

- [Go](https://go.dev/dl/), dans la version indiquée par la ligne `go` de `go.mod`.
- Une connexion Internet (les données viennent des API).
- Aucune clé d'API, aucun compte, aucune dépendance : bibliothèque standard de Go uniquement.

**Lancement depuis un clone propre**

```bash
git clone https://github.com/Remi-Gauchet/TD-Dev-Web-API.git
cd TD-Dev-Web-API
go run .
```

Puis ouvrir <http://localhost:8080>. `Ctrl+C` arrête le serveur.


## Routes principales

- `/` — Accueil
- `/catalogue` — Catalogue avec recherche, filtres, tri et pagination
- `/jeu?id=...` — Fiche d'un jeu
- `/a-propos` — Présentation de l'équipe


## API utilisées

Les API utilisées sont publiques et ne nécessitent pas de clé.
Leurs données sont récupérées et traitées en Go.

### FreeToGame
Nous fournit un catalogue de jeux gratuits, exclusivement PC.  
Documentation : <https://www.freetogame.com/api-doc>

| Route | Rôle |
|---|---|
| `https://www.freetogame.com/api/games` | Collection : 416 jeux (comptage du 17/11/2026). |
| `https://www.freetogame.com/api/game?id={id}` | Détail : description, configuration minimale, captures d'écran. |

### The Game Census
Nous fournit des informations détaillées pour les jeux référencés sur Steam.  
Documentation : <https://thegamecensus.com/data>  
limite : 20 requêtes en 10 secondes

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
| `https://api.fortnite.com/ecosystem/v1/metrics/minute/in-client-peak-ccu` | Joueurs connectés au client Fortnite, **toutes plateformes confondues**, par tranche de 10 minutes. |
| `https://api.fortnite.com/ecosystem/v1/metrics/day/in-client-peak-ccu` | Pic de joueurs par jour, sur 7 jours au maximum. |


## Limites connues

- Pas encore de tests automatisés.
- Les statistiques dépendent de la disponibilité et des limites des API externes.
- L'historique Fortnite est limité à 7 jours par l'API d'Epic Games.


### Équipe

- **Rémi** — Backend Go, intégration des API et fonctionnalités du catalogue.
- **Valentin** — Interface HTML/CSS, pages du site et thème clair/sombre.
