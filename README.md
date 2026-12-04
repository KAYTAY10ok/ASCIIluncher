# ASCII Launcher

Une petite cinématique ASCII chaque fois que vous ouvrez une application : deux mains (celles de *La Création d'Adam*) arrivent des côtés vers le logo de l'application, qui tourne en 3D puis se fige face à vous. Les doigts se rejoignent, l'image tient trois quarts de seconde, puis tout se dissout en poussière… et l'application, lancée en arrière-plan dès le premier frame, est déjà là.

Rien n'est une vidéo : c'est un programme (Go) qui **calcule chaque image en caractères ASCII, en temps réel**, et l'écrit dans le terminal. Les mains et les logos sont des images converties en caractères à la volée ; le logo est extrudé et tourne en 3D par lancer de rayons, case par case.

![Démo](docs/demo.gif)

Dans un vrai terminal : [docs/terminal.mp4](docs/terminal.mp4) (`asciilauncher preview claude`, puis `vscode`, puis `brave`).

Sur une vraie machine Windows, Edge lancé depuis son raccourci du menu Démarrer : l'animation joue par-dessus pendant qu'Edge s'ouvre derrière.

![Windows](docs/windows-edge.png)

Et sur macOS (capture du test automatique, sur un Mac de GitHub Actions) :

![macOS](docs/macos.png)

![Arrivée, pause doigts proches, dissolution](docs/sequence.png)
<sub>Arrivée des mains → pause, doigts proches → dissolution (rendus de l'overlay Windows, posé sur un fond de test pour montrer la transparence).</sub>

- **Tout en ASCII**, généré par le code à 60 images/seconde.
- **Fluide et direct** : 0,9 s d'approche, 0,75 s de pause, 0,38 s de dissolution. L'appli démarre *pendant* l'animation : l'animation remplace l'attente, elle ne l'allonge pas.
- **Propre à l'écran** : pas de barre de titre ni de bouton fermer, coins arrondis, fine bordure, ombre douce et très légère transparence.
- **Partout** : depuis le bureau, le menu Démarrer / le Dock / le Launchpad / le gestionnaire d'applications, *et* depuis la console (`code .`, `brave`, …).
- **Windows, macOS et Linux.**
- **Une touche ou un clic** passe directement à la dissolution.

## Applications prises en charge

Claude · ChatGPT · Visual Studio Code · Visual Studio · Brave · Helium — et, au cas où, les autres navigateurs : Chrome, Chromium, Edge, Firefox, Opera, Opera GX, Vivaldi, Zen, Arc, LibreWolf.

L'installeur analyse l'ordinateur et ne configure **que celles qui sont installées**. Installez une nouvelle appli plus tard ? Elle est prise en compte automatiquement à la prochaine ouverture de session (ou tout de suite avec `asciilauncher repair`).

## Installation

### Windows 10 / 11

Dans PowerShell :

```powershell
irm https://github.com/KAYTAY10ok/ASCIIluncher/releases/latest/download/install.ps1 | iex
```

Ou sans ligne de commande : téléchargez `asciilauncher-windows-amd64.zip` (ou `arm64`) depuis la page [Releases](https://github.com/KAYTAY10ok/ASCIIluncher/releases/latest), décompressez-le et double-cliquez sur **`Installer.cmd`**.

Une fenêtre UAC peut apparaître : elle sert uniquement à modifier les raccourcis « pour tous les utilisateurs » du menu Démarrer (Visual Studio, Brave, Chrome… s'installent souvent là). Refuser ne casse rien, seuls ces raccourcis-là restent sans animation.

### macOS (11 Big Sur ou plus récent, Apple Silicon ou Intel)

Dans le Terminal :

```bash
curl -fsSL https://github.com/KAYTAY10ok/ASCIIluncher/releases/latest/download/install.sh | bash
```

Ou téléchargez `asciilauncher-darwin-arm64.tar.gz` (Apple Silicon) / `-amd64` (Intel), ouvrez-le, puis **clic droit → Ouvrir** sur `Installer.command` (le programme n'est pas notarié par Apple, d'où le clic droit la première fois).

macOS affiche peut-être la notification « Élément d'arrière-plan ajouté » : c'est le petit agent qui surveille les lancements (réglable dans Réglages Système → Général → Ouverture).

### Linux

```bash
curl -fsSL https://github.com/KAYTAY10ok/ASCIIluncher/releases/latest/download/install.sh | bash
```

Pour un rendu sans bordure et légèrement transparent, installez de préférence **kitty** ou **alacritty** (sinon : wezterm, ghostty, foot, xfce4-terminal, konsole, xterm, gnome-terminal sont utilisés dans cet ordre).

Ouvrez ensuite un nouveau terminal (pour le `PATH`) et c'est tout.

### Vérifier

```bash
asciilauncher list            # applications trouvées sur cette machine
asciilauncher status          # ce qui a été installé
asciilauncher preview claude  # rejoue l'animation ici
```

`asciilauncher preview vscode --gui` ouvre l'animation dans sa fenêtre, comme au vrai lancement.

## Comment ça marche

`asciilauncher open <app>` démarre l'application **et** joue l'animation en même temps. L'installation redirige simplement chaque point d'entrée de l'application vers cette commande :

| Point d'entrée | Windows | macOS | Linux |
|---|---|---|---|
| Menu / Dock / Launchpad / Finder / Spotlight | raccourcis `.lnk` modifiés (cible → `asciilauncherw.exe open …`, icône d'origine conservée) | un agent d'arrière-plan (`asciilauncher watch`) voit l'application démarrer et joue l'animation par-dessus — les applications elles-mêmes ne sont pas modifiées (elles sont signées) | copie du fichier `.desktop` dans `~/.local/share/applications` avec `Exec=` modifié |
| Icônes du bureau | `.lnk` du bureau modifiés | (couvert par l'agent) | fichiers `.desktop` du bureau modifiés |
| Console | petites commandes `code`, `brave`, `claude-desktop`… placées devant dans le `PATH` (+ fonctions dans le profil PowerShell) | commandes dans `~/Library/Application Support/ASCIILauncher/bin`, ajoutées au `PATH` (zsh, bash, fish) | scripts dans `~/.local/share/asciilauncher/bin`, ajoutés au `PATH` (bash, zsh, fish) |
| Applis du Microsoft Store (Claude, ChatGPT…) | une entrée jumelle dans le dossier **« ASCII Launcher »** du menu Démarrer + la commande console | — | — |

Côté console, l'animation n'est jouée que dans un vrai terminal interactif : `code --version`, `code - < fichier`, les scripts, les pipes, etc. passent directement à l'application d'origine, sans rien changer à son comportement ni à son code de sortie.

Lancée depuis une console, l'animation s'affiche **dans cette console**. Lancée depuis une icône, il n'y a pas de console ouverte : sous Windows et macOS, le programme ouvre alors sa propre fenêtre « terminal » sans aucune bordure (coins arrondis, ombre, transparence par pixel, écrans Retina/HiDPI) où il dessine exactement les mêmes caractères avec une police à chasse fixe, et qui ne prend pas le focus : l'application qui s'ouvre passe devant dès qu'elle est prête. (Les fenêtres de console de Windows et de macOS ont toujours une barre de titre, d'où ce choix ; sous Windows, `"windows_style": "terminal"` utilise Windows Terminal à la place.) Sous Linux, c'est une vraie fenêtre de terminal sans décoration (kitty, alacritty…).

### Ce qui est modifié, et comment revenir en arrière

Chaque fichier touché est sauvegardé et listé dans `state.json` (`%LOCALAPPDATA%\ASCIILauncher`, `~/Library/Application Support/ASCIILauncher` ou `~/.local/share/asciilauncher`). Pour tout remettre exactement comme avant :

```powershell
asciilauncher uninstall
```

(ou `Desinstaller.cmd` / `Desinstaller.command` dans l'archive, ou `curl … install.sh | bash -s -- uninstall` sous macOS et Linux, ou `$env:ASCIILAUNCHER_ACTION='uninstall'; irm … | iex` sous Windows).

Pour couper l'animation ponctuellement sans désinstaller : variable d'environnement `ASCIILAUNCHER_OFF=1`, ou `asciilauncher open <app> --no-anim`.

Quand une application se met à jour, elle peut réécrire son raccourci : `asciilauncher repair --quiet` tourne à chaque ouverture de session (clé *Run* sous Windows, `~/.config/autostart` sous Linux) pour tout ré-appliquer. Sous macOS il n'y a rien à réparer : l'agent reconnaît les applications à leur identifiant, même installées après coup.

## Personnalisation

`asciilauncher status` affiche le chemin du fichier de configuration (`config.json`, créé à l'installation). Toutes les clés sont facultatives :

```jsonc
{
  "approach_ms": 900,          // trajet des mains
  "hold_ms": 750,              // pause doigts proches (500–1000 conseillé)
  "exit_ms": 380,              // dissolution
  "fps": 60,
  "spin": true,                // rotation 3D du logo
  "ring": true,                // cercle fin
  "hud": true,                 // journal de lancement et signal dans les coins
  "glow": true,                // halo pointillé
  "background": "#09090b",
  "opacity": 0.9,              // transparence de la fenêtre (1 = opaque)
  "hand_color": "#e9e6e1",
  "cols": 200, "rows": 54,     // taille du canevas en caractères
  "width": 0.62,               // Windows/macOS : largeur de la fenêtre (fraction de l'écran)
  "font": "Cascadia Mono",     // Windows/macOS : police (défaut : Cascadia Mono/Consolas, SF Mono/Menlo)
  "font_size": 7.5,            // Linux : taille de police du terminal
  "terminal": "auto",          // Linux : kitty, alacritty, wezterm, ghostty, foot, konsole, gnome-terminal, xterm
  "windows_style": "overlay",  // Windows : overlay, ou terminal (Windows Terminal sans bordure)
  "launch_delay_ms": 0,
  "disabled": ["edge"],        // applis à laisser tranquilles
  "logos": { "brave": "C:\\chemin\\vers\\mon-logo.png" }
}
```

Les logos sont des PNG transparents : n'importe quelle image carrée fait l'affaire (`logos`). Les logos intégrés et les mains sont dans `internal/assets/` ; les scripts qui les ont produits sont dans `tools/` (`make_logo_svgs.py`, `render_logos.mjs`, `make_hands.py`).

**Gestionnaires de fenêtres en tuiles (i3, sway, Hyprland…)** : la fenêtre d'animation a la classe / app-id `asciilauncher` ; ajoutez une règle « flottante, centrée, sans bordure ».

## Construire et publier

```bash
go build ./cmd/asciilauncher      # Go 1.22+ (sur Mac, cgo est utilisé pour la fenêtre)
go test ./...
./scripts/build-release.sh v0.1.0 # remplit dist/ (Linux + Windows, amd64 + arm64)
./scripts/build-macos.sh v0.1.0   # sur un Mac : archives macOS (arm64 + amd64)
```

Une release GitHub (Windows, macOS, Linux) est créée automatiquement quand on pousse un tag `v*` (`git tag v0.1.0 && git push origin v0.1.0`), ou à la main via l'onglet **Actions → release → Run workflow** ; la partie macOS est compilée sur un Mac de GitHub Actions. Les one-liners ci-dessus pointent vers la dernière release.

Outils de vérification visuelle : `go run ./tools/overlaypreview` compose une image de l'overlay Windows (coins, ombre, transparence) sur n'importe quel OS ; `go run ./tools/framedump` exporte des frames du terminal.

## Limites connues

- macOS : l'animation se joue quand l'application **démarre** ; si elle tourne déjà, cliquer sur son icône du Dock la ramène simplement au premier plan, sans animation.
- Les épingles de la barre des tâches Windows sont des raccourcis à part : si une appli épinglée démarre sans animation, désépinglez-la puis ré-épinglez-la depuis le menu Démarrer.
- Les applis du Microsoft Store ne peuvent pas être modifiées : elles ont leur entrée jumelle dans le dossier « ASCII Launcher » du menu Démarrer.
- Chaque modification est testée automatiquement sur de vraies machines Windows et macOS de GitHub Actions (fenêtre d'animation, installation, lancement d'une appli, désinstallation). Si quelque chose cloche chez vous, ouvrez une issue avec le contenu de `asciilauncher.log`.

## Crédits

- Logos : [Simple Icons](https://simpleicons.org) (CC0). Les marques et logos appartiennent à leurs propriétaires respectifs ; ce projet n'est affilié à aucun d'eux.
- Mains : d'après *La Création d'Adam* de Michel-Ange (chapelle Sixtine, domaine public), extraites des vidéos de référence fournies.
