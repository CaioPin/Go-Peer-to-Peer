package terminal

import (
	"clienteProjeto/arquivos"
	"strconv"
	"strings"

	"github.com/pterm/pterm"
	"github.com/pterm/pterm/putils"
)

const (
	JOIN              = "JOIN"
	CONFIRMJOIN       = "CONFIRMJOIN"
	CREATEFILE        = "CREATEFILE"
	CONFIRMCREATEFILE = "CONFIRMCREATEFILE"
	DELETEFILE        = "DELETEFILE"
	CONFIRMDELETEFILE = "CONFIRMDELETEFILE"
	SEARCH            = "SEARCH"
	FILE              = "FILE"
	GET               = "GET"
	CONFIRMGET        = "CONFIRMGET"
	LEAVE             = "LEAVE"
	CONFIRMLEAVE      = "CONFIRMLEAVE"
)

func informacao(titulo string, mensagem string, corFundo pterm.Color) {
	pterm.Info.Prefix = pterm.Prefix{Text: titulo, Style: pterm.NewStyle(corFundo, pterm.FgBlack)}
	pterm.Info.Println(mensagem)
}

func tabela(mensagem string) {
	tabela := pterm.TableData{
		{"TIPO", "NOME", "IP", "TAMANHO"},
	}

	for _, linha := range strings.Split(mensagem, "\n") {
		if len(linha) == 0 {
			continue
		}

		partes := strings.Split(linha, " ")
		informacoes := []string{
			partes[0],
			strings.Join(partes[1:(len(partes)-2)], " "),
			partes[len(partes)-2],
			partes[len(partes)-1],
		}
		tabela = append(tabela, informacoes)
	}

	pterm.DefaultTable.WithHasHeader().WithBoxed().WithData(tabela).Render()
}

func campoTexto(textoPadrao string) string {
	mensagem, _ := pterm.DefaultInteractiveTextInput.WithDelimiter(": ").WithDefaultText(textoPadrao).Show()
	return mensagem
}

func detalharEntrada(comando string) string {
	var detalhamento string

	switch comando {
	case CREATEFILE:
		var nomeArquivo string
		var tamanhoArquivo string

		for {
			nomeArquivo = campoTexto("Nome do arquivo")
			arquivo, erro := arquivos.BuscarArquivo(nomeArquivo)

			if arquivo != nil && erro == nil {
				informacoesArquivo, _ := arquivo.Stat()
				tamanhoArquivo = strconv.FormatInt(informacoesArquivo.Size(), 10)
				break
			} else {
				Escrever("O arquivo \"" + nomeArquivo + "\" não existe na pasta \"public\". Por favor, tente novamente.")
			}
		}

		detalhamento = nomeArquivo + " " + tamanhoArquivo

	case DELETEFILE:
		detalhamento = campoTexto("Nome do arquivo")

	case SEARCH:
		detalhamento = campoTexto("Texto da busca")

	case GET:
		nome := campoTexto("Nome do arquivo")
		inicio := campoTexto("(OPCIONAL) Iniciar a baixar a partir do byte")
		fim := campoTexto("(OPCIONAL) Baixar até o byte")

		if inicio == "" {
			inicio = "0"
		}

		detalhamento = nome + " " + inicio + "-" + fim

	default:
		detalhamento = ""
	}

	return detalhamento
}

func Iniciar() {
	pterm.Println()

	centroSistemas, _ := pterm.DefaultArea.WithCenter().Start()
	sistemas, _ := pterm.DefaultBigText.WithLetters(putils.LettersFromString("SISTEMAS")).Srender()
	centroSistemas.Update(sistemas)

	centroDistribuidos, _ := pterm.DefaultArea.WithCenter().Start()
	distribuidos, _ := pterm.DefaultBigText.WithLetters(putils.LettersFromString("DISTRIBUIDOS")).Srender()
	centroDistribuidos.Update(distribuidos)
	pterm.Println()
}

func Entrada() string {
	comandos := []string{
		CREATEFILE + ":	adicionar um arquivo",
		DELETEFILE + ":	remover um arquivo",
		SEARCH + ":    	buscar arquivos",
		GET + ":       	baixar arquivo",
		LEAVE + ":     	sair",
	}

	opcaoSelecionada, _ := pterm.DefaultInteractiveSelect.WithDefaultText("\n\nO que deseja fazer?").WithOptions(comandos).Show()
	comandoSelecionado := strings.Split(opcaoSelecionada, ":")[0]
	detalhamento := detalharEntrada(comandoSelecionado)

	pterm.Print("\n\n")
	return comandoSelecionado + " " + detalhamento
}

func Escrever(mensagem string) {
	mensagemFormatada := strings.ReplaceAll(mensagem, "\n", "")
	acao := strings.Split(strings.ToUpper(mensagemFormatada), " ")[0]

	switch acao {
	case CONFIRMJOIN:
		corFundo := pterm.BgLightBlue
		informacao(acao, "Conectado ao servidor", corFundo)

	case CONFIRMCREATEFILE:
		corFundo := pterm.BgLightGreen
		nomeArquivo := strings.Join(strings.Split(mensagemFormatada, " ")[1:], " ")
		texto := "Arquivo \"" + nomeArquivo + "\" criado"
		informacao(acao, texto, corFundo)

	case CONFIRMDELETEFILE:
		corFundo := pterm.BgLightGreen
		nomeArquivo := strings.Join(strings.Split(mensagemFormatada, " ")[1:], " ")
		texto := "Arquivo \"" + nomeArquivo + "\" removido"
		informacao(acao, texto, corFundo)

	case CONFIRMGET:
		corFundo := pterm.BgLightGreen
		nomeArquivo := strings.Join(strings.Split(mensagemFormatada, " ")[1:], " ")
		texto := "Arquivo \"" + nomeArquivo + "\" baixado"
		informacao(acao, texto, corFundo)

	case FILE:
		tabela(mensagem)

	case CONFIRMLEAVE:
		corFundo := pterm.BgLightBlue
		informacao(acao, "Desconectado do servidor", corFundo)
		panic("Fim da comunicação")

	case "":
		corFundo := pterm.BgLightBlue
		informacao("INFORMAÇÃO", "Não houve resposta para a mensagem enviada", corFundo)

	default:
		corFundo := pterm.BgRed
		informacao("ERRO", mensagemFormatada, corFundo)
	}
}
