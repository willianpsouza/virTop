package main

import (
	"testing"
	"time"
)

// TestCalculateDeltas testa o cálculo de deltas entre medições
func TestCalculateDeltas(t *testing.T) {
	tests := []struct {
		name     string
		old      *VMStats
		new      *VMStats
		duration time.Duration
		wantIOPS float64
	}{
		{
			name: "calculo simples de IOPS",
			old: &VMStats{
				ReadRequests:  100,
				WriteRequests: 50,
				LastUpdate:    time.Now().Add(-time.Second),
			},
			new: &VMStats{
				ReadRequests:  200,
				WriteRequests: 150,
				LastUpdate:    time.Now(),
			},
			duration: time.Second,
			wantIOPS: 100, // 100 reads/s
		},
		{
			name: "sem medição anterior",
			old:  nil,
			new: &VMStats{
				ReadRequests: 100,
				LastUpdate:   time.Now(),
			},
			duration: time.Second,
			wantIOPS: 0,
		},
		{
			name: "delta zero",
			old: &VMStats{
				ReadRequests: 100,
				LastUpdate:   time.Now().Add(-time.Second),
			},
			new: &VMStats{
				ReadRequests: 100,
				LastUpdate:   time.Now(),
			},
			duration: time.Second,
			wantIOPS: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deltas := calculateDeltas(tt.old, tt.new)

			if tt.old != nil {
				// Verifica se o IOPS está dentro de uma margem razoável
				if deltas.ReadIOPS < tt.wantIOPS-10 || deltas.ReadIOPS > tt.wantIOPS+10 {
					t.Errorf("ReadIOPS = %.2f, esperado aproximadamente %.2f", deltas.ReadIOPS, tt.wantIOPS)
				}
			}
		})
	}
}

// TestColorize testa a função de colorização
func TestColorize(t *testing.T) {
	tests := []struct {
		name            string
		value           float64
		thresholdWarn   float64
		thresholdDanger float64
		wantColor       string
	}{
		{
			name:            "valor normal (verde)",
			value:           30,
			thresholdWarn:   50,
			thresholdDanger: 100,
			wantColor:       ColorGreen,
		},
		{
			name:            "valor warning (amarelo)",
			value:           75,
			thresholdWarn:   50,
			thresholdDanger: 100,
			wantColor:       ColorYellow,
		},
		{
			name:            "valor danger (vermelho)",
			value:           150,
			thresholdWarn:   50,
			thresholdDanger: 100,
			wantColor:       ColorRed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := colorize(tt.value, tt.thresholdWarn, tt.thresholdDanger, "%.0f")

			// Verifica se contém a cor esperada
			if !containsColor(result, tt.wantColor) {
				t.Errorf("Resultado não contém a cor esperada %s", tt.wantColor)
			}

			// Verifica se contém o reset
			if !containsColor(result, ColorReset) {
				t.Error("Resultado não contém ColorReset")
			}
		})
	}
}

// TestMustParseInt64 testa a conversão de string para int64
func TestMustParseInt64(t *testing.T) {
	tests := []struct {
		input string
		want  int64
	}{
		{"123", 123},
		{"0", 0},
		{"-456", -456},
		{"invalid", 0}, // Deve retornar 0 em caso de erro
		{"", 0},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := mustParseInt64(tt.input)
			if got != tt.want {
				t.Errorf("mustParseInt64(%q) = %d, esperado %d", tt.input, got, tt.want)
			}
		})
	}
}

// TestFormatVMLine testa a formatação da linha de output
func TestFormatVMLine(t *testing.T) {
	stats := &VMStats{
		Name:         "test-vm-01",
		PID:          "12345",
		VCPUs:        4,
		MemoryMB:     4096,
		MemorySwapMB: 0,
		MemoryPeakMB: 4200,
		CPUPercent:   45,
	}

	deltas := &DeltaStats{
		ReadIOPS:      100,
		WriteIOPS:     50,
		ContextSwitch: 25,
		RxMBps:        15,
		TxMBps:        8,
	}

	result := formatVMLine(stats, deltas)

	// Verifica se contém elementos esperados
	expectedElements := []string{
		"12345",      // PID
		"test-vm-01", // Nome da VM
		"4",          // VCPUs
		"4096",       // Memória
		"w/s",        // Write IOPS
		"r/s",        // Read IOPS
		"CTXS",       // Context switches
		"Mb/s",       // Network
	}

	for _, elem := range expectedElements {
		if !containsString(result, elem) {
			t.Errorf("Linha formatada não contém '%s'", elem)
		}
	}
}

// TestVMStatsInitialization testa a inicialização do VirtTop
func TestVMStatsInitialization(t *testing.T) {
	vt := NewVirtTop()

	if vt == nil {
		t.Fatal("NewVirtTop() retornou nil")
	}

	if vt.vmStats == nil {
		t.Error("vmStats map não foi inicializado")
	}

	if len(vt.vmStats) != 0 {
		t.Errorf("vmStats deveria estar vazio, tem %d elementos", len(vt.vmStats))
	}
}

// BenchmarkCalculateDeltas benchmark para calcular deltas
func BenchmarkCalculateDeltas(b *testing.B) {
	old := &VMStats{
		ReadRequests:  1000,
		WriteRequests: 500,
		ContextSwitch: 1000,
		RxBytes:       1000000,
		TxBytes:       500000,
		LastUpdate:    time.Now().Add(-time.Second),
	}

	new := &VMStats{
		ReadRequests:  2000,
		WriteRequests: 1500,
		ContextSwitch: 2000,
		RxBytes:       2000000,
		TxBytes:       1500000,
		LastUpdate:    time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = calculateDeltas(old, new)
	}
}

// BenchmarkColorize benchmark para colorização
func BenchmarkColorize(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = colorize(75, 50, 100, "%.2f")
	}
}

// Funções auxiliares para testes

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && 
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || 
		 containsString(s[1:], substr)))
}

func containsColor(s, color string) bool {
	return containsString(s, color)
}

// Exemplo de teste de integração (mock)
func TestVMStatsCollection(t *testing.T) {
	// Este teste requer um ambiente com VMs ou mocks
	// Aqui está um exemplo de estrutura
	t.Skip("Requer ambiente KVM configurado")

	vt := NewVirtTop()
	
	// Em um ambiente de teste real, você poderia:
	// 1. Criar uma VM de teste
	// 2. Coletar estatísticas
	// 3. Verificar valores razoáveis
	
	stats, err := vt.collectVMStats("test-vm")
	if err != nil {
		t.Fatalf("Erro ao coletar stats: %v", err)
	}

	if stats.Name != "test-vm" {
		t.Errorf("Nome esperado 'test-vm', obtido '%s'", stats.Name)
	}

	if stats.VCPUs <= 0 {
		t.Error("VCPUs deveria ser > 0")
	}
}

// Exemplo de test table para múltiplos casos
func TestFormatting(t *testing.T) {
	testCases := []struct {
		name   string
		input  float64
		format string
		want   string
	}{
		{"inteiro", 42.0, "%.0f", "42"},
		{"float 1 casa", 42.5, "%.1f", "42.5"},
		{"float 2 casas", 42.56, "%.2f", "42.56"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Testa formatação sem cores
			result := colorize(tc.input, 1000, 2000, tc.format)
			// Remove códigos de cor para comparar
			if !containsString(result, tc.want) {
				t.Errorf("Esperado conter '%s' em '%s'", tc.want, result)
			}
		})
	}
}
