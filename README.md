# MiniGit

Sistema simplificado de control de versiones por línea de comandos (CLI) desarrollado en Go. El proyecto implementa la lógica interna básica de Git: gestión de repositorios locales, área de preparación (staging), creación de commits mediante hashes, historial, manejo de ramas y fusiones.

## Características

- **Repositorio y estado:**
  - `init`: crea la estructura local oculta `.minigit/` en el directorio de trabajo.
  - `status`: muestra la rama activa y los archivos pendientes en staging.
- **Control de versiones:**
  - `add`: añade archivos al área de preparación antes de confirmar cambios.
  - `commit`: guarda un snapshot de los archivos preparados bajo un identificador hash y limpia el staging.
  - `log`: lista el historial de commits realizados.
- **Ramas:**
  - `branch`: permite crear y listar ramas locales.
  - `checkout`: cambia entre ramas o restaura una versión específica.
  - `merge`: fusiona los cambios de una rama hacia la rama actual.
- **Utilidades:**
  - Registro de auditoría en `minigit.log` (`logger.go`).
  - Comandos de ayuda (`help`) y versión (`version`).

## Requisitos y tecnologías

- Go 1.22 o superior (solo librería estándar, sin dependencias externas).
- Git / GitHub para el flujo de desarrollo.

## Estructura del proyecto

```text
minigit/
├── main.go               # Punto de entrada y manejo de argumentos CLI
├── repository.go         # Lógica de inicialización y validación de .minigit/
├── repository_test.go    # Pruebas unitarias de repositorio
├── staging.go            # Manejo del área de staging
├── staging_test.go       # Pruebas unitarias de staging
├── status.go             # Estado actual del repositorio
├── commit.go             # Creación de commits, hashes e historial
├── commit_test.go        # Pruebas unitarias de commits
├── branch.go             # Gestión de ramas
├── branch_test.go        # Pruebas unitarias de ramas
├── checkout.go           # Cambio de rama y restauración
├── merge.go              # Fusión de ramas
├── logger.go             # Registro de eventos en minigit.log
├── help.go               # Ayuda en consola
├── version.go            # Versión del binario
└── go.mod                # Definición del módulo

## Compilación y uso

Clonar el repositorio y compilar el binario:

git clone https://github.com
cd minigit
go build -o minigit

Ejemplos de uso en terminal:

# Iniciar repositorio y preparar archivos
./minigit init
./minigit add archivo.txt
./minigit status

# Confirmar cambios y revisar historial
./minigit commit -m "Primer commit"
./minigit log

# Flujo con ramas
./minigit branch feature
./minigit checkout feature
./minigit merge feature
