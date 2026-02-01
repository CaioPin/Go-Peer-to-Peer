package variaveis

type Ips interface {
	Criar(ip string)
	Remover(elemento map[string]string)
	Visualizar() map[string]string
}

type IpsArmazenados struct {
	itens        map[string]string
	canalCriar   chan []string
	canalRemover chan string
}

func NovoIpsArmazenados() *IpsArmazenados {
	novo := IpsArmazenados{
		itens:        map[string]string{},
		canalCriar:   make(chan []string),
		canalRemover: make(chan string),
	}
	go novo.start()

	return &novo
}

func (ips *IpsArmazenados) start() {
	for {
		select {
		case novoIp := <-ips.canalCriar:
			copia := ips.Visualizar()
			copia[novoIp[0]] = novoIp[1]
			ips.itens = copia

		case ipRemovido := <-ips.canalRemover:
			delete(ips.itens, ipRemovido)
		}
	}
}

func (ips *IpsArmazenados) Criar(ip []string) {
	ips.canalCriar <- ip
}

func (ips *IpsArmazenados) Remover(ipRemovido string) {
	ips.canalRemover <- ipRemovido
}

func (ips *IpsArmazenados) Visualizar() map[string]string {
	copia := make(map[string]string, len(ips.itens))
	for chave, valor := range ips.itens {
		copia[chave] = valor
	}
	return copia
}
