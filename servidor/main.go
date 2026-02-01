package main

import (
	"fmt"
	"io"
	"net"
	"servidorProjeto/comandos"
	"servidorProjeto/variaveis"
	"strings"
)

var conexoes = variaveis.NovaConexoesArmazenadas()
var ips = variaveis.NovoIpsArmazenados()

func conectar(conexao net.Conn) {
	for {
		buffer := make([]byte, 2048)
		tamanho, erro := conexao.Read(buffer)
		mensagens := strings.Split(string(buffer[:tamanho]), "\n")
		chaveIp := conexao.RemoteAddr().String()

		if erro != nil {
			if erro == io.EOF {
				conexao.Close()
			}

			conexoes.Sair(ips.Visualizar()[chaveIp])
			ips.Remover(chaveIp)
			fmt.Println("Conexão com " + chaveIp + " encerrada")
			return
		}

		for _, mensagem := range mensagens {
			if len(mensagem) > 1 {
				fmt.Println(mensagem)
				comandos.Receber(conexao, mensagem, chaveIp, conexoes, ips)
			}
		}
	}
}

func main() {
	escutador, _ := net.Listen("tcp", ":1234")

	for {
		conexao, _ := escutador.Accept()
		fmt.Println("Conexão com " + conexao.RemoteAddr().String() + " iniciada")

		go conectar(conexao)
	}
}
