package main

import "fmt"

/*
RESPOSTAS DO DIAGNÓSTICO:

1. [Escalabilidade]: Aparentemente, o sistema NÃO foi feito para suportar uma grande demanda de cliente e suas solicitaçoes.
por ter vários clientes efetuando compras smultaniamente, o sistema acabou ficando sobrecarregado e isso fez com que as operações
de finalização e comfirmação da compra demorassem de mais pra serem concluídas.


2. [Confiabilidade]: Também está relacionado a escalabilidade, porém um sistema que não consegue proteger os dados de quem  o acessa
está longe de ser seguro, como no problema anterior, isso ocorreu porque o sistema não foi projetado para atender uma grande
demanda de solicitações o que faz com que ele se torne pouco seguro e muito vulnevárel.


3. [Manutenabilidade]: Por se tratar de um sistema complexo, o ideal seria que TODOS os detalhes, funcionalidades dele
estivesses bem documentados, já que sistemas não são desenvolvidos para nos mesmos.
Logo dá pra perceber que os desenvolvedores desse sistemas NÃO seguiram as botas práticas da programação
*/

func main() {
	fmt.Println("Ambiente configurado e desafio analiado")
	fmt.Println("Partiu Carnaval, mas com o mindset de Alta Performance!")
}
