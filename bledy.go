package main

import (
	"bufio"
	"fmt"
	"os"
)

func obsluzBlad(ludzki, techniczny error) {
	fmt.Println("===== BŁĄD =====")
	fmt.Println(ludzki)
	if techniczny != nil {
		fmt.Printf("Informacja dla technika: %s\n", techniczny)
	}
	fmt.Println("================")
	fmt.Println()
	fmt.Println("\nNaciśnij enter aby zakończyć...")
	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n')
	os.Exit(1)
}
