package main

import "fmt"

type Contact struct{
	Nom string
	Email string
	Telephone string
}

var contacts = make(map[string] Contact)

func ajouterContact(nom, email, telephone string){
	contacts[nom] = Contact{Nom: nom, Email: email, Telephone: telephone}
	fmt.Printf("Contact %s ajouté ! \n", nom)
}

func rechercherContact(nom string){
	contact, existe := contacts[nom]

	if !existe{
		fmt.Println(("Contact non trouvé"))
		return
	}

	fmt.Printf("\nNom : %s\n", contact.Nom)
	fmt.Printf("Email : %s\n", contact.Email)
	fmt.Printf("Téléphone : %s\n", contact.Telephone)
}

func listerContacts(){
	if len(contacts) == 0{
		fmt.Println("Aucun contact")
		return
	}

	fmt.Println("\n--- Liste des contacts ---")
	for nom := range contacts{
		fmt.Printf("- %s\n", nom)
	}
}

func main(){
	for{
		fmt.Println("\n1. Ajouter contact")
		fmt.Println("2. Rechercher contact")
		fmt.Println("3. Lister contacts")
		fmt.Println("4. Quitter")

		var choix int
		fmt.Print("Votre choix : ")
		fmt.Scanln(&choix)

		switch choix{
			case 1:
				var nom, email, telephone string
				fmt.Print("Nom : ")
				fmt.Scanln(&nom)
				fmt.Print("Email : ")
				fmt.Scanln(&email)
				fmt.Print("Telephone : ")
				fmt.Scanln(&telephone)
				ajouterContact(nom, email, telephone)
			case 2:
				var nom string
				fmt.Print("Nom à rechercher : ")
				fmt.Scanln(&nom)
				rechercherContact(nom)
			case 3:
				listerContacts()
			case 4:
				return
			default:
				fmt.Println("choix invalide")
		}
	}
}