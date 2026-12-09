package main

import "fmt"

func main() {
	var choix string

	fmt.Println("===  ===")
	fmt.Println("")
	fmt.Println(" !")

	fmt.Println("\nQue fais-tu ?")
	fmt.Println("A - ")
	fmt.Println("B - ")
	fmt.Print("\nTon choix : ")
	fmt.Scan(&choix)

	if choix == "A" || choix == "a" {
		fmt.Println("")
		fmt.Println("")
		fmt.Println("")

	} else if choix == "B" || choix == "b" {
		fmt.Println("")
		fmt.Println("")

	} else {
		fmt.Println("Choix invalide.")
	}
}
