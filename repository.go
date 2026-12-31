package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func initRepository() {

	dirs := []string{
		".minigit",
		".minigit/staging",
		".minigit/commits",
		".minigit/branches",
		".minigit/logs",
	}

	for _, dir := range dirs {
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			fmt.Println("Error creando:", dir)
			return
		}
	}

	// Crear HEAD
	headPath := filepath.Join(".minigit", "HEAD")

	if _, err := os.Stat(headPath); os.IsNotExist(err) {

		head, _ := os.Create(headPath)
		head.WriteString("main")
		head.Close()
	}

	// Crear rama principal
	mainBranch := filepath.Join(".minigit", "branches", "main.txt")

	if _, err := os.Stat(mainBranch); os.IsNotExist(err) {

		file, _ := os.Create(mainBranch)

		file.WriteString("Rama: main\n")
		file.WriteString("UltimoCommit: ninguno\n")

		file.Close()
	}

	fmt.Println("Repositorio MiniGit inicializado correctamente.")
	Logger.Println("Repositorio inicializado")
}
