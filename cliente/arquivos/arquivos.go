package arquivos

import (
	"os"
	"path/filepath"
)

func trataErro(erro any) {
	if erro != nil {
		panic(erro)
	}
}

func nomeDiretorio() string {
	diretorio, erro := os.Getwd()
	trataErro(erro)

	return filepath.Join(diretorio, "public")
}

func LerDiretorio() []*os.File {
	diretorio := nomeDiretorio()
	nomesArquivos, erro := os.ReadDir(diretorio)
	trataErro(erro)

	arquivos := []*os.File{}

	for _, nomeArquivo := range nomesArquivos {
		caminhoArquivo := filepath.Join(diretorio, nomeArquivo.Name())
		arquivo, _ := os.Open(caminhoArquivo)
		arquivos = append(arquivos, arquivo)
	}

	return arquivos
}

func CriarArquivo(nome string, conteudo []byte) *os.File {
	diretorio := nomeDiretorio()
	arquivo, erro := os.Create(filepath.Join(diretorio, nome))
	trataErro(erro)

	_, erro = arquivo.Write(conteudo)
	trataErro(erro)

	return arquivo
}

func BuscarArquivo(nome string) (*os.File, error) {
	diretorio := nomeDiretorio()
	caminhoArquivo := filepath.Join(diretorio, nome)
	return os.Open(caminhoArquivo)
}
