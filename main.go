package main

import (
	"bufio"   // leitura de entrada
	"fmt"     // impressão no terminal
	"os"      // acesso ao stdin (entrada padrão)
	"strconv" // conversão de string para int
	"strings" // manipulação de strings (trim)
)

// calcula um dígito verificador a partir dos números e do peso inicial
func calcularDigito(numeros string, pesoInicial int) int {
	soma := 0
	peso := pesoInicial

	for _, char := range numeros {
		digito, _ := strconv.Atoi(string(char))
		soma += digito * peso
		peso--
	}

	resto := soma % 11
	if resto < 2 {
		return 0
	}
	return 11 - resto
}

func validarCPF(cpf string) bool {

	// CPF precisa ter exatamente 11 dígitos
	if len(cpf) != 11 {
		return false
	}

	// usa os 9 primeiros números, peso começando em 10
	primeiroDigito := calcularDigito(cpf[:9], 10)

	// usa os 10 primeiros números, peso começando em 11
	segundoDigito := calcularDigito(cpf[:10], 11)

	// Compara os dígitos calculados com os dígitos informados no CPF
	digitoInformado1, _ := strconv.Atoi(string(cpf[9]))
	digitoInformado2, _ := strconv.Atoi(string(cpf[10]))
	return primeiroDigito == digitoInformado1 && segundoDigito == digitoInformado2
}

func main() {
	leitor := bufio.NewReader(os.Stdin)

	fmt.Print("Digite o CPF (sem pontuação): ")
	entrada, _ := leitor.ReadString('\n')
	entrada = strings.TrimSpace(entrada)

	if validarCPF(entrada) {
		fmt.Println("CPF válido")
	} else {
		fmt.Println("CPF inválido")
	}
}
