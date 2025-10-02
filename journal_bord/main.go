package main
import (
	"fmt"
	"os"
	"time"
)

func ajouterEntree(texte string) error{
	fichier, err := os.OpenFile("journal.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil{
		return err
	}
	defer fichier.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	entree := fmt.Sprintf("[%s] %s\n", timestamp, texte)
	_, err = fichier.WriteString(entree)
	return err
}

func lireJournal() error{
	contenu, err := os.ReadFile("journal.txt")
	if err != nil{
		if os.IsNotExist(err){
			fmt.Println("Le journal est vide")
			return nil
		}
		return err
	}

	fmt.Println("\n--- Votre journal ---")
	fmt.Print(string(contenu))
	return nil
}

func main(){
	for{
		fmt.Println("\n1. Ajouter une entrée")
		fmt.Println("2. Lire le journal")
		fmt.Println("3.Quitter")

		var choix int
		fmt.Print("Vote choix : ")
		fmt.Scanln(&choix)

		switch choix{
			case 1:
				var entree string
				fmt.Print("Votre entrée : ")
				fmt.Scanln(&entree)

				if err := ajouterEntree(entree); err != nil{
					fmt.Printf("Erreur : %v\n", err)
				}else{
					fmt.Println("Entrée ajoutée!")
				}
			case 2:
				if err := lireJournal(); err != nil{
					fmt.Printf("Erreur : %v\n", err)
				}
			case 3:
				return
			default:
				fmt.Println("choix invalide")
		}
	}
}