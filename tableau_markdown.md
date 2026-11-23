
  | À fournir | Votre réponse |
| ----- | ----- |
| Univers et public visé | Jeu vidéo, gamers : joueurs PC qui cherchent des jeux gratuits et veulent voir s’ils sont encore joués |
| API choisie et lien vers sa documentation | FreeToGame (socle) : https://www.freetogame.com/api-doc <br> The Game Census (complément) : https://thegamecensus.com/data |
| Route de la collection (et nombre d’éléments) | https://www.freetogame.com/api/games <br> 416 jeux (comptage du 17/11/2026) |
| Route du détail d’un élément | https://www.freetogame.com/api/game?id={id} (exemple : Overwatch, id=540) : description, configuration minimale et captures d’écran |
| Deux autres routes et ce qu’elles apportent | https://thegamecensus.com/v1/game/{app_id} : informations Steam du jeu (date de sortie, gratuité, avis, joueurs actuels), affichées sur la fiche <br> https://thegamecensus.com/v1/ccu/{app_id} : nombre de joueurs par jour (maximum et moyenne), pour la courbe de la fiche <br> En complément : https://thegamecensus.com/v1/search?q={titre} pour retrouver l’app_id à partir du titre FreeToGame |
| 2 propriétés pour la recherche | title ; short_description |
| 2 filtres, dont un sur un nombre ou une date | genre ; platform ; date de sortie (jeux sortis après une année choisie) |
| Idée de graphique | Barres : nombre de jeux par genre, calculé sur le catalogue affiché <br> Courbe : nombre de joueurs par jour d’un jeu sur la fiche (données disponibles depuis le 06/08/2026) |
| Clé nécessaire ? Quota ? | Aucune clé pour les deux API <br> FreeToGame : environ 10 requêtes par seconde maximum, source citée avec un lien actif <br> The Game Census : 20 requêtes en 10 secondes maximum, licence CC BY 4.0, source citée « The Game Census (thegamecensus.com) » |
  
Freetogames Liste de Jeux : https://www.freetogame.com/api/games
Gamecensus Liste de jeux : https://thegamecensus.com/data/games-index.csv (renvoie un fichier .csv)  
Exemple counterstrike :  
rechercher un jeu https://thegamecensus.com/v1/search?q=counter-strike  
récupérer les infos d'un jeu : https://thegamecensus.com/v1/game/730  
récupère l'historique d'activité d'un jeu https://thegamecensus.com/v1/ccu/730  