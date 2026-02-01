package compartilhamento

import (
	"clienteProjeto/arquivos"
	"net"
	"os"
	"strconv"
	"strings"
)

func enviarArquivo(conexao net.Conn, limites string, arquivo *os.File) {
	quantidadeBytes := 2048
	informacoesArquivo, _ := arquivo.Stat()
	tamanho := int(informacoesArquivo.Size())
	inicio := 0
	fim := tamanho
	var partes []int

	for _, parte := range strings.Split(limites, "-") {
		numero, _ := strconv.Atoi(parte)
		partes = append(partes, numero)
	}

	if partes[0] > 0 && partes[0] < tamanho {
		inicio = partes[0]
	}

	if len(partes) == 2 && partes[1] < tamanho && partes[1] > inicio {
		fim = partes[1]
	}

	iteracoes := 0
	bytesDaIteracao := 0
	for (fim - inicio) > bytesDaIteracao {
		de := inicio + bytesDaIteracao
		ate := quantidadeBytes
		if de+ate > fim {
			ate = fim - de
		}

		buffer := make([]byte, quantidadeBytes)
		arquivo.ReadAt(buffer, int64(de))
		conexao.Write(buffer[:ate])

		iteracoes += 1
		bytesDaIteracao = quantidadeBytes * iteracoes
	}
}

func tratarMensagem(conexao net.Conn, mensagem string) {
	mensagemTratada := strings.ReplaceAll(mensagem, "\n", "")
	partes := strings.Split(mensagemTratada, " ")
	limites := partes[len(partes)-1]

	if partes[0] != "GET" || len(partes) < 3 || !strings.Contains(limites, "-") || len(strings.Split(limites, "")) < 2 {
		conexao.Write([]byte("Comando inválido"))
		return
	}

	arquivo, erro := arquivos.BuscarArquivo(strings.Join(partes[1:(len(partes)-1)], " "))

	if arquivo != nil && erro == nil {
		enviarArquivo(conexao, limites, arquivo)
	} else {
		conexao.Write([]byte("Arquivo não encontrado"))
	}
}

func conectar(conexao net.Conn) {
	buffer := make([]byte, 2048)

	tamanho, erro := conexao.Read(buffer)
	if erro != nil {
		conexao.Close()
		conexao.Write([]byte("Conexão encerrada"))
		return
	}

	mensagem := string(buffer[:tamanho])
	tratarMensagem(conexao, mensagem)
}

func Iniciar() {
	escutador, _ := net.Listen("tcp", ":1235")

	for {
		conexao, _ := escutador.Accept()

		go conectar(conexao)
	}
}
