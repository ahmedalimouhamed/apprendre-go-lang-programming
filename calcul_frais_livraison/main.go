package main

import "fmt"

func calculerFrais(poids float64, distance int) float64{
	fraisBase := 5.0

	if poids > 5{
		fraisBase += (poids - 5) * 0.5
	}

	if distance > 50{
		fraisBase += float64(distance - 50) * 0.1
	}

	return fraisBase
}

func main(){
	var poids float64
	var distance int

	fmt.Print("Poids du colis (Kg) : ")
	fmt.Scanln(&poids)
	fmt.Print("Distance (Km) : ")
	fmt.Scanln(&distance)

	frais := calculerFrais(poids, distance)
	fmt.Printf("Frais de livraison : %.2f€\n", frais)
}
