# 🚀 Quick Start - VirtTop

## Instalação Rápida (Recomendado)

```bash
# Clonar ou baixar os arquivos
cd virttop/

# Executar script de instalação
sudo ./install.sh

# Usar
sudo virttop
```

## Instalação Manual

### 1. Instalar Go (se necessário)
```bash
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

### 2. Compilar
```bash
# Build simples
go build -o virttop virttop.go

# Build otimizado (recomendado)
make release

# Ou manualmente:
CGO_ENABLED=0 go build -ldflags="-s -w" -o virttop virttop.go
```

### 3. Executar
```bash
# Diretamente
sudo ./virttop

# Ou instalar no sistema
sudo make install
sudo virttop
```

## Uso com Makefile

```bash
# Ver todas as opções
make help

# Comandos mais usados
make build          # Compila
make run            # Compila e executa (requer sudo)
make install        # Instala no sistema
make clean          # Limpa arquivos compilados
make test           # Executa testes
```

## Troubleshooting

### Problema: "command not found: virsh"
```bash
sudo apt-get update
sudo apt-get install libvirt-clients qemu-kvm
```

### Problema: "permission denied"
```bash
# Opção 1: Executar com sudo
sudo virttop

# Opção 2: Adicionar usuário ao grupo libvirt
sudo usermod -a -G libvirt $USER
newgrp libvirt
./virttop
```

### Problema: "cannot open /var/run/libvirt/qemu/*.pid"
```bash
# Verificar se libvirtd está rodando
sudo systemctl status libvirtd
sudo systemctl start libvirtd

# Verificar se existem VMs rodando
virsh list
```

## Teclas de Atalho

- `Ctrl+C` - Sair do programa

## Próximos Passos

1. **Personalizar**: Edite `virttop.go` para adicionar métricas
2. **Automatizar**: Use `virttop.service` para rodar como serviço
3. **Integrar**: Adicione export para Prometheus/Grafana
4. **Expandir**: Veja `ANALISE.md` para ideias de melhorias

## Recursos

- 📖 **README.md** - Documentação completa
- 📊 **ANALISE.md** - Análise técnica detalhada
- 🧪 **virttop_test.go** - Exemplos de testes
- 🔧 **Makefile** - Automação de build

## Exemplos de Uso

### Monitoramento básico
```bash
sudo virttop
```

### Como serviço systemd
```bash
sudo cp virttop.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable virttop
sudo systemctl start virttop

# Ver logs
sudo journalctl -u virttop -f
```

### Desenvolvimento
```bash
# Executar testes
go test -v

# Ver coverage
go test -cover

# Benchmark
go test -bench=.

# Formatar código
go fmt ./...
```

## Performance Tips

1. **Compilação otimizada**: Use `make release`
2. **Binário estático**: CGO_ENABLED=0 para máxima portabilidade
3. **Profiling**: Use `go tool pprof` se necessário

## Contribuindo

1. Fork o projeto
2. Crie uma branch para sua feature
3. Adicione testes
4. Envie um pull request

## Suporte

- 🐛 Issues: Reporte bugs e sugestões
- 💬 Discussões: Compartilhe experiências
- 📚 Wiki: Documentação adicional

---

**Desenvolvido com ❤️ em Go**
