package main

// Núcleo dos Ambientes Efêmeros: ciclo de vida por PR, TTL, custo e
// limpeza de órfãos. Só biblioteca padrão, tudo local e determinístico.

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Ambiente é uma tenda levantada para um PR.
type Ambiente struct {
	PR               int     `json:"pr"`
	Branch           string  `json:"branch"`
	Autor            string  `json:"autor"`
	CriadoHorasAtras float64 `json:"criado_horas_atras"`
	TTLHoras         float64 `json:"ttl_horas"`
	CustoHora        float64 `json:"custo_hora"`
	PRStatus         string  `json:"pr_status"` // aberto | fechado | merged
	Recursos         int     `json:"recursos"`  // contêineres/volumes da tenda
}

// Entrada é o JSON de acampamento.
type Entrada struct {
	Referencia string     `json:"referencia"`
	Ambientes  []Ambiente `json:"ambientes"`
}

// Avaliacao é o estado de uma tenda na ronda do guarda-parque.
type Avaliacao struct {
	PR             int     `json:"pr"`
	Branch         string  `json:"branch"`
	Autor          string  `json:"autor"`
	Estado         string  `json:"estado"` // ativo | expirando | expirado | orfao
	RestanteHoras  float64 `json:"restante_horas"`
	CustoAcumulado float64 `json:"custo_acumulado"`
	CustoHora      float64 `json:"custo_hora"`
	Recursos       int     `json:"recursos"`
	Acao           string  `json:"acao"`
}

// Resumo é a ronda completa do acampamento.
type Resumo struct {
	Referencia     string      `json:"referencia"`
	Total          int         `json:"total"`
	Ativos         int         `json:"ativos"`
	Expirando      int         `json:"expirando"`
	Expirados      int         `json:"expirados"`
	Orfaos         int         `json:"orfaos"`
	CustoAcumulado float64     `json:"custo_acumulado"`
	CustoHoraTotal float64     `json:"custo_hora_total"`
	EconomiaDia    float64     `json:"economia_dia"` // desmontar expirados+órfãos, por dia
	RecursosPresos int         `json:"recursos_presos"`
	Score          int         `json:"score"` // higiene do acampamento 0-100
	Veredito       string      `json:"veredito"`
	Avaliacoes     []Avaliacao `json:"avaliacoes"`
}

func lerEntrada(texto string) (Entrada, error) {
	var e Entrada
	if err := json.Unmarshal([]byte(texto), &e); err != nil {
		return e, fmt.Errorf("JSON inválido: %w", err)
	}
	if len(e.Ambientes) == 0 {
		return e, fmt.Errorf("nenhum ambiente: esperado {\"ambientes\":[{\"pr\":123,...}]}")
	}
	for _, a := range e.Ambientes {
		if a.PR <= 0 {
			return e, fmt.Errorf("ambiente sem número de PR válido")
		}
		if a.TTLHoras <= 0 {
			return e, fmt.Errorf("PR #%d sem ttl_horas positivo", a.PR)
		}
	}
	if e.Referencia == "" {
		e.Referencia = "ronda sem data"
	}
	return e, nil
}

// avaliar classifica uma tenda: órfã (PR fechado/merged e tenda de pé),
// expirada (TTL vencido), expirando (≤4h) ou ativa.
func avaliar(a Ambiente) Avaliacao {
	restante := a.TTLHoras - a.CriadoHorasAtras
	av := Avaliacao{
		PR: a.PR, Branch: a.Branch, Autor: a.Autor,
		RestanteHoras:  arred2(restante),
		CustoAcumulado: arred2(a.CriadoHorasAtras * a.CustoHora),
		CustoHora:      a.CustoHora,
		Recursos:       a.Recursos,
	}
	status := strings.ToLower(strings.TrimSpace(a.PRStatus))
	switch {
	case status == "fechado" || status == "merged" || status == "closed":
		av.Estado = "orfao"
		av.Acao = "desmontar já: o PR acabou e a tenda ficou de pé"
	case restante <= 0:
		av.Estado = "expirado"
		av.Acao = "desmontar: TTL vencido"
	case restante <= 4:
		av.Estado = "expirando"
		av.Acao = "avisar o autor: desmonta em poucas horas (renovar TTL se ainda usa)"
	default:
		av.Estado = "ativo"
		av.Acao = "manter: dentro do TTL"
	}
	return av
}

func analisar(e Entrada) Resumo {
	r := Resumo{Referencia: e.Referencia, Total: len(e.Ambientes)}
	for _, a := range e.Ambientes {
		av := avaliar(a)
		r.Avaliacoes = append(r.Avaliacoes, av)
		r.CustoAcumulado += av.CustoAcumulado
		r.CustoHoraTotal += a.CustoHora
		switch av.Estado {
		case "ativo":
			r.Ativos++
		case "expirando":
			r.Expirando++
		case "expirado":
			r.Expirados++
			r.EconomiaDia += a.CustoHora * 24
			r.RecursosPresos += a.Recursos
		case "orfao":
			r.Orfaos++
			r.EconomiaDia += a.CustoHora * 24
			r.RecursosPresos += a.Recursos
		}
	}
	// ronda ordenada: órfãos e expirados primeiro (quem desmonta já)
	ordem := map[string]int{"orfao": 0, "expirado": 1, "expirando": 2, "ativo": 3}
	sort.SliceStable(r.Avaliacoes, func(i, j int) bool {
		if ordem[r.Avaliacoes[i].Estado] != ordem[r.Avaliacoes[j].Estado] {
			return ordem[r.Avaliacoes[i].Estado] < ordem[r.Avaliacoes[j].Estado]
		}
		return r.Avaliacoes[i].PR < r.Avaliacoes[j].PR
	})
	r.CustoAcumulado = arred2(r.CustoAcumulado)
	r.CustoHoraTotal = arred2(r.CustoHoraTotal)
	r.EconomiaDia = arred2(r.EconomiaDia)
	desconto := r.Orfaos*18 + r.Expirados*12 + r.Expirando*4
	r.Score = 100 - desconto
	if r.Score < 0 {
		r.Score = 0
	}
	switch {
	case r.Orfaos > 0:
		r.Veredito = "acampamento com tendas abandonadas: desmontar os órfãos hoje"
	case r.Expirados > 0:
		r.Veredito = "TTL vencido em algumas tendas: limpeza programada resolve"
	case r.Expirando > 0:
		r.Veredito = "quase tudo em ordem: só avisar quem está expirando"
	default:
		r.Veredito = "acampamento limpo: cada tenda tem dono e prazo"
	}
	return r
}

func arred2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}

func reais(v float64) string {
	return "R$ " + strings.Replace(fmt.Sprintf("%.2f", v), ".", ",", 1)
}

func relatorioTexto(r Resumo) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Ronda do acampamento · %s\n", r.Referencia)
	fmt.Fprintf(&b, "Tendas: %d (%d ativas, %d expirando, %d expiradas, %d órfãs) · higiene %d/100\n",
		r.Total, r.Ativos, r.Expirando, r.Expirados, r.Orfaos, r.Score)
	fmt.Fprintf(&b, "Custo acumulado: %s · queimando %s/hora\n", reais(r.CustoAcumulado), reais(r.CustoHoraTotal))
	if r.EconomiaDia > 0 {
		fmt.Fprintf(&b, "Desmontar expiradas+órfãs economiza %s/dia e libera %d recursos presos.\n",
			reais(r.EconomiaDia), r.RecursosPresos)
	}
	fmt.Fprintf(&b, "Veredito: %s\n\n", r.Veredito)
	for _, av := range r.Avaliacoes {
		fmt.Fprintf(&b, "  [%-9s] PR #%-4d %-28s %-10s restante %6.1fh · acumulado %s\n",
			strings.ToUpper(av.Estado), av.PR, av.Branch, av.Autor, av.RestanteHoras, reais(av.CustoAcumulado))
		fmt.Fprintf(&b, "              → %s\n", av.Acao)
	}
	b.WriteString("\nDados fictícios e locais: nenhum ambiente real é criado ou destruído por esta ferramenta.\n")
	return b.String()
}
