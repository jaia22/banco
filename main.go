package main

import (
	"banco/contas"
	"fmt"
)

type verificarConta interface {
	Sacar(valor float64) error
}

func PagarBoleto(conta verificarConta, valorDoBoleto float64) {
	if err := conta.Sacar(valorDoBoleto); err != nil {
		fmt.Println("Erro ao pagar boleto:", err)
	} else {
		fmt.Println("Boleto pago com sucesso")
	}
}

func main() {
	// Conta Poupança
	contaDoDenis := contas.ContaPoupanca{}
	contaDoDenis.Depositar(100)
	PagarBoleto(&contaDoDenis, 60)
	fmt.Println("Saldo do Denis:", contaDoDenis.ObterSaldo())

	// Conta Corrente
	contaDaLuisa := contas.ContaCorrente{}
	contaDaLuisa.Depositar(500)
	PagarBoleto(&contaDaLuisa, 1000)
	fmt.Println("Saldo da Luisa:", contaDaLuisa.ObterSaldo())

	// Transferência
	contaDoJoao := contas.ContaCorrente{}
	contaDoJoao.Depositar(300)
	fmt.Println("\nTransferência da Luisa -> João (200)")
	if err := contaDaLuisa.Transferir(200, &contaDoJoao); err != nil {
		fmt.Println("Erro na transferência:", err)
	} else {
		fmt.Println("Transferência realizada com sucesso")
	}
	fmt.Println("Saldo da Luisa:", contaDaLuisa.ObterSaldo())
	fmt.Println("Saldo do João:", contaDoJoao.ObterSaldo())
}
