package calculator

import (
	"errors"
	"fmt"
	"math"
)

// Operações básicas
func Soma(a, b float64) float64 {
	return a + b
}

func Subtracao(a, b float64) float64 {
	return a - b
}

func Multiplicacao(a, b float64) float64 {
	return a * b
}

func Divisao(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisão por zero não permitida")
	}
	return a / b, nil
}

// Operações avançadas
func Potencia(base, expoente float64) float64 {
	return math.Pow(base, expoente)
}

func RaizQuadrada(num float64) (float64, error) {
	if num < 0 {
		return 0, errors.New("não é possível calcular raiz quadrada de número negativo")
	}
	return math.Sqrt(num), nil
}

func Logaritmo(num, base float64) (float64, error) {
	if num <= 0 {
		return 0, errors.New("número deve ser positivo para logaritmo")
	}
	if base <= 0 || base == 1 {
		return 0, errors.New("base deve ser positiva e diferente de 1")
	}
	return math.Log(num) / math.Log(base), nil
}

// Operações trigonométricas (ângulos em radianos)
func Seno(angulo float64) float64 {
	return math.Sin(angulo)
}

func Cosseno(angulo float64) float64 {
	return math.Cos(angulo)
}

func Tangente(angulo float64) (float64, error) {
	if math.Mod(angulo+math.Pi/2, math.Pi) == 0 {
		return 0, errors.New("tangente indefinida para este ângulo")
	}
	return math.Tan(angulo), nil
}

// Funções utilitárias
func Porcentagem(valor, percentual float64) float64 {
	return valor * percentual / 100
}

func Media(numeros ...float64) (float64, error) {
	if len(numeros) == 0 {
		return 0, errors.New("lista de números vazia")
	}
	
	var soma float64
	for _, num := range numeros {
		soma += num
	}
	return soma / float64(len(numeros)), nil
}

func Maximo(numeros ...float64) (float64, error) {
	if len(numeros) == 0 {
		return 0, errors.New("lista de números vazia")
	}
	
	max := numeros[0]
	for _, num := range numeros[1:] {
		if num > max {
			max = num
		}
	}
	return max, nil
}

func Minimo(numeros ...float64) (float64, error) {
	if len(numeros) == 0 {
		return 0, errors.New("lista de números vazia")
	}
	
	min := numeros[0]
	for _, num := range numeros[1:] {
		if num < min {
			min = num
		}
	}
	return min, nil
}

// Calculadora científica completa
type Calculadora struct {
	Memoria float64
	Historico []string
}

func NovaCalculadora() *Calculadora {
	return &Calculadora{
		Memoria:   0,
		Historico: []string{},
	}
}

func (c *Calculadora) AdicionarMemoria(valor float64) {
	c.Memoria += valor
	c.adicionarHistorico(fmt.Sprintf("Adicionado à memória: %.2f", valor))
}

func (c *Calculadora) SubtrairMemoria(valor float64) {
	c.Memoria -= valor
	c.adicionarHistorico(fmt.Sprintf("Subtraído da memória: %.2f", valor))
}

func (c *Calculadora) LimparMemoria() {
	c.Memoria = 0
	c.adicionarHistorico("Memória limpa")
}

func (c *Calculadora) AdicionarHistorico(operacao string) {
	c.adicionarHistorico(operacao)
}

func (c *Calculadora) adicionarHistorico(operacao string) {
	c.Historico = append(c.Historico, operacao)
	// Mantém apenas os últimos 50 itens no histórico
	if len(c.Historico) > 50 {
		c.Historico = c.Historico[1:]
	}
}

// Interface para operações complexas
type Operacao interface {
	Calcular() (float64, error)
}

type OperacaoBinaria struct {
	Operador string
	A, B     float64
}

func (op OperacaoBinaria) Calcular() (float64, error) {
	switch op.Operador {
	case "+":
		return Soma(op.A, op.B), nil
	case "-":
		return Subtracao(op.A, op.B), nil
	case "*":
		return Multiplicacao(op.A, op.B), nil
	case "/":
		return Divisao(op.A, op.B)
	case "^":
		return Potencia(op.A, op.B), nil
	default:
		return 0, errors.New("operador inválido")
	}
}