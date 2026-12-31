package main

import (
	"fmt"
	"os"
	"path/filepath"
  "strings"
)

func createBranch(name string) {

	branchPath := filepath.Join(
		".minigit/branches",
		name+".txt",
	)

	// Verificar si ya existe
	if _, err := os.Stat(branchPath); err == nil {
		fmt.Println("La rama ya existe.")
		return
	}

	file, err := os.Create(branchPath)

	if err != nil {
		fmt.Println("Error creando rama.")
		return
	}

	defer file.Close()

	file.WriteString("Rama: " + name)

	fmt.Println("Rama creada:", name)

	Logger.Println("Rama creada: " + name)
}

func listBranches() {

	files, err := os.ReadDir(".minigit/branches")

	if err != nil {
		fmt.Println("No existen ramas.")
		return
	}

	actual := currentBranch()

	fmt.Println("=== RAMAS ===")

	for _, file := range files {

		nombre := strings.TrimSuffix(file.Name(), ".txt")

		if nombre == actual {
			fmt.Println("* " + nombre)
		} else {
			fmt.Println("  " + nombre)
		}
	}
}

func getLastCommit(branch string) string {

	branchPath := filepath.Join(
		".minigit",
		"branches",
		branch+".txt",
	)

	data, err := os.ReadFile(branchPath)

	if err != nil {
		return "ninguno"
	}

	lines := strings.Split(string(data), "\n")

	for _, line := range lines {

		if strings.HasPrefix(line, "UltimoCommit:") {

			return strings.TrimSpace(
				strings.TrimPrefix(
					line,
					"UltimoCommit:",
				),
			)
		}
	}

	return "ninguno"
}
