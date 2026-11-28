| À fournir | Votre réponse |
| ----- | ----- |
| Univers et public visé | Jeu vidéo, gamers : joueurs PC qui cherchent des jeux gratuits et veulent voir s’ils sont encore joués |
| API choisie et lien vers sa documentation | FreeToGame (socle) : https://www.freetogame.com/api-doc <br> The Game Census (complément, jeux Steam) : https://thegamecensus.com/data <br> Fortnite Data API d’Epic Games (complément, pour Fortnite, absent de Steam) : https://dev.epicgames.com/documentation/fortnite/using-fortnite-data-api-in-fortnite (Swagger : https://api.fortnite.com/ecosystem/v1/docs) |
| Route de la collection (et nombre d’éléments) | https://www.freetogame.com/api/games <br> 416 jeux (comptage du 17/11/2026) |
| Route du détail d’un élément | https://www.freetogame.com/api/game?id={id} (exemple : Overwatch, id=540) : description, configuration minimale et captures d’écran |
| Deux autres routes et ce qu’elles apportent | https://thegamecensus.com/v1/game/{app_id} : joueurs actuels et pic sur 30 jours d’un jeu Steam, affichés sur la fiche <br> https://thegamecensus.com/v1/ccu/{app_id} : nombre de joueurs par jour (moyenne), pour la courbe de la fiche <br> En complément : https://thegamecensus.com/data/games-index.csv (liste des jeux, téléchargée une fois par jour) pour retrouver l’app_id à partir du titre FreeToGame <br> Pour Fortnite : https://api.fortnite.com/ecosystem/v1/metrics/minute/in-client-peak-ccu : joueurs connectés au client Fortnite, toutes plateformes confondues (tranches de 10 minutes), affichés sur la fiche et utilisés pour le classement des plus joués <br> https://api.fortnite.com/ecosystem/v1/metrics/day/in-client-peak-ccu : pic de joueurs par jour sur 7 jours, pour la courbe et le pic de la veille de la fiche |
| 2 propriétés pour la recherche | title ; short_description |
| 2 filtres, dont un sur un nombre ou une date | genre ; platform ; date de sortie (jeux sortis après une année choisie) |
| Graphique | Courbe : nombre de joueurs par jour d’un jeu sur la fiche  (jeux Steam : moyenne quotidienne, données disponibles depuis le 06/08/2026 ; Fortnite : pic quotidien sur les 7 derniers jours) |
| Clé nécessaire ? Quota ? | Aucune clé pour les trois API <br> FreeToGame : environ 10 requêtes par seconde maximum, source citée avec un lien actif <br> The Game Census : 20 requêtes en 10 secondes maximum, licence CC BY 4.0, source citée « The Game Census (thegamecensus.com) » <br> Fortnite Data API : API publique sans authentification, avec une limitation de débit de base (détails dans le Swagger d’Epic) ; source citée « Fortnite Data API (Epic Games) » dans le pied de page |
  
  
FreeToGame Liste de jeux : https://www.freetogame.com/api/games  
Game Census Liste de jeux : https://thegamecensus.com/data/games-index.csv (renvoie un fichier .csv)  
Exemple Counter-Strike :  
récupérer les infos d'un jeu : https://thegamecensus.com/v1/game/730  
récupérer l'historique d'activité d'un jeu : https://thegamecensus.com/v1/ccu/730  
  
Fortnite Data API (joueurs du client Fortnite, toutes plateformes) :  
joueurs connectés : https://api.fortnite.com/ecosystem/v1/metrics/minute/in-client-peak-ccu  
pic quotidien : https://api.fortnite.com/ecosystem/v1/metrics/day/in-client-peak-ccu  
