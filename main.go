package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"calculadora/calculator"
)

func main() {
	calc := calculator.NovaCalculadora()
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("🧮 CALCULADORA EM GO 🧮")
	fmt.Println("=======================")
	fmt.Println("Comandos:")
	fmt.Println("  soma a b        - Soma dois números")
	fmt.Println("  sub a b         - Subtrai b de a")
	fmt.Println("  mult a b        - Multiplica a por b")
	fmt.Println("  div a b         - Divide a por b")
	fmt.Println("  pot a b         - a elevado a b")
	fmt.Println("  raiz a          - Raiz quadrada de a")
	fmt.Println("  media n1 n2...  - Média dos números")
	fmt.Println("  mem add valor   - Adiciona à memória")
	fmt.Println("  mem sub valor   - Subtrai da memória")
	fmt.Println("  mem clear       - Limpa memória")
	fmt.Println("  mem show        - Mostra memória")
	fmt.Println("  hist            - Mostra histórico")
	fmt.Println("  ajuda           - Mostra esta ajuda")
	fmt.Println("  sair            - Encerra o programa")
	fmt.Println()

	for {
		fmt.Print(">> ")
		scanner.Scan()
		entrada := scanner.Text()

		if entrada == "sair" {
			fmt.Println("Até mais! 👋")
			break
		}

		if entrada == "ajuda" {
			mostrarAjuda()
			continue
		}

		if entrada == "hist" {
			mostrarHistorico(calc)
			continue
		}

		if strings.HasPrefix(entrada, "mem ") {
			processarMemoria(entrada, calc)
			continue
		}

		processarOperacao(entrada, calc)
	}
}

func mostrarAjuda() {
	fmt.Println(`
COMANDOS DISPONÍVEIS:

Operações básicas:
  soma a b        - Soma dois números
  sub a b         - Subtrai b de a
  mult a b        - Multiplica a por b
  div a b         - Divide a por b

Operações científicas:
  pot a b         - a elevado a b
  raiz a          - Raiz quadrada de a
  log a b         - Logaritmo de a na base b
  sen a           - Seno de a (em radianos)
  cos a           - Cosseno de a (em radianos)
  tan a           - Tangente de a (em radianos)
  media n1 n2...  - Média dos números
  max n1 n2...    - Máximo dos números
  min n1 n2...    - Mínimo dos números

Memória:
  mem add valor   - Adiciona valor à memória
  mem sub valor   - Subtrai valor da memória
  mem clear       - Limpa memória
  mem show        - Mostra valor na memória

Outros:
  hist            - Mostra histórico de operações
  ajuda           - Mostra esta ajuda
  sair            - Encerra o programa
`)
}

func processarMemoria(entrada string, calc *calculator.Calculadora) {
	partes := strings.Split(entrada, " ")
	if len(partes) < 2 {
		fmt.Println("Uso: mem [add|sub|clear|show] [valor]")
		return
	}

	comando := partes[1]

	switch comando {
	case "add":
		if len(partes) < 3 {
			fmt.Println("Uso: mem add valor")
			return
		}
		valor, err := strconv.ParseFloat(partes[2], 64)
		if err != nil {
			fmt.Println("Valor inválido")
			return
		}
		calc.AdicionarMemoria(valor)
		fmt.Printf("✓ Adicionado %.2f à memória\n", valor)

	case "sub":
		if len(partes) < 3 {
			fmt.Println("Uso: mem sub valor")
			return
		}
		valor, err := strconv.ParseFloat(partes[2], 64)
		if err != nil {
			fmt.Println("Valor inválido")
			return
		}
		calc.SubtrairMemoria(valor)
		fmt.Printf("✓ Subtraído %.2f da memória\n", valor)

	case "clear":
		calc.LimparMemoria()
		fmt.Println("✓ Memória limpa")

	case "show":
		fmt.Printf("Memória: %.2f\n", calc.Memoria)

	default:
		fmt.Println("Comando de memória inválido")
	}
}

func processarOperacao(entrada string, calc *calculator.Calculadora) {
	partes := strings.Split(entrada, " ")
	if len(partes) < 2 {
		fmt.Println("Comando inválido. Digite 'ajuda' para ver os comandos.")
		return
	}

	operacao := partes[0]

	switch operacao {
	case "soma":
		if len(partes) != 3 {
			fmt.Println("Uso: soma a b")
			return
		}
		a, err1 := strconv.ParseFloat(partes[1], 64)
		b, err2 := strconv.ParseFloat(partes[2], 64)
		if err1 != nil || err2 != nil {
			fmt.Println("Números inválidos")
			return
		}
		resultado := calculator.Soma(a, b)
		fmt.Printf("Resultado: %.2f + %.2f = %.2f\n", a, b, resultado)
		calc.AdicionarHistorico(fmt.Sprintf("%.2f + %.2f = %.2f", a, b, resultado))

	case "sub":
		if len(partes) != 3 {
			fmt.Println("Uso: sub a b")
			return
		}
		a, err1 := strconv.ParseFloat(partes[1], 64)
		b, err2 := strconv.ParseFloat(partes[2], 64)
		if err1 != nil || err2 != nil {
			fmt.Println("Números inválidos")
			return
		}
		resultado := calculator.Subtracao(a, b)
		fmt.Printf("Resultado: %.2f - %.2f = %.2f\n", a, b, resultado)
		calc.AdicionarHistorico(fmt.Sprintf("%.2f - %.2f = %.2f", a, b, resultado))

	case "mult":
		if len(partes) != 3 {
			fmt.Println("Uso: mult a b")
			return
		}
		a, err1 := strconv.ParseFloat(partes[1], 64)
		b, err2 := strconv.ParseFloat(partes[2], 64)
		if err1 != nil || err2 != nil {
			fmt.Println("Números inválidos")
			return
		}
		resultado := calculator.Multiplicacao(a, b)
		fmt.Printf("Resultado: %.2f × %.2f = %.2f\n", a, b, resultado)
		calc.AdicionarHistorico(fmt.Sprintf("%.2f × %.2f = %.2f", a, b, resultado))

	case "div":
		if len(partes) != 3 {
			fmt.Println("Uso: div a b")
			return
		}
		a, err1 := strconv.ParseFloat(partes[1], 64)
		b, err2 := strconv.ParseFloat(partes[2], 64)
		if err1 != nil || err2 != nil {
			fmt.Println("Números inválidos")
			return
		}
		resultado, err := calculator.Divisao(a, b)
		if err != nil {
			fmt.Printf("Erro: %v\n", err)
			return
		}
		fmt.Printf("Resultado: %.2f ÷ %.2f = %.2f\n", a, b, resultado)
		calc.AdicionarHistorico(fmt.Sprintf("%.2f ÷ %.2f = %.2f", a, b, resultado))

	case "pot":
		if len(partes) != 3 {
			fmt.Println("Uso: pot a b")
			return
		}
		a, err1 := strconv.ParseFloat(partes[1], 64)
		b, err2 := strconv.ParseFloat(partes[2], 64)
		if err1 != nil || err2 != nil {
			fmt.Println("Números inválidos")
			return
		}
		resultado := calculator.Potencia(a, b)
		fmt.Printf("Resultado: %.2f ^ %.2f = %.2f\n", a, b, resultado)
		calc.AdicionarHistorico(fmt.Sprintf("%.2f ^ %.2f = %.2f", a, b, resultado))

	case "raiz":
		if len(partes) != 2 {
			fmt.Println("Uso: raiz a")
			return
		}
		a, err := strconv.ParseFloat(partes[1], 64)
		if err != nil {
			fmt.Println("Número inválido")
			return
		}
		resultado, err := calculator.RaizQuadrada(a)
		if err != nil {
			fmt.Printf("Erro: %v\n", err)
			return
		}
		fmt.Printf("Resultado: √%.2f = %.2f\n", a, resultado)
		calc.AdicionarHistorico(fmt.Sprintf("√%.2f = %.2f", a, resultado))

	case "media":
		if len(partes) < 2 {
			fmt.Println("Uso: media n1 n2 ...")
			return
		}
		numeros := make([]float64, len(partes)-1)
		for i, str := range partes[1:] {
			num, err := strconv.ParseFloat(str, 64)
			if err != nil {
				fmt.Println("Número inválido:", str)
				return
			}
			numeros[i] = num
		}
		resultado, err := calculator.Media(numeros...)
		if err != nil {
			fmt.Printf("Erro: %v\n", err)
			return
		}
		fmt.Printf("Média: %.2f\n", resultado)
		calc.AdicionarHistorico(fmt.Sprintf("Média de %v = %.2f", numeros, resultado))

	default:
		fmt.Printf("Operação '%s' não reconhecida. Digite 'ajuda' para ver os comandos.\n", operacao)
	}
}

func mostrarHistorico(calc *calculator.Calculadora) {
	if len(calc.Historico) == 0 {
		fmt.Println("Histórico vazio")
		return
	}

	fmt.Println("\n📜 HISTÓRICO DE OPERAÇÕES:")
	fmt.Println("==========================")
	for i, operacao := range calc.Historico {
		fmt.Printf("%2d. %s\n", i+1, operacao)
	}
	fmt.Println()
}
