package dotlink

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLerManifesto(t *testing.T) {
	entrada := "# comentário\nnvim  ~/.config/nvim   # config\n\nbashrc ~/.bashrc\n"
	regras, err := Ler(strings.NewReader(entrada), "/home/ana")
	if err != nil {
		t.Fatal(err)
	}
	if len(regras) != 2 || regras[0].Destino != "/home/ana/.config/nvim" {
		t.Fatalf("regras erradas: %+v", regras)
	}
}

func TestManifestoInvalido(t *testing.T) {
	if _, err := Ler(strings.NewReader("so_uma_coluna\n"), "/h"); err == nil {
		t.Fatal("esperava erro de formato")
	}
	if _, err := Ler(strings.NewReader("x relativo/caminho\n"), "/h"); err == nil {
		t.Fatal("destino relativo deveria ser recusado")
	}
}

func TestPlanoAplicarEIdempotencia(t *testing.T) {
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "dotfiles")
	os.MkdirAll(filepath.Join(repo, "cfg"), 0o755)
	os.WriteFile(filepath.Join(repo, "bashrc"), []byte("x"), 0o644)
	home := filepath.Join(tmp, "home")
	os.MkdirAll(home, 0o755)

	regras := []Regra{
		{Origem: "bashrc", Destino: filepath.Join(home, ".bashrc")},
		{Origem: "cfg", Destino: filepath.Join(home, ".config/cfg")},
		{Origem: "faltando", Destino: filepath.Join(home, ".x")},
	}
	acoes := Planejar(repo, regras)
	if acoes[0].Estado != "criar" || acoes[2].Estado != "origem-ausente" {
		t.Fatalf("plano inesperado: %+v", acoes)
	}
	if err := Aplicar(repo, acoes); err != nil {
		t.Fatal(err)
	}
	if target, _ := os.Readlink(filepath.Join(home, ".bashrc")); target != filepath.Join(repo, "bashrc") {
		t.Fatalf("link errado: %s", target)
	}
	// Segunda rodada: tudo já está ok.
	if acoes := Planejar(repo, regras); acoes[0].Estado != "ok" {
		t.Fatalf("esperava ok, veio %s", acoes[0].Estado)
	}
}

func TestNaoSobrescreveArquivoReal(t *testing.T) {
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "d")
	os.MkdirAll(repo, 0o755)
	os.WriteFile(filepath.Join(repo, "vimrc"), []byte("x"), 0o644)
	destino := filepath.Join(tmp, ".vimrc")
	os.WriteFile(destino, []byte("meu arquivo"), 0o644)

	acoes := Planejar(repo, []Regra{{Origem: "vimrc", Destino: destino}})
	if acoes[0].Estado != "conflito" {
		t.Fatalf("esperava conflito, veio %s", acoes[0].Estado)
	}
	Aplicar(repo, acoes)
	if data, _ := os.ReadFile(destino); string(data) != "meu arquivo" {
		t.Fatal("arquivo real foi sobrescrito")
	}
}
