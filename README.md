<div align="center">
  <img src="internal/app/assets/icon.png" alt="Ícone do Look News" width="180" />
  <h1>Look News</h1>
  <p>Seu leitor de notícias. Na barra de menus.</p>
  <p>
    <a href="https://look-news.clema.dev/#instalacao"><strong>Site oficial e downloads</strong></a>
    ·
    <a href="https://github.com/ClemilsonAzevedo/go-tray/releases/latest">Todas as versões</a>
  </p>
</div>

<p align="center">
  <img src="docs/assets/look-news-popover.png" alt="Tela principal do Look News aberta na barra de menus, com a lista de notícias" width="380" />
</p>

**Navegação:** [Instalar](#instalar) · [Primeiros passos](#primeiros-passos) · [Recursos](#recursos) · [Configuração](#configuração) · [Desenvolvimento](#desenvolvimento) · [Publicação](#publicação-de-releases)

## Instalar

### Windows 10/11 — instalação recomendada

Como o app ainda não tem um publicador verificado, o Windows pode identificá-lo como desconhecido. Recomendamos instalar pelo script do PowerShell: ele baixa o código-fonte e compila o app no computador, sem desativar nem contornar os avisos de segurança do Windows.

Requer Go `1.26.0` ou posterior, acesso à internet e um compilador C compatível com a arquitetura. Git é opcional, pois o script também pode baixar o código como ZIP. Baixe o script, confira seu conteúdo e execute-o:

```powershell
Invoke-WebRequest -Uri https://raw.githubusercontent.com/ClemilsonAzevedo/go-tray/main/install.ps1 -OutFile install.ps1
Get-Content .\install.ps1
.\install.ps1
```

- **x64:** GCC MINGW64 do [MSYS2](https://www.msys2.org/), pacote `mingw-w64-x86_64-gcc`, com `C:\msys64\mingw64\bin` no `PATH`.
- **ARM64:** toolchain LLVM-MinGW ARM64 das [releases do projeto](https://github.com/mstorsjo/llvm-mingw/releases), com `aarch64-w64-mingw32-clang.exe` no `PATH`.

O instalador compila para a arquitetura local, instala em `%LOCALAPPDATA%\Programs\Look News`, cria um atalho no menu Iniciar e abre o app. Não exige privilégios de administrador nem instala Go ou compiladores. Se a atualização falhar, tenta restaurar o executável e o atalho anteriores; preferências, fontes e dados do usuário são preservados.

**Outra opção para Windows:** baixe o `.zip` da arquitetura do computador, extraia `Look News.exe` e abra-o.

Para baixar os pacotes, acesse o [site oficial](https://look-news.clema.dev/#instalacao) ou as [Releases do GitHub](https://github.com/ClemilsonAzevedo/go-tray/releases/latest). Há versões para macOS Apple Silicon (`arm64`) e Intel (`x86_64`), além de Windows 10/11 (`amd64` e `arm64`); cada release contém `SHA256SUMS.txt` para verificar os arquivos.

### macOS — instalação recomendada

Recomendamos instalar pelo script, que compila o app no Mac. Requer Git, Go `1.26.0` ou posterior e as ferramentas de linha de comando do Xcode com Clang. Confira o [script](https://github.com/ClemilsonAzevedo/go-tray/blob/main/install.sh) antes de executá-lo:

```bash
curl -fsSL https://raw.githubusercontent.com/ClemilsonAzevedo/go-tray/main/install.sh | bash
```

O app é instalado em `/Applications` ou `~/Applications`; uma instalação existente só é substituída depois que a nova compilação estiver pronta. O app não é assinado nem notarizado. Se o macOS bloquear a primeira abertura, clique no app com o botão direito (ou `Control` + clique), escolha **Abrir** e confirme.

**Outra opção:** baixe o `.dmg` ou `.zip` correspondente ao processador do seu Mac pelas [Releases do GitHub](https://github.com/ClemilsonAzevedo/go-tray/releases/latest). No `.dmg`, arraste `Look News.app` para **Aplicativos**; se baixou o `.zip`, descompacte e mova o app para essa pasta. Depois, abra o app para ver o ícone na barra de menus. O aviso do macOS sobre app não assinado também pode aparecer nessa instalação.

## Primeiros passos

Clique no ícone do Look News na barra de menus do macOS ou na área de notificação do Windows. Use os botões do popover para atualizar as notícias ou abrir as configurações e gerenciar feeds RSS/Atom. As notícias abrem no navegador padrão; não há um leitor de artigos integrado.

No menu de contexto de uma notícia, é possível abri-la, copiar o link ou marcá-la como lida/não lida. Atalhos disponíveis:

| Ação | macOS | Windows |
| --- | --- | --- |
| Atualizar notícias | `⌘ R` | `Ctrl+R` |
| Abrir configurações | `⌘ ,` | `Ctrl+,` |
| Copiar o link da notícia em foco ou sob o ponteiro | `⌘ C` | `Ctrl+C` |
| Sair do Look News | `⌘ Q` | `Ctrl+Q` |
| Fechar o popover | `Esc` | `Esc` |

## Recursos

- Adicione ou remova feeds RSS/Atom; cada feed é validado antes de ser salvo.
- Veja título, fonte, horário e resumo; filtre notícias por categoria.
- Atualize manualmente ou aguarde a atualização periódica; uma cópia local permanece disponível se a API falhar.
- Acompanhe o tema claro ou escuro do sistema, aumente o texto e respeite a preferência por movimento reduzido.

As fontes, o estado de leitura, o tamanho do texto e a cópia local das notícias são mantidos nas preferências do app.

## Configuração

O app usa a [API de notícias](https://look-news-api.onrender.com). Gerencie os feeds nas configurações; não há variável de ambiente para as fontes. Para alterar a API ou o intervalo mínimo entre atualizações automáticas, defina:

| Variável | Padrão | Descrição |
| --- | --- | --- |
| `LOOK_NEWS_BACKEND_URL` | `https://look-news-api.onrender.com` | URL base da API de notícias. |
| `LOOK_NEWS_POLL_INTERVAL_MS` | `300000` (5 minutos) | Intervalo mínimo entre atualizações, em milissegundos. Valores inválidos ou não positivos usam o padrão. |

Consulte a [documentação Swagger](https://look-news-api.onrender.com/swagger) para ver a API.

## Desenvolvimento

Use Go `1.26.0` ou posterior. No macOS, instale também as ferramentas de linha de comando do Xcode com Clang. Para compilar no Windows, instale o compilador C da arquitetura desejada, descrito acima.

```bash
go mod download
go run ./cmd/look-news
```

Comandos úteis do Makefile:

| Comando | Ação |
| --- | --- |
| `make setup` | Baixa dependências e instala Air e a CLI do Fyne. |
| `make run` | Executa com hot reload (requer Air). |
| `make run-once` | Executa uma vez, sem hot reload. |
| `make test` | Executa os testes. |
| `make test-accessibility` | Executa os testes com a tag de acessibilidade. |
| `make verify` | Verifica dependências, analisa, testa com race detector e compila. |
| `make package-darwin` | Empacota para macOS (requer a CLI do Fyne). |
| `make package-windows` | Empacota para Windows (requer a CLI do Fyne e MinGW). |

Execute `make` para ver todos os comandos disponíveis.

### Publicação de releases

Pushes e merges em `main` passam pelas verificações antes da publicação automática. Quando todas passam e o commit verificado ainda é o mais recente da branch, a automação atualiza a tag diária e inicia a geração dos pacotes, sem exigir um commit manual de versão. Consulte o [guia de publicação](docs/releases.md) para conhecer as etapas, os artefatos e como acompanhar ou diagnosticar uma execução.
