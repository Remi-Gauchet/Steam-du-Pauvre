# Architecture de Steam du Pauvre

Le code Go est rangé en **quatre couches**. Une couche n'appelle que celles qui sont en dessous d'elle :

```
          web
           │
         metier
         │    │
       api   stockage
```

| Dossier | Rôle |
|---|---|
| `cmd/serveur/` | Démarre le serveur et relie chaque route à sa page. |
| `internal/web/` | Reçoit les requêtes et affiche les pages HTML (langue, thème, graphiques, pages d'erreur). |
| `internal/metier/` | Les règles du site : recherche, filtres, tri, pagination, favoris, joueurs, traduction. |
| `internal/api/` | Appelle les API externes : FreeToGame, The Game Census, Fortnite, MyMemory. |
| `internal/stockage/` | Lit et écrit les fichiers JSON du dossier `donnees/`. |
| `templates/` | Les gabarits HTML. |
| `static/` | Les images. |
| `static/css/` | Le CSS, un fichier par partie du site (l'ordre de chargement est dans `templates/layout.html`). |

Toutes les erreurs montrées au visiteur (code HTTP et message) sont regroupées dans `internal/web/erreurs.go`.
