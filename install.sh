#!/bin/bash

# Script de instalação do VirtTop
# Uso: sudo ./install.sh

set -e

# Cores
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Verifica se está executando como root
if [[ $EUID -ne 0 ]]; then
   echo -e "${RED}❌ Este script deve ser executado como root${NC}"
   echo "Use: sudo ./install.sh"
   exit 1
fi

echo -e "${GREEN}🚀 Instalando VirtTop...${NC}"
echo ""

# Verifica se Go está instalado
if ! command -v go &> /dev/null; then
    echo -e "${YELLOW}⚠️  Go não encontrado. Instalando...${NC}"
    
    GO_VERSION="1.21.5"
    GO_ARCH="linux-amd64"
    GO_TAR="go${GO_VERSION}.${GO_ARCH}.tar.gz"
    
    wget -q "https://go.dev/dl/${GO_TAR}" || {
        echo -e "${RED}❌ Erro ao baixar Go${NC}"
        exit 1
    }
    
    rm -rf /usr/local/go
    tar -C /usr/local -xzf "${GO_TAR}"
    rm "${GO_TAR}"
    
    # Adiciona ao PATH
    if ! grep -q "/usr/local/go/bin" /etc/profile; then
        echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile
    fi
    
    export PATH=$PATH:/usr/local/go/bin
    
    echo -e "${GREEN}✅ Go instalado com sucesso!${NC}"
fi

# Verifica versão do Go
GO_VERSION=$(go version | awk '{print $3}')
echo -e "${GREEN}📦 Usando $GO_VERSION${NC}"

# Verifica se libvirt está instalado
if ! command -v virsh &> /dev/null; then
    echo -e "${YELLOW}⚠️  virsh não encontrado. Instalando libvirt-clients...${NC}"
    apt-get update -qq
    apt-get install -y libvirt-clients qemu-kvm
    echo -e "${GREEN}✅ libvirt instalado!${NC}"
fi

# Compila o binário
echo -e "${GREEN}🔨 Compilando VirtTop...${NC}"
CGO_ENABLED=0 go build -ldflags="-s -w" -o virttop virttop.go || {
    echo -e "${RED}❌ Erro na compilação${NC}"
    exit 1
}

# Instala o binário
echo -e "${GREEN}📦 Instalando binário...${NC}"
cp virttop /usr/local/bin/
chmod +x /usr/local/bin/virttop

# Verifica instalação
if command -v virttop &> /dev/null; then
    echo -e "${GREEN}✅ VirtTop instalado com sucesso!${NC}"
    echo ""
    echo -e "${GREEN}Para usar:${NC}"
    echo "  sudo virttop"
    echo ""
    
    # Pergunta se quer instalar como serviço
    read -p "Deseja instalar como serviço systemd? (s/N) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Ss]$ ]]; then
        if [ -f "virttop.service" ]; then
            cp virttop.service /etc/systemd/system/
            systemctl daemon-reload
            systemctl enable virttop
            
            echo -e "${GREEN}✅ Serviço instalado!${NC}"
            echo ""
            echo "Comandos úteis:"
            echo "  sudo systemctl start virttop    - Iniciar"
            echo "  sudo systemctl stop virttop     - Parar"
            echo "  sudo systemctl status virttop   - Status"
            echo "  sudo journalctl -u virttop -f   - Ver logs"
        else
            echo -e "${YELLOW}⚠️  Arquivo virttop.service não encontrado${NC}"
        fi
    fi
else
    echo -e "${RED}❌ Erro na instalação${NC}"
    exit 1
fi

echo ""
echo -e "${GREEN}🎉 Instalação concluída!${NC}"
