package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func checkoutBranch(name string) {

	// Verificar que exista la rama
	branchPath := filepath.Join(
		".minigit",
		"branches",
		name+".txt",
	)

	if _, err := os.Stat(branchPath); os.IsNotExist(err) {
		fmt.Println("La rama no existe.")
		return
	}

	// Actualizar HEAD
	headPath := filepath.Join(".minigit", "HEAD")

	err := os.WriteFile(headPath, []byte(name), 0644)

	if err != nil {
		fmt.Println("Error cambiando de rama.")
		return
	}

	fmt.Println("Ahora estás en la rama:", name)
	Logger.Println("Checkout -> " + name)
}

func currentBranch() string {

	data, err := os.ReadFile(".minigit/HEAD")

	if err != nil {
		return "main"
	}

	return strings.TrimSpace(string(data))
}
