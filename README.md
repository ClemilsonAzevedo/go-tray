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
  <img src="docs/assets/100b8.png" alt="Tela principal do Look News aberta na barra de menus, com a lista de notícias" width="380" />
</p>

## Sobre o Look News

O Look News reúne notícias de feeds RSS e Atom em um popover na barra de menus do macOS. O aplicativo é desenvolvido em Go com Fyne; os links das notícias são abertos no navegador padrão — não há um leitor de artigos integrado.

## Recursos

- Reúne notícias de feeds RSS e Atom em uma janela compacta na barra de menus.
- Adicione e remova fontes nas configurações; o app valida cada feed antes de salvá-lo.
- Veja título, fonte, horário e resumo; abra a notícia no navegador ou copie seu link.
- Marque notícias como lidas ou não lidas pelo menu de contexto.
- Atualize manualmente ou aguarde a atualização periódica. Uma cópia local das notícias permanece disponível quando a API está indisponível.
- Acompanhe a aparência clara ou escura do sistema, aumente o texto e respeite a preferência por movimento reduzido.

As fontes, o estado de leitura, a opção de texto maior e a cópia local das notícias são armazenados nas preferências do app.

## Baixar e instalar

O [site oficial](https://look-news.clema.dev/#instalacao) é o ponto de partida para baixar o Look News. As versões publicadas estão nas [Releases do GitHub](https://github.com/ClemilsonAzevedo/go-tray/releases/latest) e incluem pacotes para macOS Apple Silicon (`arm64`) e Intel (`x86_64`), nos formatos `.dmg` e `.zip`, além do arquivo `SHA256SUMS.txt` para conferir os downloads.

### Instalação manual

1. Baixe na página de [Releases](https://github.com/ClemilsonAzevedo/go-tray/releases/latest) o `.dmg` ou `.zip` correspondente ao processador do seu Mac.
2. Abra o `.dmg` e arraste `Look News.app` para **Aplicativos**. Se baixou o `.zip`, descompacte-o e mova o app para essa pasta.
3. Abra o Look News; o ícone aparecerá na barra de menus.

O app não é assinado nem notarizado. Se o macOS bloquear a primeira abertura, clique no app com o botão direito (ou `Control` + clique), escolha **Abrir** e confirme.

### Instalar pelo Terminal

O instalador oficial compila o app no seu Mac. Antes de executá-lo, confira o [script de instalação](https://github.com/ClemilsonAzevedo/go-tray/blob/main/install.sh). São necessários macOS, Git, Go `1.26.0` ou posterior e as ferramentas de linha de comando do Xcode com o compilador Clang.

```bash
curl -fsSL https://raw.githubusercontent.com/ClemilsonAzevedo/go-tray/main/install.sh | bash
```

O instalador verifica os requisitos antes de começar e instala em `/Applications` ou em `~/Applications`, conforme as permissões. Se já houver uma versão instalada, ela é preservada até que a nova compilação esteja pronta.

## Usar o aplicativo

Clique no ícone do Look News na barra de menus para abrir as notícias. Use os botões do popover para atualizar a lista ou abrir as configurações; nas configurações, gerencie feeds RSS/Atom e aumente o texto.

No menu de contexto de uma notícia, você pode abri-la no navegador, copiar o link ou alterar o estado de leitura. No macOS, estes atalhos ficam disponíveis:

| Atalho | Ação |
| --- | --- |
| `⌘ R` | Atualizar notícias |
| `⌘ ,` | Abrir configurações |
| `⌘ C` | Copiar o link da notícia em foco ou sob o ponteiro |
| `⌘ Q` | Sair do Look News |
| `Esc` | Fechar o popover |

## Configuração avançada

O app usa a [API de notícias](https://look-news-api.onrender.com) por padrão. A lista de feeds é gerenciada nas configurações do aplicativo; não há uma variável de ambiente para as fontes. Para alterar a API ou o intervalo mínimo entre atualizações automáticas, defina:

| Variável | Padrão | Descrição |
| --- | --- | --- |
| `LOOK_NEWS_BACKEND_URL` | [`https://look-news-api.onrender.com`](https://look-news-api.onrender.com) | URL base da API de notícias. |
| `LOOK_NEWS_POLL_INTERVAL_MS` | `300000` (5 minutos) | Intervalo mínimo entre atualizações automáticas, em milissegundos. Valores inválidos ou não positivos usam o padrão. |

Consulte a [documentação Swagger](https://look-news-api.onrender.com/swagger) para ver a API.

## Desenvolvimento

Para executar o projeto, use Go `1.26.0` ou posterior. No macOS, também são necessárias as ferramentas de linha de comando do Xcode com Clang.

```bash
go mod download
go run ./cmd/look-news
```

O Makefile oferece atalhos para preparar as ferramentas, usar hot reload, testar e empacotar:

```bash
make setup               # baixa dependências e instala Air e a CLI do Fyne
make run                 # executa com hot reload (requer Air)
make run-once            # executa uma vez, sem hot reload
make test                # roda os testes
make test-accessibility  # roda os testes com a tag de acessibilidade
make verify              # verifica dependências, analisa, testa com race detector e compila
make package-darwin      # empacota para macOS (requer a CLI do Fyne)
```

Execute `make` para ver todos os comandos disponíveis. As releases oficiais são para macOS, com builds para Apple Silicon e Intel.