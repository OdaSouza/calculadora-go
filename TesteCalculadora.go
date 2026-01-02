package calculator

import (
	"math"
	"testing"
)

// Testes básicos
func TestSoma(t *testing.T) {
	testes := []struct {
		a, b     float64
		esperado float64
		nome     string
	}{
		{1, 2, 3, "inteiros positivos"},
		{-1, -2, -3, "inteiros negativos"},
		{1.5, 2.5, 4.0, "decimais"},
		{0, 0, 0, "zeros"},
		{100, -50, 50, "positivo e negativo"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			resultado := Soma(tt.a, tt.b)
			if resultado != tt.esperado {
				t.Errorf("Soma(%.2f, %.2f) = %.2f; esperado %.2f", tt.a, tt.b, resultado, tt.esperado)
			}
		})
	}
}

func TestSubtracao(t *testing.T) {
	testes := []struct {
		a, b     float64
		esperado float64
		nome     string
	}{
		{5, 3, 2, "subtração simples"},
		{3, 5, -2, "resultado negativo"},
		{2.5, 1.5, 1.0, "decimais"},
		{-5, -3, -2, "negativos"},
		{0, 0, 0, "zeros"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			resultado := Subtracao(tt.a, tt.b)
			if resultado != tt.esperado {
				t.Errorf("Subtracao(%.2f, %.2f) = %.2f; esperado %.2f", tt.a, tt.b, resultado, tt.esperado)
			}
		})
	}
}

func TestMultiplicacao(t *testing.T) {
	testes := []struct {
		a, b     float64
		esperado float64
		nome     string
	}{
		{2, 3, 6, "positivos"},
		{-2, 3, -6, "negativo e positivo"},
		{-2, -3, 6, "dois negativos"},
		{2.5, 4, 10, "decimal"},
		{0, 100, 0, "zero"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			resultado := Multiplicacao(tt.a, tt.b)
			if math.Abs(resultado-tt.esperado) > 0.0001 {
				t.Errorf("Multiplicacao(%.2f, %.2f) = %.2f; esperado %.2f", tt.a, tt.b, resultado, tt.esperado)
			}
		})
	}
}

func TestDivisao(t *testing.T) {
	testes := []struct {
		a, b     float64
		esperado float64
		err      bool
		nome     string
	}{
		{6, 3, 2, false, "divisão simples"},
		{5, 2, 2.5, false, "divisão com decimal"},
		{-6, 3, -2, false, "negativo dividido por positivo"},
		{0, 5, 0, false, "zero dividido"},
		{5, 0, 0, true, "divisão por zero"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			resultado, err := Divisao(tt.a, tt.b)

			if tt.err && err == nil {
				t.Errorf("Divisao(%.2f, %.2f) deveria retornar erro", tt.a, tt.b)
			}

			if !tt.err && err != nil {
				t.Errorf("Divisao(%.2f, %.2f) retornou erro inesperado: %v", tt.a, tt.b, err)
			}

			if !tt.err && math.Abs(resultado-tt.esperado) > 0.0001 {
				t.Errorf("Divisao(%.2f, %.2f) = %.2f; esperado %.2f", tt.a, tt.b, resultado, tt.esperado)
			}
		})
	}
}

// Testes avançados
func TestPotencia(t *testing.T) {
	testes := []struct {
		base, expoente, esperado float64
		nome                     string
	}{
		{2, 3, 8, "2^3 = 8"},
		{5, 0, 1, "qualquer número^0 = 1"},
		{16, 0.5, 4, "16^0.5 = 4 (raiz quadrada)"},
		{2, -1, 0.5, "2^-1 = 0.5"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			resultado := Potencia(tt.base, tt.expoente)
			if math.Abs(resultado-tt.esperado) > 0.0001 {
				t.Errorf("Potencia(%.2f, %.2f) = %.4f; esperado %.4f",
					tt.base, tt.expoente, resultado, tt.esperado)
			}
		})
	}
}

func TestRaizQuadrada(t *testing.T) {
	testes := []struct {
		num      float64
		esperado float64
		err      bool
		nome     string
	}{
		{4, 2, false, "raiz de 4"},
		{9, 3, false, "raiz de 9"},
		{2, math.Sqrt(2), false, "raiz de 2"},
		{-1, 0, true, "raiz de número negativo"},
		{0, 0, false, "raiz de zero"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			resultado, err := RaizQuadrada(tt.num)

			if tt.err && err == nil {
				t.Errorf("RaizQuadrada(%.2f) deveria retornar erro", tt.num)
			}

			if !tt.err && err != nil {
				t.Errorf("RaizQuadrada(%.2f) retornou erro inesperado: %v", tt.num, err)
			}

			if !tt.err && math.Abs(resultado-tt.esperado) > 0.0001 {
				t.Errorf("RaizQuadrada(%.2f) = %.4f; esperado %.4f", tt.num, resultado, tt.esperado)
			}
		})
	}
}

func TestLogaritmo(t *testing.T) {
	testes := []struct {
		num, base, esperado float64
		err                 bool
		nome                string
	}{
		{100, 10, 2, false, "log10(100)"},
		{8, 2, 3, false, "log2(8)"},
		{1, 10, 0, false, "log10(1)"},
		{0, 10, 0, true, "log de zero"},
		{-5, 10, 0, true, "log de negativo"},
		{10, 1, 0, true, "base = 1"},
		{10, 0, 0, true, "base = 0"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			resultado, err := Logaritmo(tt.num, tt.base)

			if tt.err && err == nil {
				t.Errorf("Logaritmo(%.2f, %.2f) deveria retornar erro", tt.num, tt.base)
			}

			if !tt.err && err != nil {
				t.Errorf("Logaritmo(%.2f, %.2f) retornou erro inesperado: %v", tt.num, tt.base, err)
			}

			if !tt.err && math.Abs(resultado-tt.esperado) > 0.0001 {
				t.Errorf("Logaritmo(%.2f, %.2f) = %.4f; esperado %.4f",
					tt.num, tt.base, resultado, tt.esperado)
			}
		})
	}
}

// Testes trigonométricos
func TestSeno(t *testing.T) {
	testes := []struct {
		angulo   float64 // em radianos
		esperado float64
		nome     string
	}{
		{0, 0, "sen(0)"},
		{math.Pi / 2, 1, "sen(π/2)"},
		{math.Pi, 0, "sen(π)"},
		{math.Pi / 6, 0.5, "sen(π/6)"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			resultado := Seno(tt.angulo)
			if math.Abs(resultado-tt.esperado) > 0.0001 {
				t.Errorf("Seno(%.4f) = %.4f; esperado %.4f", tt.angulo, resultado, tt.esperado)
			}
		})
	}
}

func TestTangente(t *testing.T) {
	testes := []struct {
		angulo   float64
		esperado float64
		err      bool
		nome     string
	}{
		{0, 0, false, "tan(0)"},
		{math.Pi / 4, 1, false, "tan(π/4)"},
		{math.Pi / 2, 0, true, "tan(π/2) - indefinida"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			resultado, err := Tangente(tt.angulo)

			if tt.err && err == nil {
				t.Errorf("Tangente(%.4f) deveria retornar erro", tt.angulo)
			}

			if !tt.err && err != nil {
				t.Errorf("Tangente(%.4f) retornou erro inesperado: %v", tt.angulo, err)
			}

			if !tt.err && math.Abs(resultado-tt.esperado) > 0.0001 {
				t.Errorf("Tangente(%.4f) = %.4f; esperado %.4f", tt.angulo, resultado, tt.esperado)
			}
		})
	}
}

// Testes para funções utilitárias
func TestPorcentagem(t *testing.T) {
	testes := []struct {
		valor, percentual, esperado float64
		nome                        string
	}{
		{100, 10, 10, "10% de 100"},
		{200, 50, 100, "50% de 200"},
		{0, 100, 0, "100% de 0"},
		{75, 33.33, 25, "33.33% de 75 (aproximado)"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			resultado := Porcentagem(tt.valor, tt.percentual)
			// Usa precisão menor para teste com decimais
			if math.Abs(resultado-tt.esperado) > 0.1 {
				t.Errorf("Porcentagem(%.2f, %.2f) = %.2f; esperado %.2f",
					tt.valor, tt.percentual, resultado, tt.esperado)
			}
		})
	}
}

func TestMedia(t *testing.T) {
	testes := []struct {
		numeros  []float64
		esperado float64
		err      bool
		nome     string
	}{
		{[]float64{1, 2, 3}, 2, false, "média simples"},
		{[]float64{10, 20, 30, 40}, 25, false, "média de 4 números"},
		{[]float64{5.5, 6.5}, 6, false, "média decimal"},
		{[]float64{}, 0, true, "lista vazia"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			resultado, err := Media(tt.numeros...)

			if tt.err && err == nil {
				t.Errorf("Media deveria retornar erro para %v", tt.numeros)
			}

			if !tt.err && err != nil {
				t.Errorf("Media retornou erro inesperado: %v", err)
			}

			if !tt.err && math.Abs(resultado-tt.esperado) > 0.0001 {
				t.Errorf("Media(%v) = %.2f; esperado %.2f", tt.numeros, resultado, tt.esperado)
			}
		})
	}
}

// Testes de benchmark (performance)
func BenchmarkSoma(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Soma(123456.789, 987654.321)
	}
}

func BenchmarkMultiplicacao(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Multiplicacao(123.456, 789.012)
	}
}

// Testes para Calculadora com memória
func TestCalculadoraMemoria(t *testing.T) {
	calc := NovaCalculadora()

	// Testa adição à memória
	calc.AdicionarMemoria(100)
	if calc.Memoria != 100 {
		t.Errorf("Memória = %.2f; esperado 100", calc.Memoria)
	}

	// Testa subtração da memória
	calc.SubtrairMemoria(30)
	if calc.Memoria != 70 {
		t.Errorf("Memória = %.2f; esperado 70", calc.Memoria)
	}

	// Testa limpeza
	calc.LimparMemoria()
	if calc.Memoria != 0 {
		t.Errorf("Memória = %.2f; esperado 0", calc.Memoria)
	}
}

// Testes para OperacaoBinaria
func TestOperacaoBinaria(t *testing.T) {
	testes := []struct {
		op       OperacaoBinaria
		esperado float64
		err      bool
		nome     string
	}{
		{OperacaoBinaria{"+", 5, 3}, 8, false, "5 + 3"},
		{OperacaoBinaria{"-", 5, 3}, 2, false, "5 - 3"},
		{OperacaoBinaria{"*", 5, 3}, 15, false, "5 * 3"},
		{OperacaoBinaria{"/", 6, 3}, 2, false, "6 / 3"},
		{OperacaoBinaria{"/", 6, 0}, 0, true, "6 / 0 (erro)"},
		{OperacaoBinaria{"^", 2, 3}, 8, false, "2 ^ 3"},
		{OperacaoBinaria{"?", 2, 3}, 0, true, "operador inválido"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			resultado, err := tt.op.Calcular()

			if tt.err && err == nil {
				t.Errorf("Operacao %v deveria retornar erro", tt.op)
			}

			if !tt.err && err != nil {
				t.Errorf("Operacao %v retornou erro inesperado: %v", tt.op, err)
			}

			if !tt.err && math.Abs(resultado-tt.esperado) > 0.0001 {
				t.Errorf("Operacao %v = %.2f; esperado %.2f", tt.op, resultado, tt.esperado)
			}
		})
	}
}
