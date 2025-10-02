package main

import(
	"fmt"
	"time"
)

type RendezVous struct{
	Titre string
	Date time.Time
	Lieu string
}

var agenda []RendezVous

func formaterDate(date time.Time) string{
	return date.Format("02/01/2006 15:04")
}

func ajouterRendezVous(){
	var titre, lieu, dateStr string
	var datePart, timePart string

	fmt.Print("Titre : ")
	fmt.Scanln(&titre)
	fmt.Print("Lieu : ")
	fmt.Scanln(&lieu)
	fmt.Print("Date (JJ/MM/AAAA HH:MM) : ")
	fmt.Scanf("%s %s\n", &datePart, &timePart)
	dateStr = datePart + " " + timePart

	date, err := time.Parse("02/01/2006 15:04", dateStr)

	if err != nil{
		fmt.Println("Format de date invalide")
		return
	}

	rdv := RendezVous{Titre:titre, Lieu:lieu, Date: date}
	agenda = append(agenda, rdv)
	fmt.Println("Rendez-vous ajouté ! ")
}

func afficherAgenda(){
	if len(agenda) == 0{
		fmt.Println("Agenda vide")
		return
	}

	fmt.Println("\n--- Votre agenda ---")
	for i, rdv := range agenda{
		fmt.Printf("%d. %s - %s (%s)\n", i+1, rdv.Titre, formaterDate(rdv.Date), rdv.Lieu)
	}
}

func main(){
	for{
		fmt.Println("\n1. Ajouter rendez-vous")
		fmt.Println("2. voir agenda")
		fmt.Println("3. Quitter")

		var choix int
		fmt.Print("Votre choix : ")
		fmt.Scanln(&choix)

		switch choix{
			case 1:
				ajouterRendezVous()
			case 2:
				afficherAgenda()
			case 3:
				return
		}
	}
}