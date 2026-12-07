# heredoc-replace

[English](README.md) · [한국어](README.ko.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Português (Brasil)](README.pt-BR.md)

**Une CLI d’édition de fichiers pour les agents tels que Codex et Claude Code qui écrivent des fichiers avec des heredocs.** Transmettez les requêtes UTF-8 par fichier ou via l’entrée standard, conservez les caractères spéciaux du shell et modifiez uniquement les lignes qui correspondent exactement au texte d’origine. Un seul exécutable suffit sur Windows, macOS et Linux.

[Installer](#installation) · [Essayer la démo](examples/demo/) · [Intégrer un agent](#intégration-des-agents) · [Signaler un problème](https://github.com/vp-k/heredoc-replace/issues/new?template=bug.yml)

<img src="docs/assets/demo-en.png" alt="heredoc-replace: write, patch, undo" width="960">

| Commande | Action |
| --- | --- |
| `write` | Crée un fichier. Utilisez `--overwrite` pour remplacer tout son contenu. |
| `patch` | Remplace les lignes correspondant exactement au texte d’origine. |
| `undo` | Annule la dernière écriture dans le même fichier. |

Pour 24 modifications d’une ou deux lignes dans des fichiers de 300 lignes ou plus, la requête et la réponse de `patch` représentaient au maximum **14,47 %** des jetons nécessaires pour obtenir le même résultat avec une réécriture complète par heredoc. La mesure utilise un tokenizer BPE public. [Méthode et résultats](tools/tokens/)

## Installation

**Homebrew (macOS et Linux)**

```sh
brew install vp-k/tap/heredoc-replace
```

**Scoop (Windows)**

```powershell
scoop bucket add heredoc-replace https://github.com/vp-k/heredoc-replace
scoop install heredoc-replace/heredoc-replace
```

**npm (Node.js 18 ou version ultérieure)**

```sh
npm install -g heredoc-replace
```

Pour une installation manuelle, téléchargez l’archive correspondant à votre système et à votre processeur ainsi que `SHA256SUMS`. Vérifiez l’empreinte, extrayez l’exécutable, ajoutez-le au PATH et lancez `heredoc-replace --version`. La compilation depuis les sources nécessite Go 1.25.5. [GitHub Releases](https://github.com/vp-k/heredoc-replace/releases) · [Compiler depuis les sources](README.md#build-from-source)

## Première modification

Si `settings.txt` contient deux valeurs `timeout=30`, incluez `[worker]` dans le texte d’origine pour modifier uniquement cette section. Enregistrez la requête en UTF-8 sous `patch.request`, puis exécutez les commandes depuis le projet contenant le fichier.

```text
@@@ OLD 2a0f91c8
[worker]
timeout=30
@@@ NEW 2a0f91c8
[worker]
timeout=60
@@@ DONE 2a0f91c8
@@@ END 2a0f91c8 ✓
```

```text
heredoc-replace patch settings.txt --input patch.request --agent
heredoc-replace undo settings.txt --agent
```

La démo exécute `write → patch → undo` dans un projet temporaire. [Démo Bash et PowerShell](examples/demo/) · [Format des requêtes](docs/02_input_format_v1.md)

## Intégration des agents

`--agent` renvoie le résultat de l’écriture, la vérification de syntaxe et l’action suivante sur une seule ligne JSON. Recopiez les lignes d’origine dans `OLD` avec leurs espaces et tabulations. Si `next_action=inspect-file` apparaît ou si aucune réponse n’arrive, relisez le fichier avant d’agir. Pour `undo`, reprenez la même racine de projet, le même utilisateur et le même répertoire d’état.

```json
{"status":"ok","command":"patch","path":"settings.txt","written":"yes","change":"modified","removed":1,"added":1,"check":"skipped","exit_code":0,"next_action":"done"}
```

[Guide d’intégration](docs/06_agent_integration_v1.md)

## Compatibilité et vérification

Le BOM et les fins de ligne sont préservés dans les fichiers UTF-8. Le fichier et l’état nécessitent des volumes pris en charge : NTFS local sous Windows, APFS ou HFS+ locaux sous macOS, ext2–4, XFS, Btrfs ou tmpfs sous Linux.

Les tests de base et de longue durée ont réussi sous Windows, Linux et macOS. Le plus ancien environnement Windows AMD64 testé est Windows 10 22H2 build 19045 sur NTFS local. Codex et Claude Code ont chacun terminé quatre tâches d’édition avec la CLI. [Vérification par plateforme](docs/10_release_verification_2026-12-05.md) · [Évaluation de Codex et Claude Code](docs/08_agent_evaluation_2026-12-05.md)

## Licence

[MIT](LICENSE) · [Avis de licence golang.org/x/sys](third_party/x-sys-LICENSE)
