# heredoc-replace

[English](README.md) · [한국어](README.ko.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Português (Brasil)](README.pt-BR.md)

**Ein CLI zur Dateibearbeitung für Coding-Agenten wie Codex und Claude Code, die Dateien per Heredoc schreiben.** Übermittelt UTF-8-Anfragen aus einer Datei oder über die Standardeingabe, erhält Shell-Sonderzeichen unverändert und bearbeitet Zeilen anhand exakt übereinstimmender Originalzeilen. Läuft als einzelne ausführbare Datei unter Windows, macOS und Linux.

[Installieren](#installation) · [Beispiel ausführen](examples/demo/) · [Agenten integrieren](#integration-mit-agenten) · [Fehler melden](https://github.com/vp-k/heredoc-replace/issues/new?template=bug.yml)

<img src="docs/assets/demo-en.png" alt="heredoc-replace: write, patch, undo" width="960">

| Befehl | Funktion |
| --- | --- |
| `write` | Erstellt eine Datei. `--overwrite` ersetzt den gesamten Inhalt. |
| `patch` | Ersetzt die anhand des Originals exakt gefundenen Zeilen. |
| `undo` | Macht den letzten Schreibvorgang für dieselbe Datei rückgängig. |

Bei 24 Änderungen von ein oder zwei Zeilen in Dateien mit mindestens 300 Zeilen entfielen auf die `patch`-Anfrage und -Antwort höchstens **14,47 %** der Tokens einer vollständigen Heredoc-Neuschreibung mit demselben Ergebnis. Gemessen wurde mit einem öffentlichen BPE-Tokenizer. [Messmethode und Ergebnisse](tools/tokens/)

## Installation

**Homebrew (macOS und Linux)**

```sh
brew install vp-k/tap/heredoc-replace
```

**Scoop (Windows)**

```powershell
scoop bucket add heredoc-replace https://github.com/vp-k/heredoc-replace
scoop install heredoc-replace/heredoc-replace
```

**npm (Node.js 18 oder neuer)**

```sh
npm install -g heredoc-replace
```

Für die manuelle Installation lade das Archiv für dein System und deine CPU zusammen mit `SHA256SUMS` herunter. Prüfe den Hash, entpacke das Archiv, füge die ausführbare Datei zu PATH hinzu und rufe `heredoc-replace --version` auf. Zum Kompilieren aus dem Quellcode wird Go 1.25.5 benötigt. [GitHub Releases](https://github.com/vp-k/heredoc-replace/releases) · [Aus dem Quellcode bauen](README.md#build-from-source)

## Erste Änderung

Enthält `settings.txt` zweimal `timeout=30`, nimm `[worker]` in den Originalblock auf, um nur diesen Abschnitt zu bearbeiten. Speichere die UTF-8-Anfrage als `patch.request`. Führe die Befehle im Projekt mit der Zieldatei aus.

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

Das vollständige Beispiel zeigt `write → patch → undo` in einem temporären Projekt. [Beispiel für Bash und PowerShell](examples/demo/) · [Anfrageformat](docs/02_input_format_v1.md)

## Integration mit Agenten

`--agent` gibt das Schreibergebnis, die Syntaxprüfung und die nächste Aktion als einzelne JSON-Zeile aus. Kopiere die Originalzeilen samt Leerzeichen und Tabs in `OLD`. Bei `next_action=inspect-file` oder ausbleibender Antwort lies die Zieldatei erneut. Verwende für `undo` denselben Projektstamm, Benutzer und Statusordner wie beim Schreiben.

```json
{"status":"ok","command":"patch","path":"settings.txt","written":"yes","change":"modified","removed":1,"added":1,"check":"skipped","exit_code":0,"next_action":"done"}
```

[Integrationsanleitung](docs/06_agent_integration_v1.md)

## Kompatibilität und Tests

Erhält BOM und Zeilenenden von UTF-8-Textdateien. Ziel und Statusordner benötigen unterstützte Volumes: lokales NTFS unter Windows, lokales APFS oder HFS+ unter macOS und ext2–4, XFS, Btrfs oder tmpfs unter Linux.

Die Basis- und Langzeittests waren unter Windows, Linux und macOS erfolgreich. Das älteste geprüfte Windows-AMD64-System war Windows 10 22H2 Build 19045 mit lokalem NTFS. Codex und Claude Code lösten jeweils vier Aufgaben zur Dateibearbeitung per CLI. [Tests nach Plattform](docs/10_release_verification_2026-12-05.md) · [Auswertung für Codex und Claude Code](docs/08_agent_evaluation_2026-12-05.md)

## Lizenz

[MIT](LICENSE) · [Lizenzhinweis zu golang.org/x/sys](third_party/x-sys-LICENSE)
