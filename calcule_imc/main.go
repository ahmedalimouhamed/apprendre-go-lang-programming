package main

import "fmt"

func main(){
	var poids, taille float64

	fmt.Print("Entrer votre poids (kg) : ")
	fmt.Scanln(&poids)

	fmt.Print("Entrez votre taille (m) : ")
	fmt.Scanln(&taille)

	imc := poids / (taille * taille)

	if imc < 18.5{
		fmt.Println("Catégorie : Maigreur")
	}else if imc < 25{
		fmt.Println("Catégorie : Normal")
	}else{
		fmt.Println("Catégorie : Surpoids")
	}
}