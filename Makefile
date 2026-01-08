# Makefile para VirtTop

# Variáveis
BINARY_NAME=virttop
GO=go
BUILD_DIR=build
INSTALL_DIR=/usr/local/bin

# Flags de compilação
LDFLAGS=-ldflags="-s -w"
GCFLAGS=-gcflags="-trimpath"

.PHONY: all build clean install uninstall run test fmt vet help

all: build

# Compila o binário
build:
	@echo "🔨 Compilando $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@$(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .
	@echo "✅ Compilação concluída: $(BUILD_DIR)/$(BINARY_NAME)"

# Compila com otimizações máximas
release:
	@echo "🚀 Compilando versão de produção..."
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=0 $(GO) build -a $(LDFLAGS) $(GCFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .
	@echo "✅ Build de produção concluído"
	@ls -lh $(BUILD_DIR)/$(BINARY_NAME)

# Executa o programa
run: build
	@echo "▶️  Executando $(BINARY_NAME)..."
	@sudo $(BUILD_DIR)/$(BINARY_NAME)

# Instala o binário no sistema
install: build
	@echo "📦 Instalando $(BINARY_NAME) em $(INSTALL_DIR)..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_DIR)/
	@sudo chmod +x $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "✅ Instalado com sucesso!"
	@echo "💡 Execute com: sudo $(BINARY_NAME)"

# Remove o binário instalado
uninstall:
	@echo "🗑️  Removendo $(BINARY_NAME)..."
	@sudo rm -f $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "✅ Desinstalado com sucesso!"

# Limpa arquivos compilados
clean:
	@echo "🧹 Limpando arquivos de build..."
	@rm -rf $(BUILD_DIR)
	@$(GO) clean
	@echo "✅ Limpeza concluída!"

# Executa testes
test:
	@echo "🧪 Executando testes..."
	@$(GO) test -v ./...

# Formata o código
fmt:
	@echo "💅 Formatando código..."
	@$(GO) fmt ./...

# Verifica o código
vet:
	@echo "🔍 Verificando código..."
	@$(GO) vet ./...

# Verifica dependências
deps:
	@echo "📚 Verificando dependências..."
	@$(GO) mod verify
	@$(GO) mod tidy

# Compilação cross-platform
build-linux:
	@echo "🐧 Compilando para Linux AMD64..."
	@GOOS=linux GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 .

build-linux-arm:
	@echo "💪 Compilando para Linux ARM64..."
	@GOOS=linux GOARCH=arm64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 .

build-all: build-linux build-linux-arm
	@echo "✅ Todos os builds concluídos!"
	@ls -lh $(BUILD_DIR)/

# Mostra ajuda
help:
	@echo "📖 Comandos disponíveis:"
	@echo ""
	@echo "  make build          - Compila o binário"
	@echo "  make release        - Compila versão otimizada para produção"
	@echo "  make run            - Compila e executa (requer sudo)"
	@echo "  make install        - Instala em $(INSTALL_DIR)"
	@echo "  make uninstall      - Remove do sistema"
	@echo "  make clean          - Remove arquivos compilados"
	@echo "  make test           - Executa testes"
	@echo "  make fmt            - Formata o código"
	@echo "  make vet            - Verifica o código"
	@echo "  make deps           - Verifica dependências"
	@echo "  make build-all      - Compila para múltiplas plataformas"
	@echo "  make help           - Mostra esta ajuda"
	@echo ""
	@echo "💡 Dica: Execute 'make install' e depois use 'sudo virttop'"
