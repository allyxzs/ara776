package main

// CLI do ARA 776 · Ambientes Efêmeros: demo, analisar, grafico, serve.

import (
	"encoding/json"
	"fmt"
	"os"
)

const versao = "1.0.0"
const portaPadrao = 7760

const ajuda = `ARA 776 · Ambientes Efêmeros — cada PR levanta sua tenda, e desmonta no prazo
Ciclo de vida de ambientes por PR: TTL, custo, órfãos e plano de limpeza.

Uso:
  ara776 demo                        ronda do acampamento de demonstração
  ara776 analisar <ambientes.json>   analisa o seu JSON de ambientes
  ara776 analisar <arquivo> --json   resumo em JSON
  ara776 grafico [caminho]           gera o SVG da ronda (padrão: assets/grafico.svg)
  ara776 serve [porta]               acampamento interativo em http://127.0.0.1:7760/
  ara776 --version                   versão
  ara776 --help                      esta ajuda

Formato: {"referencia":"...","ambientes":[{"pr":412,"branch":"feat/x","autor":"marina",
"criado_horas_atras":9,"ttl_horas":72,"custo_hora":1.85,"pr_status":"aberto","recursos":6}]}
Nenhum ambiente real é criado ou destruído: análise local, sem rede nem telemetria.`

func main() {
	args := os.Args[1:]
	comando := "--help"
	if len(args) > 0 {
		comando = args[0]
	}
	switch comando {
	case "demo":
		fmt.Println("ARA 776 · Ambientes Efêmeros — ronda de demonstração")
		fmt.Print(relatorioTexto(resumoDemo()))
	case "analisar":
		os.Exit(analisarCLI(args[1:]))
	case "grafico":
		caminho := "assets/grafico.svg"
		if len(args) > 1 {
			caminho = args[1]
		}
		if err := os.WriteFile(caminho, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "não consegui escrever", caminho, err)
			os.Exit(1)
		}
		fmt.Println("gráfico da ronda escrito em", caminho)
	case "serve":
		porta := portaPadrao
		if len(args) > 1 {
			fmt.Sscanf(args[1], "%d", &porta)
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "não consegui subir o servidor:", err)
			os.Exit(1)
		}
	case "--version", "-V", "version":
		fmt.Println("ara776", versao)
	case "--help", "-h", "help":
		fmt.Println(ajuda)
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", comando)
		fmt.Println(ajuda)
		os.Exit(1)
	}
}

func analisarCLI(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: ara776 analisar <ambientes.json> [--json]")
		return 1
	}
	dados, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "não consegui ler", args[0], err)
		return 1
	}
	entrada, err := lerEntrada(string(dados))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	r := analisar(entrada)
	for _, a := range args[1:] {
		if a == "--json" {
			saida, _ := json.MarshalIndent(r, "", "  ")
			fmt.Println(string(saida))
			return 0
		}
	}
	fmt.Println("ARA 776 · Ambientes Efêmeros")
	fmt.Print(relatorioTexto(r))
	if r.Orfaos > 0 {
		return 2 // há órfãos: útil para CI local sinalizar
	}
	return 0
}
