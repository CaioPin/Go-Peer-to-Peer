# Go: Peer to Peer!
<img src="./logo.svg" alt="Logo do Go: Peer to Peer!" style="display:block; margin:auto; width: 300px">
<br>
Software para compartilhamento de arquivos utilizando sockets
<br><br><br>

## Para iniciar o servidor
```
cd servidor
go run main.go
```

## Para iniciar o cliente
```
cd cliente
go get ./...
go run main.go {IP DO SERVIDOR}
```