# heredoc-replace

[English](README.md) · [한국어](README.ko.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Português (Brasil)](README.pt-BR.md)

**Uma CLI de edição de arquivos para agentes como Codex e Claude Code que escrevem arquivos com heredocs.** Envie solicitações UTF-8 por arquivo ou pela entrada padrão, preserve os caracteres especiais do shell e altere somente as linhas que correspondem exatamente ao texto original. Funciona como um único executável no Windows, macOS e Linux.

[Instalar](#instalação) · [Executar a demonstração](examples/demo/) · [Integrar um agente](#integração-com-agentes) · [Relatar um erro](https://github.com/vp-k/heredoc-replace/issues/new?template=bug.yml)

<img src="docs/assets/demo-en.png" alt="heredoc-replace: write, patch, undo" width="960">

| Comando | O que faz |
| --- | --- |
| `write` | Cria um arquivo. Use `--overwrite` para substituir todo o conteúdo. |
| `patch` | Substitui as linhas correspondentes ao texto original. |
| `undo` | Desfaz a escrita mais recente no mesmo arquivo. |

Em 24 edições de uma ou duas linhas em arquivos com pelo menos 300 linhas, a solicitação e a resposta de `patch` usaram no máximo **14,47 %** dos tokens de uma reescrita completa equivalente com heredoc. A medição usa um tokenizador BPE público. [Método e resultados](tools/tokens/)

## Instalação

**Homebrew (macOS e Linux)**

```sh
brew install vp-k/tap/heredoc-replace
```

**Scoop (Windows)**

```powershell
scoop bucket add heredoc-replace https://github.com/vp-k/heredoc-replace
scoop install heredoc-replace/heredoc-replace
```

**npm (Node.js 18 ou posterior)**

```sh
npm install -g heredoc-replace
```

Para instalar manualmente, baixe o arquivo para seu sistema e processador junto com `SHA256SUMS`. Confira o hash, extraia o executável, adicione-o ao PATH e execute `heredoc-replace --version`. Para compilar o código-fonte, use Go 1.25.5. [GitHub Releases](https://github.com/vp-k/heredoc-replace/releases) · [Compilar a partir do código-fonte](README.md#build-from-source)

## Primeira edição

Se `settings.txt` tiver duas linhas `timeout=30`, inclua `[worker]` no trecho original para alterar apenas essa seção. Salve a solicitação em UTF-8 como `patch.request` e execute os comandos no projeto que contém o arquivo.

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

A demonstração executa `write → patch → undo` em um projeto temporário. [Demonstração para Bash e PowerShell](examples/demo/) · [Formato da solicitação](docs/02_input_format_v1.md)

## Integração com agentes

`--agent` retorna em uma linha JSON o resultado da escrita, a verificação de sintaxe e a próxima ação. Copie as linhas originais para `OLD` com os mesmos espaços e tabulações. Se receber `next_action=inspect-file` ou não houver resposta, releia o arquivo antes de agir. Para `undo`, use a mesma raiz do projeto, o mesmo usuário e o mesmo diretório de estado.

```json
{"status":"ok","command":"patch","path":"settings.txt","written":"yes","change":"modified","removed":1,"added":1,"check":"skipped","exit_code":0,"next_action":"done"}
```

[Guia de integração](docs/06_agent_integration_v1.md)

## Compatibilidade e verificação

Preserva o BOM e as quebras de linha dos arquivos UTF-8. O arquivo e o estado precisam usar volumes compatíveis: NTFS local no Windows, APFS ou HFS+ locais no macOS e ext2–4, XFS, Btrfs ou tmpfs no Linux.

Os testes básicos e de longa duração passaram no Windows, Linux e macOS. O ambiente Windows AMD64 mais antigo verificado foi o Windows 10 22H2, compilação 19045, em NTFS local. Codex e Claude Code completaram quatro tarefas de edição com a CLI cada um. [Verificação por plataforma](docs/10_release_verification_2026-12-05.md) · [Avaliação do Codex e do Claude Code](docs/08_agent_evaluation_2026-12-05.md)

## Licença

[MIT](LICENSE) · [Aviso de licença de golang.org/x/sys](third_party/x-sys-LICENSE)
