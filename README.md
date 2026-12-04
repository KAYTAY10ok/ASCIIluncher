# ASCII Launcher

Une petite cinématique ASCII chaque fois que vous ouvrez une application : deux mains (celles de *La Création d'Adam*) arrivent des côtés vers le logo de l'application, qui tourne en 3D puis se fige face à vous. Les doigts se rejoignent, l'image tient trois quarts de seconde, puis tout se dissout en poussière… et l'application, lancée en arrière-plan dès le premier frame, est déjà là.

![Aperçu](docs/apercu.png)

![Arrivée, pause doigts proches, dissolution](docs/sequence.png)
<sub>Arrivée des mains → pause, doigts proches → dissolution (rendus de l'overlay Windows, posé sur un fond de test pour montrer la transparence).</sub>

- **Tout en ASCII**, rendu en temps réel à 60 i/s (les mains et les logos sont des images converties en caractères à la volée).
- **Fluide et direct** : 0,9 s d'approche, 0,75 s de pause, 0,38 s de dissolution. L'appli démarre *pendant* l'animation : l'animation remplace l'attente, elle ne l'allonge pas.
- **Propre à l'écran** : pas de barre de titre ni de bouton fermer, coins arrondis, fine bordure, ombre douce et très légère transparence.
- **Partout** : depuis le bureau, le menu Démarrer / le gestionnaire d'applications, *et* depuis la console (`code .`, `brave`, …).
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

| Point d'entrée | Windows | Linux |
|---|---|---|
| Menu Démarrer / gestionnaire d'applications | raccourcis `.lnk` modifiés (cible → `asciilauncherw.exe open …`, icône d'origine conservée) | copie du fichier `.desktop` dans `~/.local/share/applications` avec `Exec=` modifié |
| Icônes du bureau | `.lnk` du bureau modifiés | fichiers `.desktop` du bureau modifiés |
| Console | petites commandes `code`, `brave`, `claude`… placées devant dans le `PATH` (+ fonctions dans le profil PowerShell) | scripts dans `~/.local/share/asciilauncher/bin`, ajoutés au `PATH` (bash, zsh, fish) |
| Applis du Microsoft Store (Claude, ChatGPT…) | une entrée jumelle dans le dossier **« ASCII Launcher »** du menu Démarrer + la commande console | — |

Côté console, l'animation n'est jouée que dans un vrai terminal interactif : `code --version`, `code - < fichier`, les scripts, les pipes, etc. passent directement à l'application d'origine, sans rien changer à son comportement ni à son code de sortie.

Sous Windows, l'animation est une fenêtre « overlay » sans bordure (coins arrondis, ombre, transparence par pixel, mise à l'échelle DPI) qui ne prend pas le focus : l'application qui s'ouvre passe devant dès qu'elle est prête. Sous Linux, c'est une fenêtre de terminal sans décoration.

### Ce qui est modifié, et comment revenir en arrière

Chaque fichier touché est sauvegardé et listé dans `state.json` (`%LOCALAPPDATA%\ASCIILauncher` ou `~/.local/share/asciilauncher`). Pour tout remettre exactement comme avant :

```powershell
asciilauncher uninstall
```

(ou `Desinstaller.cmd` dans le zip, ou `curl … install.sh | bash -s -- uninstall` sous Linux, ou `$env:ASCIILAUNCHER_ACTION='uninstall'; irm … | iex` sous Windows).

Pour couper l'animation ponctuellement sans désinstaller : variable d'environnement `ASCIILAUNCHER_OFF=1`, ou `asciilauncher open <app> --no-anim`.

Quand une application se met à jour, elle peut réécrire son raccourci : `asciilauncher repair --quiet` tourne à chaque ouverture de session (clé *Run* sous Windows, `~/.config/autostart` sous Linux) pour tout ré-appliquer.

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
  "width": 0.62,               // Windows : largeur de l'overlay (fraction de l'écran)
  "font": "Cascadia Mono",     // Windows : police de l'overlay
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
go build ./cmd/asciilauncher      # Go 1.22+
go test ./...
./scripts/build-release.sh v0.1.0 # remplit dist/ (Linux + Windows, amd64 + arm64)
```

Une release GitHub est créée automatiquement quand on pousse un tag `v*` (`git tag v0.1.0 && git push origin v0.1.0`), ou à la main via l'onglet **Actions → release → Run workflow**. Les one-liners ci-dessus pointent vers la dernière release.

Outils de vérification visuelle : `go run ./tools/overlaypreview` compose une image de l'overlay Windows (coins, ombre, transparence) sur n'importe quel OS ; `go run ./tools/framedump` exporte des frames du terminal.

## Limites connues

- macOS n'est pas encore pris en charge.
- Les épingles de la barre des tâches Windows sont des raccourcis à part : si une appli épinglée démarre sans animation, désépinglez-la puis ré-épinglez-la depuis le menu Démarrer.
- Les applis du Microsoft Store ne peuvent pas être modifiées : elles ont leur entrée jumelle dans le dossier « ASCII Launcher » du menu Démarrer.
- La partie Windows (overlay, raccourcis, élévation) compile et passe `go vet`, mais n'a pas encore été testée sur une vraie machine Windows : merci d'ouvrir une issue avec le contenu de `asciilauncher.log` si quelque chose cloche.

## Crédits

- Logos : [Simple Icons](https://simpleicons.org) (CC0). Les marques et logos appartiennent à leurs propriétaires respectifs ; ce projet n'est affilié à aucun d'eux.
- Mains : d'après *La Création d'Adam* de Michel-Ange (chapelle Sixtine, domaine public), extraites des vidéos de référence fournies.
