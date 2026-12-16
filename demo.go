package main

// Acampamento de demonstração determinístico (dados fictícios fixos,
// referência fixa 2026-12-16 01:45 America/Sao_Paulo).

const jsonDemo = `{
  "referencia": "2026-12-16 01:45 (fictício)",
  "ambientes": [
    {"pr": 412, "branch": "feat/checkout-pix", "autor": "marina", "criado_horas_atras": 9, "ttl_horas": 72, "custo_hora": 1.85, "pr_status": "aberto", "recursos": 6},
    {"pr": 408, "branch": "fix/login-safari", "autor": "rafael", "criado_horas_atras": 70, "ttl_horas": 72, "custo_hora": 1.20, "pr_status": "aberto", "recursos": 4},
    {"pr": 399, "branch": "feat/busca-v2", "autor": "julia", "criado_horas_atras": 120, "ttl_horas": 72, "custo_hora": 2.40, "pr_status": "aberto", "recursos": 9},
    {"pr": 391, "branch": "chore/deps", "autor": "pedro", "criado_horas_atras": 30, "ttl_horas": 72, "custo_hora": 0.95, "pr_status": "merged", "recursos": 5},
    {"pr": 385, "branch": "feat/relatorios", "autor": "ana", "criado_horas_atras": 200, "ttl_horas": 168, "custo_hora": 1.60, "pr_status": "fechado", "recursos": 7},
    {"pr": 415, "branch": "feat/onboarding", "autor": "lucas", "criado_horas_atras": 2, "ttl_horas": 48, "custo_hora": 1.10, "pr_status": "aberto", "recursos": 4},
    {"pr": 410, "branch": "fix/cache-home", "autor": "marina", "criado_horas_atras": 47, "ttl_horas": 48, "custo_hora": 0.80, "pr_status": "aberto", "recursos": 3},
    {"pr": 402, "branch": "feat/export-csv", "autor": "julia", "criado_horas_atras": 96, "ttl_horas": 72, "custo_hora": 1.35, "pr_status": "aberto", "recursos": 5}
  ]
}`

func resumoDemo() Resumo {
	e, err := lerEntrada(jsonDemo)
	if err != nil {
		panic(err)
	}
	return analisar(e)
}
