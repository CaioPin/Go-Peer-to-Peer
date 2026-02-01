package comandos

import (
	"net"
	"regexp"
	"servidorProjeto/variaveis"
	"strconv"
	"strings"
)

func criarMapa(ip string, elemento map[string]any) map[string]map[string]any {
	mapa := make(map[string]map[string]any)
	mapa[ip] = elemento
	return mapa
}

func entrar(conexao net.Conn, mensagem string, chaveIp string, conexoes *variaveis.ConexoesArmazenadas, ips *variaveis.IpsArmazenados) {
	ip := strings.Split(mensagem, " ")[1]
	conexoes.Criar(ip)
	ips.Criar([]string{chaveIp, ip})

	conexao.Write([]byte("CONFIRMJOIN\n"))
}

func adicionarArquivo(conexao net.Conn, mensagem string, ip string, conexoes *variaveis.ConexoesArmazenadas) {
	partes := strings.Split(mensagem, " ")
	if len(partes) < 3 {
		conexao.Write([]byte("Arquivo inválido. Por favor, tente novamente\n"))
		return
	}

	nomeArquivo := strings.Join(partes[1:(len(partes)-1)], " ")
	tamanhoArquivo, _ := strconv.Atoi(partes[len(partes)-1])

	arquivo := map[string]any{"nome": nomeArquivo, "tamanho": tamanhoArquivo}
	conexoes.Adicionar(criarMapa(ip, arquivo))

	conexao.Write([]byte("CONFIRMCREATEFILE " + nomeArquivo + "\n"))
}

func removerArquivo(conexao net.Conn, mensagem string, ip string, conexoes *variaveis.ConexoesArmazenadas) {
	partes := strings.Split(mensagem, " ")
	nomeArquivo := strings.Join(partes[1:], " ")
	var arquivo map[string]any = nil

	for _, arquivoArmazenado := range conexoes.Visualizar()[ip] {
		if arquivoArmazenado["nome"] == nomeArquivo {
			arquivo = arquivoArmazenado
		}
	}

	if arquivo != nil {
		conexoes.Remover(criarMapa(ip, arquivo))
		conexao.Write([]byte("CONFIRMDELETEFILE " + nomeArquivo + "\n"))
	} else {
		conexao.Write([]byte("Arquivo \"" + nomeArquivo + "\" não encontrado\n"))
	}
}

func buscar(conexao net.Conn, mensagem string, conexoes *variaveis.ConexoesArmazenadas) {
	padrao := strings.Join(strings.Split(mensagem, " ")[1:], " ")
	arquivosArmazenados := conexoes.Visualizar()
	mensagemRetorno := ""

	for chave, valor := range arquivosArmazenados {
		for _, arquivo := range valor {
			corresponde, _ := regexp.MatchString(padrao, arquivo["nome"].(string))

			if corresponde {
				mensagemRetorno += "FILE " + arquivo["nome"].(string) + " " + chave + " " + strconv.Itoa(arquivo["tamanho"].(int)) + "\n"
			}
		}
	}

	if mensagemRetorno != "" {
		conexao.Write([]byte(mensagemRetorno[:]))
	} else {
		conexao.Write([]byte("\n"))
	}
}

func sair(conexao net.Conn) {
	conexao.Write([]byte("CONFIRMLEAVE\n"))
	conexao.Close()
}

func Receber(conexao net.Conn, mensagem string, chaveIp string, conexoes *variaveis.ConexoesArmazenadas, ips *variaveis.IpsArmazenados) {
	ip := ips.Visualizar()[chaveIp]

	switch strings.Split(strings.ToUpper(mensagem), " ")[0] {
	case "JOIN":
		entrar(conexao, mensagem, chaveIp, conexoes, ips)
	case "CREATEFILE":
		adicionarArquivo(conexao, mensagem, ip, conexoes)
	case "DELETEFILE":
		removerArquivo(conexao, mensagem, ip, conexoes)
	case "SEARCH":
		buscar(conexao, mensagem, conexoes)
	case "LEAVE":
		sair(conexao)
	default:
		conexao.Write([]byte("Comando inválido"))
	}
}
