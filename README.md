# STEAM du pauvre

## Présentation

Projet réalisé en première année de bachelor informatique à Paris Ynov, dans le cadre du projet Datadex et du module Dev Web & Conso API. <br>
Le site fait découvrir des **jeux vidéo gratuits** et montre s'ils sont encore joués. Les données sont tirées de 3 API publiques, puis traduites à l'aide d'une 4ème. <br>
Ce projet est écrit en Go, HTML et CSS, sans JavaScript.

**Fonctionnalités**

- Recherche d'un jeu par son titre, ou sa description
- Filtres cumulables par genre, année de sortie, ou plateforme
- Tri en fonction des jeux les plus joués, ou en fonction de l'année de sortie (plus anciens/récents)
- Pagination en choisissant le nombre de jeux affichés par page
- Favoris enregistrés dans un fichier côté serveur
  
**Bonus**
- courbe de fréquentation des jeux Steam
- histogramme interactif des catégories
- site proposé en français et en anglais
- thème clair/sombre
- FAQ disposée en globe 3D

## Aperçu : amalgame de 3 captures
![Présentation](captures.png)

## Installation et lancement

**Prérequis** : Go (version 1.27.1) et une connexion internet. Aucune clé d'API nécessaire.

```bash
git clone https://github.com/Remi-Gauchet/Steam-du-Pauvre.git
cd Steam-du-Pauvre
go run ./cmd/serveur
```

Ouvrir ensuite <http://localhost:8080>. `Ctrl+C` arrête le serveur.

## Routes

| Route | Description |
|---|---|
| `/` | Accueil |
| `/catalogue` | Liste des jeux : recherche, filtres, tri et pagination |
| `/jeu?id=...` | Détails d'un jeu |
| `/favoris` | Liste des favoris |
| `POST /favori` | Ajoute ou retire un favori |
| `/coeur?id=...` | Bouton cœur, affiché dans la fiche d'un jeu |
| `/faq` | Questions fréquentes |
| `/a-propos` | Présentation de l'équipe et du projet |

## API utilisées

- **[FreeToGame](https://www.freetogame.com/api-doc)** : catalogue de jeux gratuits sur PC

| Endpoint | Description |
|---|---|
| `https://www.freetogame.com/api/games` | Liste des jeux |
| `https://www.freetogame.com/api/game?id={id}` | Détails d'un jeu |

- **[The Game Census](https://thegamecensus.com/data)** : données sur les jeux référencés par Steam

| Endpoint | Description |
|---|---|
| `https://thegamecensus.com/data/games-index.csv` | Retrouve l'identifiant Steam d'un jeu |
| `https://thegamecensus.com/v1/game/{app_id}` | Dernier relevé et pic sur 30 jours |
| `https://thegamecensus.com/v1/ccu/{app_id}` | Moyenne de joueurs par jour |

- **[Fortnite Data API](https://dev.epicgames.com/documentation/fortnite/using-fortnite-data-api-in-fortnite)** : nombre de joueurs sur Fortnite

| Endpoint | Description |
|---|---|
| `https://api.fortnite.com/ecosystem/v1/metrics/minute/in-client-peak-ccu` | Joueurs connectés |
| `https://api.fortnite.com/ecosystem/v1/metrics/day/in-client-peak-ccu` | Pic par jour, sur 7 jours |

- **[MyMemory](https://mymemory.translated.net/doc/spec.php)** : traduction des descriptions

| Endpoint | Description |
|---|---|
| `https://api.mymemory.translated.net/get` | Traduit un texte de l'anglais vers le français |

## Limites connues

- The Game Census : 20 requêtes toutes les 10 secondes
- MyMemory : sans clé, ça ne traduit que 5000 caractères par jour. Au-delà, la description reste en anglais

## Équipe
- **Valentin** :
  - conceptualisation du site
  - création d'une maquette avec de fausses données
  - FrontEnd HTML et CSS
  - gestion des favoris
  - traduction des données via un appel à une API et interface multilingue
  - stockage des données traduites
  - thème clair/sombre
  
- **Rémi** :
  - architecture BackEnd
  - extraction de données de 3 API différentes
  - traitement des données en Go
  - visualisation statistique
  - logique de recherche et de filtrage
  - création digitale
  - personnalisation du CSS

Voir aussi ARCHITECTURE.md et CREDITS.md.
