package main

import (
	"fmt"
	"strings"
)

var dictionnaire = map[string] string{
	"bonjour" : "hello",
	"maison" : "house",
	"chien" : "dog",
	"chat" : "cat",
	"livre" : "book",
}

func traduire(mot string){
	mot = strings.ToLower(mot)
	traduction, existe := dictionnaire[mot]

	if existe{
		fmt.Printf("%s -> %s\n", mot, traduction)
	}else{
		fmt.Printf("Mot '%s' non trouvé dans le dictionnaire\n", mot)
	}
}

func ajouterMot(francais, anglais string){
	dictionnaire[strings.ToLower(francais)] = anglais
	fmt.Printf("Mot '%s' ajouté au dictionnaire\n", francais)
}

func afficherDictionnaie(){
	fmt.Println("\n--- Dictionnaire ---")
	for fr, en := range dictionnaire{
		fmt.Printf("%s : %s\n", fr, en)
	}
}

func main(){
	for{
		fmt.Println("\n1. Traduire un mot")
		fmt.Println("2. Ajouter un mot")
		fmt.Println("3. voire le dictionnaire")
		fmt.Println("4. Quitter")

		var choix int
		fmt.Print("Votre choix : ")
		fmt.Scanln(&choix)

		switch choix{
			case 1:
				var mot string
				fmt.Print("Mot à traduire : ")
				fmt.Scanln(&mot)
				traduire(mot)
			case 2:
				var fr, en string
				fmt.Print("Mot français : ")
				fmt.Scanln(&fr)
				fmt.Print("Mot anglais : ")
				fmt.Scanln(&en)
				ajouterMot(fr, en)
			case 3:
				afficherDictionnaie()
			case 4:
				return
			default:
				fmt.Println("choix invalide")
		}
	}
}
