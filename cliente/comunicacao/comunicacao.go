package comunicacao

import (
	"clienteProjeto/arquivos"
	"clienteProjeto/terminal"
	"errors"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var imprimirResposta = true

func baixarArquivo(conexaoServidor net.Conn, conexaoCliente net.Conn, nomeArquivo string, limites []string) {
	bytesArquivo := []byte{}
	inicio, _ := strconv.Atoi(limites[0])
	fim, _ := strconv.Atoi(strings.ReplaceAll(limites[1], "\n", ""))
	tamanhoRecebido := 0
	tamanhoTotal := fim - inicio

	for tamanhoTotal > tamanhoRecebido {
		respostaCliente := ReceberMensagem(conexaoCliente)
		if respostaCliente == nil {
			break
		}

		bytesArquivo = append(bytesArquivo, respostaCliente...)
		tamanhoRecebido = len(bytesArquivo)
	}

	if tamanhoRecebido == 0 {
		terminal.Escrever("Não foi possível baixar o arquivo \"" + nomeArquivo + "\"")
		return
	}

	arquivo := arquivos.CriarArquivo(nomeArquivo, bytesArquivo)
	terminal.Escrever("CONFIRMGET " + nomeArquivo)

	imprimirResposta = true
	AdicionarArquivo(conexaoServidor, arquivo)
}

func definirInformacoesArquivo(conexaoServidor net.Conn, nomeArquivo string) (string, string, error) {
	_, erro := conexaoServidor.Write([]byte("SEARCH " + nomeArquivo + "\n"))
	if erro != nil {
		terminal.Escrever("Houve um erro ao enviar sua mensagem")
		return "", "", errors.New("")
	}

	respostaServidor := ReceberMensagem(conexaoServidor)
	if respostaServidor != nil {
		respostaTratada := string(respostaServidor)
		linhas := strings.Split(respostaTratada, "\n")

		for _, linha := range linhas {
			partes := strings.Split(linha, " ")

			if strings.Join(partes[1:(len(partes)-2)], " ") == nomeArquivo {
				return partes[len(partes)-2], partes[len(partes)-1], nil
			}
		}
	}

	terminal.Escrever("Não foi possível localizar o arquivo \"" + nomeArquivo + "\"")
	return "", "", errors.New("")
}

func comunicacaoCliente(conexaoServidor net.Conn, mensagem string) {
	imprimirResposta = false
	partes := strings.Split(mensagem, " ")
	nomeArquivo := strings.Join(partes[1:(len(partes)-1)], " ")

	ipCliente, tamanho, erro := definirInformacoesArquivo(conexaoServidor, nomeArquivo)
	if erro != nil {
		return
	}

	conexaoCliente := Conectar(ipCliente+":1235", false)
	conexaoCliente.Write([]byte(mensagem + "\n"))

	limites := strings.Split(partes[len(partes)-1], "-")
	if limites[1] == "" {
		limites[1] = tamanho
	}

	baixarArquivo(conexaoServidor, conexaoCliente, nomeArquivo, limites)
}

func Conectar(ip string, enviarMensagem bool) net.Conn {
	var conexao net.Conn
	tempoReconexao := time.Second

	for {
		var erro error
		conexao, erro = net.Dial("tcp", ip)

		if erro != nil {
			terminal.Escrever("Erro ao estabelecer conexão. Tentando novamente...")
			time.Sleep(tempoReconexao)
			tempoReconexao *= 2
		} else {
			break
		}
	}

	if enviarMensagem {
		ip := conexao.LocalAddr().(*net.TCPAddr).IP.String()
		conexao.Write([]byte("JOIN " + ip + "\n"))
	}

	return conexao
}

func AdicionarArquivo(conexao net.Conn, arquivo *os.File) {
	informacoesArquivo, _ := arquivo.Stat()
	tamanho := strconv.FormatInt(informacoesArquivo.Size(), 10)
	partesNome := strings.Split(arquivo.Name(), "\\")
	nome := partesNome[len(partesNome)-1]

	conexao.Write([]byte("CREATEFILE " + nome + " " + tamanho + "\n"))
	ReceberMensagem(conexao)
}

func EnviarMensagem(conexao net.Conn) {
	mensagem := terminal.Entrada()

	comunicarComCliente, _ := regexp.MatchString("^GET", mensagem)
	if comunicarComCliente {
		comunicacaoCliente(conexao, mensagem)
		return
	}

	_, erro := conexao.Write([]byte(mensagem + "\n"))
	if erro != nil {
		terminal.Escrever("Houve um erro ao enviar sua mensagem")
		return
	}

	ReceberMensagem(conexao)
}

func ReceberMensagem(conexao net.Conn) []byte {
	conteudo := make([]byte, 0)
	tempoLimite := time.Second * 10
	tamanho := 0

	for {
		buffer := make([]byte, 99999999)
		conexao.SetReadDeadline(time.Now().Add(tempoLimite))
		tamanhoBuffer, erro := conexao.Read(buffer)

		if erro != nil {
			if tamanho == 0 {
				terminal.Escrever("Houve um erro ao receber a resposta à sua mensagem")
				return nil
			} else {
				break
			}
		}

		conteudo = append(conteudo, buffer[:tamanhoBuffer]...)
		tamanho += tamanhoBuffer

		if strings.Split(string(buffer[:tamanhoBuffer]), " ")[0] == "FILE" {
			tempoLimite = time.Millisecond * 100
		} else {
			break
		}
	}

	mensagem := string(conteudo[:tamanho])

	if imprimirResposta {
		terminal.Escrever(mensagem)
	}

	return conteudo[:tamanho]
}
