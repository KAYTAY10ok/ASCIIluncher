// asciilauncher plays an ASCII launch animation (two hands reaching for the
// application's logo) while the real application starts in the background.
package main

import (
	"fmt"
	"os"
	"strings"
)

var version = "dev"

const usage = `ASCII Launcher %s — une animation ASCII à chaque lancement d'application.

Utilisation :
  asciilauncher install            détecte les applications et installe les lanceurs
  asciilauncher uninstall          restaure tout comme avant
  asciilauncher repair             ré-applique (après une mise à jour d'une appli)
  asciilauncher list               applications détectées sur cet ordinateur
  asciilauncher status             ce qui est installé
  asciilauncher preview <app>      joue l'animation ici (ajoutez --gui pour la fenêtre)
  asciilauncher open <app> [-- arguments]
                                   lance l'application avec l'animation
  asciilauncher version

Applications : %s
Configuration : %s
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		os.Exit(noArgs())
	}
	cmd, rest := args[0], args[1:]
	var code int
	switch cmd {
	case "open":
		code = cmdOpen(rest)
	case "play":
		code = cmdPlay(rest, false)
	case "preview":
		code = cmdPlay(rest, true)
	case "install":
		code = cmdInstall(rest, false)
	case "repair":
		code = cmdInstall(rest, true)
	case "uninstall":
		code = cmdUninstall(rest)
	case "list":
		code = cmdList()
	case "status":
		code = cmdStatus()
	case "watch":
		code = cmdWatch(rest)
	case "apply-plan":
		code = cmdApplyPlan(rest)
	case "version", "--version", "-v":
		fmt.Println("asciilauncher", version)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "commande inconnue: %s\n\n", cmd)
		printUsage()
		code = 2
	}
	os.Exit(code)
}

func printUsage() {
	fmt.Printf(usage, version, strings.Join(appIDs(), ", "), configPath())
}
