
# Nome do binário que será gerado e instalado
BINARY_NAME := dev

# Diretório onde o binário será instalado.
# Ordem de prioridade:
#   1. GOBIN (se definido no ambiente)
#   2. $(GOPATH)/bin (comportamento padrão do `go install`)
#   3. Fallback para ~/.local/bin (caso GOPATH não esteja no PATH)
INSTALL_DIR ?= $(shell go env GOBIN)
ifeq ($(INSTALL_DIR),)
    INSTALL_DIR := $(shell go env GOPATH)/bin
endif

# Alvos disponíveis
.PHONY: build install update uninstall clean help

## build: compila o binário na pasta atual do projeto
build:
	go build -o $(BINARY_NAME) .

## install: compila e copia o binário para INSTALL_DIR
install: build
	@mkdir -p $(INSTALL_DIR)
	@cp $(BINARY_NAME) $(INSTALL_DIR)/$(BINARY_NAME)
	@chmod 755 $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "✅ '$(BINARY_NAME)' instalado em $(INSTALL_DIR)/$(BINARY_NAME)"
	@case ":$$PATH:" in \
		*:"$(INSTALL_DIR)":*) ;; \
		*) echo "⚠️  Aviso: $(INSTALL_DIR) não está no seu PATH.";; \
	esac

## update: recompila e reinstala (sobrescreve a versão anterior)
update: install

## uninstall: remove o binário do INSTALL_DIR
uninstall:
	@rm -f $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "🗑️  '$(BINARY_NAME)' removido de $(INSTALL_DIR)"

## clean: remove o binário local gerado pelo build
clean:
	@rm -f $(BINARY_NAME)

## help: mostra esta ajuda
help:
	@echo "Uso:"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  make /'
