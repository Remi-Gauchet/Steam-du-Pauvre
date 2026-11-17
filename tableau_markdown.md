| À fournir | Votre réponse | 
| ----- | ----- | 
| Univers et public visé | Jeu-vidéo, gamers | 
| API choisie et lien vers sa documentation | FreeToGames : https://www.freetogame.com/api-doc\ thegamecensus: https://census.daybreakgames.com/ | 
| Route de la collection (et nombre d’éléments) | https://www.freetogame.com/api/games Nombre d'éléments : 416 | 
| Route du détail d’un élément | Historique du nombre de joueurs pour CounterStrike 2 : https://thegamecensus.com/v1/ccu/730 | 
| Deux autres routes et ce qu’elles apportent | Ligne 5, Donnée B | 
| 2 propriétés pour la recherche | Titre ; Plateforme | 
| 2 filtres, dont un sur un nombre ou une date | Payant ; date de sortie du jeu | 
| Idée de graphique | Nombre de joueur en fonction du moment de la journée | 
| Clé nécessaire ? Quota ? | Aucune clé nécessaire pour les API utilisées | 
|  | 




Gamecensus Liste de jeux : https://thegamecensus.com/data/games-index.csv (renvoie un fichier .csv)
Exemple counterstrike
rechercher un jeu https://thegamecensus.com/v1/search?q=counter-strike
récupérer les infos d'un jeu : https://thegamecensus.com/v1/game/730
récupère l'historique d'activité d'un jeu https://thegamecensus.com/v1/ccu/730