// Package dotlink cria e atualiza links simbólicos a partir de um manifesto,
// para manter dotfiles em um repositório e espalhá-los pelo $HOME.
//
// Manifesto (uma regra por linha; '#' inicia comentário):
//
//	origem            destino
//	nvim              ~/.config/nvim
//	bashrc            ~/.bashrc
package dotlink

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Regra struct {
	Origem  string // relativo ao diretório do repositório
	Destino string // caminho absoluto após expansão de ~
}

// Ler interpreta o manifesto. home é usado para expandir ~.
func Ler(r io.Reader, home string) ([]Regra, error) {
	var regras []Regra
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		linha := strings.TrimSpace(sc.Text())
		if i := strings.Index(linha, "#"); i >= 0 {
			linha = strings.TrimSpace(linha[:i])
		}
		if linha == "" {
			continue
		}
		campos := strings.Fields(linha)
		if len(campos) != 2 {
			return nil, fmt.Errorf("linha %d: esperado 'origem destino', veio %q", n, linha)
		}
		destino := campos[1]
		if strings.HasPrefix(destino, "~/") {
			destino = filepath.Join(home, destino[2:])
		}
		if !filepath.IsAbs(destino) {
			return nil, fmt.Errorf("linha %d: destino deve ser absoluto ou começar com ~/", n)
		}
		regras = append(regras, Regra{Origem: campos[0], Destino: filepath.Clean(destino)})
	}
	return regras, sc.Err()
}

// Acao descreve o que seria feito com uma regra.
type Acao struct {
	Regra  Regra
	Estado string // "criar", "ok", "substituir", "conflito", "origem-ausente"
}

// Planejar compara o estado atual do disco com as regras, sem alterar nada.
func Planejar(repo string, regras []Regra) []Acao {
	var acoes []Acao
	for _, r := range regras {
		origem := filepath.Join(repo, r.Origem)
		if _, err := os.Lstat(origem); err != nil {
			acoes = append(acoes, Acao{r, "origem-ausente"})
			continue
		}
		info, err := os.Lstat(r.Destino)
		switch {
		case errors.Is(err, os.ErrNotExist):
			acoes = append(acoes, Acao{r, "criar"})
		case err != nil:
			acoes = append(acoes, Acao{r, "conflito"})
		case info.Mode()&os.ModeSymlink != 0:
			alvo, _ := os.Readlink(r.Destino)
			if !filepath.IsAbs(alvo) {
				alvo = filepath.Join(filepath.Dir(r.Destino), alvo)
			}
			if filepath.Clean(alvo) == filepath.Clean(origem) {
				acoes = append(acoes, Acao{r, "ok"})
			} else {
				acoes = append(acoes, Acao{r, "substituir"})
			}
		default:
			// Arquivo ou pasta real no lugar: nunca sobrescrever sem decisão do usuário.
			acoes = append(acoes, Acao{r, "conflito"})
		}
	}
	return acoes
}

// Aplicar executa as ações "criar" e "substituir". Conflitos e origens ausentes são ignorados.
func Aplicar(repo string, acoes []Acao) error {
	for _, a := range acoes {
		origem, err := filepath.Abs(filepath.Join(repo, a.Regra.Origem))
		if err != nil {
			return err
		}
		switch a.Estado {
		case "criar":
		case "substituir":
			if err := os.Remove(a.Regra.Destino); err != nil {
				return err
			}
		default:
			continue
		}
		if err := os.MkdirAll(filepath.Dir(a.Regra.Destino), 0o755); err != nil {
			return err
		}
		if err := os.Symlink(origem, a.Regra.Destino); err != nil {
			return err
		}
	}
	return nil
}
