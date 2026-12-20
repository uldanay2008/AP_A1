package main

import (
	"fmt"

	"awesomeProject/bank"
	"awesomeProject/company"
	"awesomeProject/library"
	"awesomeProject/shapes"
)

func main() {
	for {
		fmt.Println("\n=== MAIN MENU ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose: ")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			library.RunLibrary()
		case 2:
			shapes.RunShapes()
		case 3:
			company.RunCompany()
		case 4:
			bank.RunBank()
		case 0:
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
