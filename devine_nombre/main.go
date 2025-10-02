package main

import(
	"fmt"
	"math/rand"
	"time"
)

func main(){
	rand.Seed(time.Now().UnixNano())
	nombreSecret := rand.Intn(100) + 1
	var tentative int
	essais := 0

	fmt.Println("Devinez le nombre entre 1 et 100!")

	for{
		essais++
		fmt.Print("Votre proposition : ")
		fmt.Scanln(&tentative)

		if tentative < nombreSecret{
			fmt.Println("c'est plus !")
		}else if tentative > nombreSecret{
			fmt.Println("c'est moins !")
		}else{
			fmt.Printf("Bravo ! Trouvé en %d essais\n", essais)
			break
		}

		if essais >= 10{
			fmt.Println("Perdu : Trop d'éssais")
			break
		}
	}
}