# dotlink

Gerenciador de dotfiles por links simbólicos. Você guarda as configurações em um repositório e o `dotlink` cria os links no `$HOME` a partir de um manifesto.

## Manifesto

`manifesto.txt` no repositório:

```
# origem        destino
nvim            ~/.config/nvim
bashrc          ~/.bashrc
```

## Uso

```sh
go build -o dotlink ./cmd/dotlink
./dotlink -repo ~/dotfiles -manifesto ~/dotfiles/manifesto.txt           # só mostra o plano
./dotlink -repo ~/dotfiles -manifesto ~/dotfiles/manifesto.txt -aplicar  # executa
```

Estados possíveis:

- `criar`: o link ainda não existe.
- `ok`: o link já aponta para o lugar certo.
- `substituir`: existe um link apontando para outro lugar. Só este tipo de link é trocado.
- `conflito`: existe um arquivo ou pasta real no destino. **Nunca é sobrescrito.** Mova ou apague você mesmo.
- `origem-ausente`: o arquivo não existe no repositório.

Testes: `go test ./...`.
