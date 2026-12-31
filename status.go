package main

import (
	"fmt"
	"os"
)

func ShowStatus() {

	files, err := os.ReadDir(".minigit/staging")

	if err != nil {
		fmt.Println("No existe un repositorio inicializado.")
		return
	}

	fmt.Println("======================================")
	fmt.Println("           MiniGit v1.0")
	fmt.Println("======================================")
	fmt.Println()

	fmt.Println("Rama actual:")
	fmt.Println(" *", getCurrentBranch())
	fmt.Println()

	if len(files) == 0 {
		fmt.Println("No hay archivos en staging.")
		return
	}

	fmt.Printf("Archivos preparados (%d):\n\n", len(files))

	for _, file := range files {
		fmt.Println(" +", file.Name())
	}

	fmt.Println()
	fmt.Println("Estado: Listo para realizar un commit.")
}
