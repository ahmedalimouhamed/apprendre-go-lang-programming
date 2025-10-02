package main

import "fmt"

func main(){
	candidats := map[int]string{
		1: "Alice",
		2: "Bob",
		3: "Charlie",
	}

	votes := make(map[string]int)

	for{
		fmt.Println("\nCandidats : ")
		for num, nom := range candidats{
			fmt.Printf("%d. %s\n", num, nom)
		}

		fmt.Println("0. Terminer la vote")

		var vote int
		fmt.Print("Votre vote : ")
		fmt.Scanln(&vote)

		if vote == 0{
			break
		}

		if nom, existe := candidats[vote]; existe{
			votes[nom]++
			fmt.Printf("Vote pour %s enregistré !\n", nom)
		}else{
			fmt.Println("Candidat invalide")
		}
	}

	fmt.Println("\n--- Résultats ---")
	for candidats, nbVotes := range votes{
		fmt.Printf("%s : %d votes\n", candidats, nbVotes)
	}
}