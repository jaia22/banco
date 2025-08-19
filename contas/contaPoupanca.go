package contas

import (
	"errors"
	"banco/clientes"
)

type ContaPoupanca struct {
	Titular                              clientes.Titular
	NumeroAgencia, NumeroConta, Operacao int
	saldo                                float64
}

func (c *ContaPoupanca) Sacar(valorDoSaque float64) error {
	if valorDoSaque <= 0 {
		return errors.New("valor de saque inválido")
	}
	if valorDoSaque > c.saldo {
		return errors.New("saldo insuficiente")
	}
	c.saldo -= valorDoSaque
	return nil
}

func (c *ContaPoupanca) Depositar(valorDoDeposito float64) error {
	if valorDoDeposito <= 0 {
		return errors.New("valor de depósito inválido")
	}
	c.saldo += valorDoDeposito
	return nil
}

func (c *ContaPoupanca) ObterSaldo() float64 {
	return c.saldo
}
