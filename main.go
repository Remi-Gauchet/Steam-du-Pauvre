package main

import "fmt"

func main() {
	jeux, err := ChargerJeux()
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}
	fmt.Println("Nombre de jeux :", len(jeux))
	if len(jeux) > 0 {
		fmt.Println("Premier jeu :", jeux[0].Title)
	}
}
