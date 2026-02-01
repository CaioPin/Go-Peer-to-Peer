package main

import (
	"clienteProjeto/arquivos"
	"clienteProjeto/compartilhamento"
	"clienteProjeto/comunicacao"
	"clienteProjeto/terminal"
	"net"
	"os"
)

func adicionarArquivos(conexao net.Conn) {
	arquivos := arquivos.LerDiretorio()

	for _, arquivo := range arquivos {
		comunicacao.AdicionarArquivo(conexao, arquivo)
	}
}

func main() {
	defer func() {
		if erro := recover(); erro != nil {
		}
	}()

	terminal.Iniciar()
	go compartilhamento.Iniciar()

	argumentos := os.Args
	ip := argumentos[len(argumentos)-1]

	for {
		conexao := comunicacao.Conectar((ip + ":1234"), true)
		comunicacao.ReceberMensagem(conexao)
		adicionarArquivos(conexao)

		for {
			comunicacao.EnviarMensagem(conexao)
		}
	}
}
