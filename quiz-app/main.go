package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

type Answer struct {
	Correct   int
	Incorrect int
}

func main() {

	answers := Answer{Correct: 0, Incorrect: 0}

	// 1, read a quiz from csv file, format will be problem.csv and first column is question next column is answe

	// 1.1 open the file

	file, err := os.Open("problems.csv")

	if err != nil {
		log.Fatal("error opening the file", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	if _, err := reader.Read(); err != nil {
		log.Fatal("Error reading row:", err)

	}

	for {
		record, err := reader.Read()

		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal("Error reading row:", err)
		}

		question := record[0]

		answer := record[1]

		answerch := make(chan string)

		// 2, give a quiz to the user

		fmt.Printf("what is %v\n", question)

		go func() {
			var input string
			if _, err := fmt.Scanln(&input); err != nil {
				answerch <- ""
				return
			}
			answerch <- input
		}()
		// 2.1 track the how many questions they get correct and incorrect

		select {
		case <-time.After(5 * time.Second):
			fmt.Println("\nTime's up for this question!")
			answers.Incorrect++

		case userAnswer := <-answerch:
			if userAnswer == answer {
				answers.Correct++
			} else {
				answers.Incorrect++
			}

		}

		// 2.2 regardless of correct orincorrect move to the next question after answer,  time limit is 30 sec - will move to next quiz if the time limit passed

	}

	fmt.Println("Thank you for completing the quiz, your totla result is: ", answers.Correct, "/", answers.Correct+answers.Incorrect)

}
