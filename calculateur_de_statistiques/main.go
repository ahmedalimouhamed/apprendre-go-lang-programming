package main

import "fmt"

func moyenne(nombres[] float64) float64{
	total := 0.0
	
	for _, n := range nombres{
		total += n
	}

	return total / float64(len(nombres))
}

func maximum(nombres [] float64) float64{
	max := nombres[0]

	for _, n := range nombres{
		if n >= max{
			max = n
		}
	}

	return max
}

func minimum(nombres [] float64) float64{
	min := nombres[0]

	for _, n := range nombres{
		if n < min{
			min = n
		}
	}

	return min
}

func main(){
	var nombres [] float64
	var input float64
	
	fmt.Println("Entrez des nombres (0 pour terminer) : ")

	for{
		fmt.Scanln(&input)

		if input == 0 {
			break
		}

		nombres = append(nombres, input)
	}

	if len(nombres) > 0{
		fmt.Printf("\nMoyenne : %.2f\n", moyenne(nombres))
		fmt.Printf("\nMaximum : %.2f\n", maximum(nombres))
		fmt.Printf("\nMinumum : %.2f\n", minimum(nombres))
	}
}