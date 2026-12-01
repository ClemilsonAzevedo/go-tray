<div align="center">
  <img src="internal/app/assets/icon.png" alt="Ícone do Look News" width="180" />
  <h1>Look News</h1>
  <p>Suas notícias RSS em um popover na barra de menus do macOS.</p>
</div>

<p align="center">
  <img src="docs/assets/100b8.png" alt="Tela principal do Look News aberta na barra de menus, com a lista de notícias" width="380" />
</p>

## O que o app oferece

- Reúne notícias de feeds RSS e Atom em uma janela compacta na barra de menus.
- Permite adicionar e remover fontes nas configurações; cada feed é validado antes de ser salvo.
- Mostra título, fonte, horário e resumo. Selecionar uma notícia abre o link no navegador padrão.
- No menu de contexto da notícia, é possível copiar o link ou alternar entre lida e não lida.
- Atualiza manualmente ou de forma periódica e mantém um retrato local das notícias para exibir se a API estiver indisponível.
- Usa o cache HTTP e os cabeçalhos de cache da API para evitar solicitações desnecessárias.
- Acompanha a aparência clara ou escura do macOS, oferece texto maior e respeita a preferência do sistema por movimento reduzido.

As fontes, o estado de leitura, a opção de texto maior e o retrato de notícias são guardados nas preferências locais do app. O Look News não inclui um leitor de artigos: as notícias são abertas no navegador.

## Instalação

### Pelo Terminal (macOS)

Execute este comando no Terminal. O instalador verifica os pré-requisitos antes de alterar o app instalado:

```bash
curl -fsSL https://raw.githubusercontent.com/ClemilsonAzevedo/go-tray/main/install.sh | bash
```

São necessários Git, Go `1.26.0` ou posterior e as ferramentas de linha de comando do Xcode com o compilador Clang. Se faltar algum requisito, o instalador informa como obtê-lo e encerra sem alterar o app instalado. Se o clone do Git falhar, ele tenta baixar o código-fonte como arquivo; se a conexão ou o DNS também impedirem esse acesso, a instalação termina sem remover a versão existente. Com os requisitos atendidos, compila e abre o app, instalando-o em `/Applications` ou em `~/Applications` se a pasta do sistema não puder ser gravada. Uma versão anterior só é substituída depois que a nova compilação está pronta. Não é necessária uma conta de desenvolvedor Apple.

### Instalação manual

1. Baixe na página de [Releases](https://github.com/ClemilsonAzevedo/go-tray/releases) o pacote `arm64` (Apple Silicon) ou `x86_64` (Intel).
2. Abra o `.dmg` e arraste `Look News.app` para **Aplicativos**, ou descompacte o `.zip` e mova o app para a mesma pasta.
3. Abra o Look News; o ícone aparecerá na barra de menus.

Cada release inclui builds nativos para Apple Silicon (`arm64`) e Intel (`x86_64`), nos formatos `.dmg` e `.zip`, além de `SHA256SUMS.txt` para conferir os arquivos.

Como o app não é assinado nem notarizado, o macOS pode exibir um aviso na primeira abertura. Se isso acontecer, clique no app com o botão direito (ou `Control` + clique), escolha **Abrir** e confirme.

## Uso

Clique no ícone do Look News na barra de menus para abrir as notícias. Os botões no topo permitem atualizar a lista ou abrir as configurações; no rodapé, o botão de informação abre a janela **Sobre**. Nas configurações, gerencie fontes RSS/Atom, aumente o texto ou encerre o app.

Na lista, use o menu de contexto de uma notícia para abrir no navegador, copiar o link ou alterar o estado de leitura. O popover também oferece estes atalhos no macOS:

| Atalho | Ação |
| --- | --- |
| `⌘ R` | Atualizar notícias |
| `⌘ ,` | Abrir configurações |
| `⌘ C` | Copiar o link da notícia em foco ou sob o ponteiro |
| `⌘ Q` | Sair do Look News |
| `Esc` | Fechar o popover |

## Configuração

O app usa a [API de produção](https://look-news-api.onrender.com) por padrão. Consulte a [documentação Swagger](https://look-news-api.onrender.com/swagger) para conhecer a API.

| Variável | Padrão | Descrição |
| --- | --- | --- |
| `LOOK_NEWS_BACKEND_URL` | [`https://look-news-api.onrender.com`](https://look-news-api.onrender.com) | URL base da API de notícias. |
| `LOOK_NEWS_POLL_INTERVAL_MS` | `300000` (5 minutos) | Intervalo mínimo entre atualizações automáticas, em milissegundos. Valores inválidos ou não positivos usam o padrão. |

As fontes são gerenciadas dentro do app; não há uma variável de ambiente para a lista de feeds.

## Desenvolvimento

Requer Go `1.26.0` ou posterior e, no macOS, as ferramentas de linha de comando do Xcode. O `make` facilita as tarefas comuns:

```bash
make setup       # baixa dependências e instala Air e a CLI do Fyne
make run         # executa com hot reload
make run-once    # executa uma vez, sem hot reload
```

Para validar ou empacotar:

```bash
make test
make test-accessibility
make verify
make package-darwin
```

Para ver todos os comandos disponíveis, execute `make`. Também é possível iniciar o app diretamente com Go:

```bash
go mod download
go run ./cmd/look-news
```

O pacote de release para macOS pode ser gerado com `make package-darwin`. Como alternativa, instale a CLI do Fyne e execute:

```bash
go install fyne.io/tools/cmd/fyne@latest
cd cmd/look-news
fyne package -release
```

O bundle `Look News.app` será gerado em `cmd/look-news`.