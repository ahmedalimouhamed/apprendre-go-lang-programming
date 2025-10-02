package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Question struct{
	Question string `json:"question"`
	Options []string `json:"options"`
	Response int `json:"response"`
}

type Quiz struct{
	Titre string `json:"titre"`
	Questions [] Question `json:"questions"`
}

func chargerQuiz(nomFichier string)(*Quiz, error){
	data, err := os.ReadFile(nomFichier)
	if err != nil{
		return nil, err
	}

	var quiz Quiz
	err = json.Unmarshal(data, &quiz)
	return &quiz, err
}

func jouerQuiz(quiz *Quiz) int{
	score := 0
	
	for i, q := range quiz.Questions{
		fmt.Printf("\nQuestion %d: %s\n", i + 1, q.Question)

		for j, option := range q.Options{
			fmt.Printf(" %d. %s\n", j + 1, option)
		}

		var response int
		fmt.Print("Votre réponse (1-4) : ")
		fmt.Scanln(&response)

		if response-1 == q.Response{
			fmt.Println("Correct ! ")
			score ++
		}else{
			fmt.Printf("X faux ! la réponse était : %s\n", q.Options[q.Response])
		}
	}
	return score
}

func main(){
	quizExample := Quiz{
		Titre : "Culture Générale",
		Questions: [] Question{
			{
				Question : "Quelle est la capitale de la france ? ",
				Options: [] string{"Lindres", "Berlin", "Paris", "Madrid"},
				Response: 2,
			},

			{
				Question : "Combien de continens y a-t-il sur la terre ? ",
				Options: [] string{"5", "6", "7", "8"},
				Response: 2,
			},
		},
	}

	data, _ := json.MarshalIndent(quizExample, "", "  ")
	os.WriteFile("quiz.json", data, 0644)

	quiz, err := chargerQuiz("quiz.json")
	if err != nil{
		fmt.Printf("Erreur : %v\n", err)
		return
	}

	fmt.Printf("Bienvenue au quiz : %s\n", quiz.Titre)
	score := jouerQuiz(quiz)

	fmt.Printf("\n=== Résultat ===")
	fmt.Printf("Score : %d/%d (%.0f%%)\n",
		score, len(quiz.Questions),
		float64(score) / float64(len(quiz.Questions)) * 100,
	)

}

