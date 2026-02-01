package variaveis

import "slices"

type Conexoes interface {
	Criar(ip string)
	Adicionar(elemento map[string]map[string]any)
	Remover(elemento map[string]map[string]any)
	Sair(ip string)
	Visualizar() map[string][]map[string]any
}

type ConexoesArmazenadas struct {
	itens          map[string][]map[string]any
	canalCriar     chan string
	canalAdicionar chan map[string]map[string]any
	canalRemover   chan map[string]map[string]any
}

func NovaConexoesArmazenadas() *ConexoesArmazenadas {
	nova := ConexoesArmazenadas{
		itens:          map[string][]map[string]any{},
		canalCriar:     make(chan string),
		canalAdicionar: make(chan map[string]map[string]any),
		canalRemover:   make(chan map[string]map[string]any),
	}
	go nova.start()

	return &nova
}

func (conexoes *ConexoesArmazenadas) start() {
	for {
		select {
		case novoIp := <-conexoes.canalCriar:
			copia := conexoes.Visualizar()
			copia[novoIp] = make([]map[string]any, 0)
			conexoes.itens = copia

		case novoElemento := <-conexoes.canalAdicionar:
			copia := conexoes.Visualizar()
			for chave, valor := range novoElemento {
				elementoRepetido := -1

				for indice, mapa := range copia[chave] {
					if mapa["nome"] == valor["nome"] {
						elementoRepetido = indice
					}
				}
				if elementoRepetido != -1 {
					copia[chave] = slices.Delete(copia[chave], elementoRepetido, elementoRepetido+1)
				}

				copia[chave] = append(copia[chave], valor)
			}
			conexoes.itens = copia

		case elementoRemovido := <-conexoes.canalRemover:
			copia := conexoes.Visualizar()
			for chave, valor := range elementoRemovido {
				itensAuxiliares := make([]map[string]any, 0)

				for _, valorItem := range conexoes.itens[chave] {
					if valorItem["nome"] != valor["nome"] {
						itensAuxiliares = append(itensAuxiliares, valorItem)
					}
				}

				copia[chave] = itensAuxiliares
			}
			conexoes.itens = copia
		}
	}
}

func (conexoes *ConexoesArmazenadas) Criar(ip string) {
	conexoes.canalCriar <- ip
}

func (conexoes *ConexoesArmazenadas) Adicionar(elemento map[string]map[string]any) {
	conexoes.canalAdicionar <- elemento
}

func (conexoes *ConexoesArmazenadas) Remover(elemento map[string]map[string]any) {
	conexoes.canalRemover <- elemento
}

func (conexoes *ConexoesArmazenadas) Sair(ip string) {
	delete(conexoes.itens, ip)
}

func (conexoes *ConexoesArmazenadas) Visualizar() map[string][]map[string]any {
	copia := make(map[string][]map[string]any, len(conexoes.itens))
	for chave, valor := range conexoes.itens {
		copia[chave] = valor
	}
	return copia
}
