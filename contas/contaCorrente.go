package contas

import (
	"banco/clientes"
	"errors"
)

type ContaCorrente struct {
	Titular                    clientes.Titular
	NumeroAgencia, NumeroConta int
	saldo                      float64
}

func (c *ContaCorrente) Sacar(valorDoSaque float64) error {
	if valorDoSaque <= 0 {
		return errors.New("valor de saque inválido")
	}
	if valorDoSaque > c.saldo {
		return errors.New("saldo insuficiente")
	}
	c.saldo -= valorDoSaque
	return nil
}

func (c *ContaCorrente) Depositar(valorDoDeposito float64) error {
	if valorDoDeposito <= 0 {
		return errors.New("valor de depósito inválido")
	}
	c.saldo += valorDoDeposito
	return nil
}

func (c *ContaCorrente) Transferir(valorDaTransferencia float64, contaDestino *ContaCorrente) error {
	if valorDaTransferencia <= 0 {
		return errors.New("valor de transferência inválido")
	}
	if valorDaTransferencia > c.saldo {
		return errors.New("saldo insuficiente para transferência")
	}

	c.saldo -= valorDaTransferencia
	_ = contaDestino.Depositar(valorDaTransferencia)
	return nil
}

func (c *ContaCorrente) ObterSaldo() float64 {
	return c.saldo
}
