package main

import (
	"fmt"
	"math/rand"
	"time"
)


func genererMotDePasse(longueur int) string{
	rand.Seed(time.Now().UnixNano())
	caracters := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%"

	var mdp string
	for i := 0; i < longueur; i++{
		mdp += string(caracters[rand.Intn(len(caracters))])
	}

	return mdp
}

func main(){
	var longueur int
	fmt.Print("Longueur du mot de passe : ")
	fmt.Scanln(&longueur)

	mdp := genererMotDePasse(longueur)
	fmt.Printf("Mot de passe généré : %s\n", mdp)
}