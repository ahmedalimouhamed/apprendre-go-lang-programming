package main

import "fmt"

var taches [] string
func ajouterTache(tache string){
	taches = append(taches, tache)
	fmt.Printf("Tâche '%s' ajoutée ! \n", tache)
}

func afficherTaches(){
	if len(taches) == 0{
		fmt.Println("Acune tâche")
		return
	}

	fmt.Println("\n--- Vos tâches ---")
	for i, tache := range taches{
		fmt.Printf("%d, %s\n", i+1, tache)
	}
}

func supprimerTache(index int){
	if index < 1 || index > len(taches){
		fmt.Println("Numéro invalide")
		return
	}

	tacheSupprimee := taches[index - 1]
	taches =append(taches[:index - 1], taches[index:]...)
	fmt.Printf("Tache '%s'supprimée ! \n", tacheSupprimee)
}

func main(){
	for{
		fmt.Println("\n1. Ajouter tâche")
		fmt.Println("2. voir tâches")
		fmt.Println("3. supprimer tache")
		fmt.Println("4. Quitter")

		var choix int
		fmt.Print("Votre choix :")
		fmt.Scanln(&choix)

		switch choix{
			case 1:
				var tache string
				fmt.Print("Nouvelle tâche : ")
				fmt.Scanln(&tache)
				ajouterTache(tache)
			case 2:
				afficherTaches()
			case 3:
				afficherTaches()
				var num int
				fmt.Print("Numéro à supprimer : ")
				fmt.Scanln(&num)
				supprimerTache(num)
			case 4:
				return
			default:
				fmt.Println("Choix invalide")
		}
	}
}
