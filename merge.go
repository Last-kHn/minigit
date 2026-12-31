package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func mergeBranch(sourceBranch string) {

	current := getCurrentBranch()

	if sourceBranch == current {
		fmt.Println("No puede fusionar una rama consigo misma.")
		return
	}

	branchPath := filepath.Join(
		".minigit",
		"branches",
		sourceBranch+".txt",
	)

	if _, err := os.Stat(branchPath); os.IsNotExist(err) {
		fmt.Println("La rama no existe.")
		return
	}

	lastCommit := getLastCommit(sourceBranch)

	if lastCommit == "ninguno" {
		fmt.Println("La rama no tiene commits para fusionar.")
		return
	}

	date := time.Now().Format("2006-01-02 15:04:05")

	message := fmt.Sprintf(
		"Merge branch '%s' into '%s'",
		sourceBranch,
		current,
	)

	commitID := generateHash(message + date)

	commitPath := filepath.Join(
		".minigit",
		"commits",
		commitID+".txt",
	)

	file, err := os.Create(commitPath)

	if err != nil {
		fmt.Println("Error creando merge.")
		return
	}

	defer file.Close()

	file.WriteString("Commit: " + commitID + "\n")
	file.WriteString("Fecha: " + date + "\n")
	file.WriteString("Mensaje: " + message + "\n")
	file.WriteString("Fusionado desde: " + sourceBranch + "\n")
	file.WriteString("Commit origen: " + lastCommit + "\n")

	updateBranchCommit(commitID)

	Logger.Println("Merge realizado desde " + sourceBranch)

  fmt.Println("======================================")
  fmt.Println("Merge realizado correctamente")
  fmt.Println("--------------------------------------")
  fmt.Println("Rama origen :", sourceBranch)
  fmt.Println("Rama destino:", current)
  fmt.Println("Commit Merge:", commitID)
  fmt.Println("======================================")	
}
