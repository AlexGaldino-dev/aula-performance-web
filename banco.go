package main

// Import do pacote time para ver o histórico da conta mais abaixo no código

import (
	"fmt"
	"time"
)

// Estrutura para representar uma transação. Por mais que se pareça com uma classe do java
// isso NÃO é uma classe

type Transacao struct {
	Tipo      string
	Valor     float64
	DataHora  time.Time
	Descricao string
}

// Estrutura para representar uma conta bancária
type Conta struct {
	Numero     int
	Titular    string
	Saldo      float64
	Transacoes []Transacao
}

// Métodos da Conta
// Aqui o uso do ponteiro para depositar diretamente na conta

func (c *Conta) Depositar(valor float64) {
	c.Saldo += valor
	c.Transacoes = append(c.Transacoes, Transacao{
		Tipo:      "Depósito",
		Valor:     valor,
		DataHora:  time.Now(),
		Descricao: fmt.Sprintf("Depósito de R$ %.2f", valor),
	})
}

// Uso do ponteiro de novo

func (c *Conta) Sacar(valor float64) bool {
	if valor > c.Saldo {
		fmt.Println("Saldo insuficiente!")
		return false
	}
	c.Saldo -= valor
	c.Transacoes = append(c.Transacoes, Transacao{
		Tipo:      "Saque",
		Valor:     valor,
		DataHora:  time.Now(),
		Descricao: fmt.Sprintf("Saque de R$ %.2f", valor),
	})
	return true
}

func (c *Conta) Transferir(destino *Conta, valor float64) bool {
	if c.Sacar(valor) {
		destino.Depositar(valor)
		c.Transacoes = append(c.Transacoes, Transacao{
			Tipo:      "Transferência",
			Valor:     valor,
			DataHora:  time.Now(),
			Descricao: fmt.Sprintf("Transferência de R$ %.2f para conta %d", valor, destino.Numero),
		})
		return true
	}
	return false
}

func (c *Conta) ConsultarSaldo() {
	fmt.Printf("Conta %d - Titular: %s\nSaldo atual: R$ %.2f\n", c.Numero, c.Titular, c.Saldo)
}

func (c *Conta) ConsultarDados() {
	fmt.Printf("Número da conta: %d\nTitular: %s\nSaldo: R$ %.2f\n", c.Numero, c.Titular, c.Saldo)
}

func (c *Conta) VerHistorico() {
	fmt.Printf("Histórico da conta %d (%s):\n", c.Numero, c.Titular)
	for _, t := range c.Transacoes {
		fmt.Printf("[%s] %s - R$ %.2f\n", t.DataHora.Format("02/01/2006 15:04:05"), t.Descricao, t.Valor)
	}
}

func main() {
	// Criando contas
	conta1 := Conta{Numero: 1001, Titular: "Eitor", Saldo: 0}
	conta2 := Conta{Numero: 1002, Titular: "Elena", Saldo: 0}

	// Operações
	conta1.Depositar(1000)
	conta1.Sacar(200)
	conta1.Transferir(&conta2, 300)

	// Consultas de saldo
	conta1.ConsultarSaldo()
	conta2.ConsultarSaldo()

	// Histórico
	conta1.VerHistorico()
	conta2.VerHistorico()
}
