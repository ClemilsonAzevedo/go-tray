.DEFAULT_GOAL := help

APP_NAME       ?= look-news
MAIN_PACKAGE   ?= ./cmd/look-news
BIN_DIR        ?= bin
TMP_DIR        ?= tmp
COVERAGE_FILE  ?= coverage.out
ICON           ?= internal/app/assets/icon.png
WINDOWS_ICON   ?= internal/app/assets/windows-icon.png
AIR            ?= air
FYNE           ?= fyne

ifeq ($(OS),Windows_NT)
SHELL := cmd.exe
EXE_SUFFIX := .exe
AIR_CONFIG ?= .air.windows.toml
MAKE_DIRECTORY = if not exist "$(1)" mkdir "$(1)"
CHANGE_DIRECTORY = cd /d
else
SHELL := /bin/sh
EXE_SUFFIX :=
AIR_CONFIG ?= .air.toml
MAKE_DIRECTORY = mkdir -p "$(1)"
CHANGE_DIRECTORY = cd
endif

BIN ?= $(BIN_DIR)/$(APP_NAME)$(EXE_SUFFIX)

.PHONY: help setup tools install-air install-fyne require-fyne run run-once build build-release \
	test test-accessibility test-race cover cover-html vet fmt tidy tidy-check check verify \
	package package-darwin package-linux package-windows package-all install-app clean

##@ Look News · comandos

help: ## Mostra esta lista de comandos
	@echo Look News - comandos disponiveis
	@echo Uso: make comando
	@echo Desenvolvimento
	@echo   setup                Prepara dependencias e ferramentas
	@echo   run                  Executa com hot reload
	@echo   run-once             Executa uma vez
	@echo   build                Compila o binario local
	@echo Qualidade
	@echo   test                 Executa os testes
	@echo   test-accessibility   Executa os testes de acessibilidade
	@echo   test-race            Executa os testes com detector de corrida
	@echo   cover                Executa os testes com cobertura
	@echo   cover-html           Gera e abre o relatorio HTML de cobertura
	@echo   vet                  Executa go vet
	@echo   fmt                  Formata o codigo Go
	@echo   verify               Executa as verificacoes completas
	@echo Empacotamento
	@echo   package              Empacota para o sistema atual
	@echo   package-darwin       Empacota para macOS
	@echo   package-linux        Empacota para Linux
	@echo   package-windows      Empacota para Windows
	@echo   install-app          Instala usando a CLI do Fyne
	@echo Limpeza
	@echo   clean                Remove binarios e relatorios gerados

setup: tools ## Prepara dependências Go e ferramentas de desenvolvimento
	go mod download

tools: install-air install-fyne ## Instala Air (hot reload) e a CLI do Fyne

install-air: ## Instala a ferramenta Air para desenvolvimento com hot reload
	go install github.com/air-verse/air@latest

install-fyne: ## Instala a CLI usada para empacotar aplicações Fyne
	go install fyne.io/tools/cmd/fyne@latest

##@ Desenvolvimento

run: ## Executa o Look News com hot reload (requer Air; use make install-air)
ifeq ($(OS),Windows_NT)
	@where.exe $(AIR) >NUL 2>&1 || (echo Air nao encontrado. Execute: make install-air 1>&2 & exit /b 1)
	"$(AIR)" -c "$(AIR_CONFIG)"
else
	@command -v "$(AIR)" >/dev/null 2>&1 || { printf 'Air nao encontrado. Execute: make install-air\n' >&2; exit 1; }
	"$(AIR)" -c "$(AIR_CONFIG)"
endif

run-once: ## Executa uma vez, diretamente com go run
	go run $(MAIN_PACKAGE)

build: ## Compila o binário local em $(BIN)
	@$(call MAKE_DIRECTORY,$(BIN_DIR))
	go build -o "$(BIN)" "$(MAIN_PACKAGE)"

build-release: ## Compila um binário otimizado e sem símbolos de depuração
	@$(call MAKE_DIRECTORY,$(BIN_DIR))
	go build -trimpath -ldflags="-s -w" -o "$(BIN)" "$(MAIN_PACKAGE)"

##@ Qualidade

test: ## Executa os testes de todos os pacotes
	go test ./...

test-accessibility: ## Executa os testes com a implementação inicial de acessibilidade do Fyne
	go test -tags accessibility ./...

test-race: ## Executa os testes com o detector de condições de corrida
	go test -race ./...

cover: ## Executa os testes com cobertura e mostra o resumo
	go test -coverprofile="$(COVERAGE_FILE)" ./...
	go tool cover -func="$(COVERAGE_FILE)"

cover-html: cover ## Gera e abre o relatório HTML de cobertura
	@$(call MAKE_DIRECTORY,$(TMP_DIR))
	go tool cover -html="$(COVERAGE_FILE)" -o "$(TMP_DIR)/coverage.html"
ifeq ($(OS),Windows_NT)
	start "" "$(TMP_DIR)/coverage.html"
else ifeq ($(shell uname -s),Darwin)
	open "$(TMP_DIR)/coverage.html"
else
	xdg-open "$(TMP_DIR)/coverage.html"
endif

vet: ## Analisa os pacotes com go vet
	go vet ./...

fmt: ## Formata o código Go
	go fmt ./...

tidy: ## Sincroniza go.mod e go.sum com as dependências usadas
	go mod tidy

tidy-check: ## Confere se go.mod e go.sum já estão atualizados, sem alterá-los
	go mod tidy -diff

check: fmt vet test ## Formata, analisa e testa o projeto

verify: tidy-check vet test-race ## Validação completa antes de compartilhar ou publicar
	go build ./...

##@ Empacotamento (Fyne)

require-fyne:
ifeq ($(OS),Windows_NT)
	@where.exe $(FYNE) >NUL 2>&1 || (echo CLI do Fyne nao encontrada. Execute: make install-fyne 1>&2 & exit /b 1)
else
	@command -v "$(FYNE)" >/dev/null 2>&1 || { printf 'CLI do Fyne nao encontrada. Execute: make install-fyne\n' >&2; exit 1; }
endif

package: require-fyne ## Empacota para o sistema atual (personalize com ICON=caminho/icone.png)
	$(CHANGE_DIRECTORY) "$(MAIN_PACKAGE)" && "$(FYNE)" package -icon "$(abspath $(ICON))" -release

package-darwin: require-fyne ## Gera o pacote para macOS
	$(CHANGE_DIRECTORY) "$(MAIN_PACKAGE)" && "$(FYNE)" package -os darwin -icon "$(abspath $(ICON))" -release

package-linux: require-fyne ## Gera o pacote para Linux (requer toolchain compatível)
	$(CHANGE_DIRECTORY) "$(MAIN_PACKAGE)" && "$(FYNE)" package -os linux -icon "$(abspath $(ICON))" -release

package-windows: require-fyne ## Gera o pacote para Windows (requer toolchain compatível)
	$(CHANGE_DIRECTORY) "$(MAIN_PACKAGE)" && "$(FYNE)" package -os windows -icon "$(abspath $(WINDOWS_ICON))" -release

package-all: package-darwin package-linux package-windows ## Tenta empacotar para macOS, Linux e Windows

install-app: require-fyne ## Instala o Look News no sistema atual com a CLI do Fyne
	$(CHANGE_DIRECTORY) "$(MAIN_PACKAGE)" && "$(FYNE)" install -icon "$(abspath $(ICON))"

##@ Limpeza

clean: ## Remove binários e relatórios gerados pelo projeto
ifeq ($(OS),Windows_NT)
	@if exist "$(BIN)" del /Q "$(BIN)"
	@if exist "$(TMP_DIR)/$(APP_NAME)" del /Q "$(TMP_DIR)/$(APP_NAME)"
	@if exist "$(TMP_DIR)/$(APP_NAME).exe" del /Q "$(TMP_DIR)/$(APP_NAME).exe"
	@if exist "$(COVERAGE_FILE)" del /Q "$(COVERAGE_FILE)"
	@if exist "$(TMP_DIR)/air-build-errors.log" del /Q "$(TMP_DIR)/air-build-errors.log"
	@if exist "$(TMP_DIR)/coverage.html" del /Q "$(TMP_DIR)/coverage.html"
	@if exist "$(APP_NAME).exe" del /Q "$(APP_NAME).exe"
	@if exist "$(APP_NAME).tar.gz" del /Q "$(APP_NAME).tar.gz"

else
	rm -f "$(BIN)" "$(TMP_DIR)/$(APP_NAME)" "$(COVERAGE_FILE)" "$(TMP_DIR)/air-build-errors.log" "$(TMP_DIR)/coverage.html"
	rm -rf "Look News.app"
	rm -f "$(APP_NAME).exe" "$(APP_NAME).tar.gz"
endif