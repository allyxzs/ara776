package main

import (
	"strings"
	"testing"
)

func TestDemoDeterministicaEConhecida(t *testing.T) {
	a, b := resumoDemo(), resumoDemo()
	if a.Score != b.Score || a.Total != 8 {
		t.Fatalf("demo instável: %+v", a)
	}
	// ativos 412/415, expirando 408/410, expirados 399/402, órfãos 391/385
	if a.Ativos != 2 || a.Expirando != 2 || a.Expirados != 2 || a.Orfaos != 2 {
		t.Fatalf("contagens inesperadas: %+v", a)
	}
	if a.Score != 100-(2*18+2*12+2*4) {
		t.Fatalf("score inesperado: %d", a.Score)
	}
	if a.EconomiaDia <= 0 || a.RecursosPresos != 9+5+7+5 {
		t.Fatalf("economia/recursos inesperados: %v %d", a.EconomiaDia, a.RecursosPresos)
	}
	// órfãos primeiro na ronda
	if a.Avaliacoes[0].Estado != "orfao" {
		t.Fatalf("primeira avaliação deveria ser órfã: %+v", a.Avaliacoes[0])
	}
}

func TestEstados(t *testing.T) {
	base := Ambiente{PR: 1, Branch: "feat/x", Autor: "ana", CriadoHorasAtras: 10, TTLHoras: 72, CustoHora: 1, PRStatus: "aberto"}
	if avaliar(base).Estado != "ativo" {
		t.Fatal("esperava ativo")
	}
	base.CriadoHorasAtras = 70
	if avaliar(base).Estado != "expirando" {
		t.Fatal("esperava expirando")
	}
	base.CriadoHorasAtras = 80
	if avaliar(base).Estado != "expirado" {
		t.Fatal("esperava expirado")
	}
	base.CriadoHorasAtras = 1
	base.PRStatus = "merged"
	if avaliar(base).Estado != "orfao" {
		t.Fatal("PR merged com tenda de pé é órfão mesmo dentro do TTL")
	}
}

func TestLerEntradaErros(t *testing.T) {
	if _, err := lerEntrada("lixo"); err == nil {
		t.Fatal("JSON inválido deveria falhar")
	}
	if _, err := lerEntrada(`{"ambientes":[]}`); err == nil {
		t.Fatal("lista vazia deveria falhar")
	}
	if _, err := lerEntrada(`{"ambientes":[{"pr":1,"ttl_horas":0}]}`); err == nil {
		t.Fatal("ttl zero deveria falhar")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(graficoSVG(), "ronda do acampamento") {
		t.Fatal("gráfico sem título")
	}
}
