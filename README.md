Pour ce projet, une page statique affichée par Live Server ne suffira pas.

Il faut ouvrir un serveur.
Commendez par ouvrir deux terminaux.
Lancez le serveur et laissez le ouvert sur le premier terminal en tapant : 
go run .

Vous ouvrez la page sur le deuxième terminal en tapant :
curl -i "http://localhost:8080/catalogue"