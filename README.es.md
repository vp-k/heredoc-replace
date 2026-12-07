# heredoc-replace

[English](README.md) · [한국어](README.ko.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Português (Brasil)](README.pt-BR.md)

**Una CLI de edición de archivos para agentes como Codex y Claude Code que escriben mediante heredocs.** Envía solicitudes UTF-8 por archivo o por la entrada estándar, conserva los caracteres especiales del shell y modifica solo las líneas que coinciden exactamente con el original. Funciona como un único ejecutable en Windows, macOS y Linux.

[Instalar](#instalación) · [Probar el ejemplo](examples/demo/) · [Integrar un agente](#integración-con-agentes) · [Informar de un error](https://github.com/vp-k/heredoc-replace/issues/new?template=bug.yml)

<img src="docs/assets/demo-en.png" alt="heredoc-replace: write, patch, undo" width="960">

| Comando | Qué hace |
| --- | --- |
| `write` | Crea un archivo. Usa `--overwrite` para sustituir todo su contenido. |
| `patch` | Sustituye las líneas que coinciden exactamente con el original. |
| `undo` | Revierte la escritura más reciente en el mismo archivo. |

En 24 ediciones de una o dos líneas en archivos de al menos 300 líneas, la solicitud y la respuesta de `patch` usaron como máximo el **14,47 %** de los tokens de una reescritura completa equivalente con heredoc, medidos con un tokenizador BPE público. [Método y resultados](tools/tokens/)

## Instalación

**Homebrew (macOS y Linux)**

```sh
brew install vp-k/tap/heredoc-replace
```

**Scoop (Windows)**

```powershell
scoop bucket add heredoc-replace https://github.com/vp-k/heredoc-replace
scoop install heredoc-replace/heredoc-replace
```

**npm (Node.js 18 o posterior)**

```sh
npm install -g heredoc-replace
```

Para instalar de forma manual, descarga el archivo para tu sistema y procesador junto con `SHA256SUMS`. Comprueba el hash, descomprime el archivo, añade el ejecutable al PATH y ejecuta `heredoc-replace --version`. Para compilar el código fuente se requiere Go 1.25.5. [GitHub Releases](https://github.com/vp-k/heredoc-replace/releases) · [Compilar desde el código fuente](README.md#build-from-source)

## Primera edición

Si `settings.txt` contiene dos líneas `timeout=30`, incluye `[worker]` en el bloque original para modificar solo esa sección. Guarda la solicitud como `patch.request` en UTF-8 y ejecuta los comandos desde el proyecto que contiene el archivo.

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

El ejemplo completo ejecuta `write → patch → undo` en un proyecto temporal. [Ejemplo para Bash y PowerShell](examples/demo/) · [Formato de solicitud](docs/02_input_format_v1.md)

## Integración con agentes

`--agent` devuelve en una línea JSON el resultado de la escritura, la comprobación de sintaxis y la siguiente acción. Copia las líneas originales en `OLD` con sus espacios y tabulaciones. Si aparece `next_action=inspect-file` o no llega una respuesta, vuelve a leer el archivo antes de actuar. Para `undo`, usa la misma raíz, el mismo usuario y el mismo directorio de estado.

```json
{"status":"ok","command":"patch","path":"settings.txt","written":"yes","change":"modified","removed":1,"added":1,"check":"skipped","exit_code":0,"next_action":"done"}
```

[Guía de integración](docs/06_agent_integration_v1.md)

## Compatibilidad y verificación

Conserva el BOM y los finales de línea de los archivos UTF-8. El archivo y el estado deben estar en volúmenes compatibles: NTFS local en Windows, APFS o HFS+ locales en macOS y ext2–4, XFS, Btrfs o tmpfs en Linux.

Las pruebas básicas y de larga duración pasaron en Windows, Linux y macOS. El entorno Windows AMD64 más antiguo verificado fue Windows 10 22H2, compilación 19045, en un volumen NTFS local. Codex y Claude Code completaron cuatro tareas de edición por CLI cada uno. [Verificación por plataforma](docs/10_release_verification_2026-12-05.md) · [Evaluación de Codex y Claude Code](docs/08_agent_evaluation_2026-12-05.md)

## Licencia

[MIT](LICENSE) · [Aviso de golang.org/x/sys](third_party/x-sys-LICENSE)
