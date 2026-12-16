# ARA 776 · Ambientes Efêmeros

![demo do acampamento de tendas](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="logo do ARA 776: tendas de acampamento sob a lua">

> **Cada PR levanta sua tenda — e desmonta no prazo, sem deixar órfã no gramado.**

Gestor local do ciclo de vida de ambientes efêmeros por PR: cada ambiente é
uma **tenda de acampamento** com dono, prazo (TTL) e custo por hora. A ronda
classifica as tendas em ativas, expirando, expiradas e **órfãs** (PR já
fechado/merged e a tenda ainda de pé), soma o custo acumulado, calcula a
economia de desmontar o que venceu e dá uma nota de higiene do acampamento.

## O que faz

- **Estados por tenda**: `ativo` (dentro do TTL), `expirando` (≤ 4h),
  `expirado` (TTL vencido) e `órfão` (PR fechado/merged, ambiente esquecido).
- **Custo de verdade**: acumulado por ambiente, total queimando por hora,
  economia diária ao desmontar expiradas+órfãs e recursos presos liberados.
- **Higiene 0–100** do acampamento e veredito com a próxima ação de cada tenda.
- Ronda ordenada para ação: órfãs e expiradas primeiro.
- CLI com código de saída 2 quando há órfãos (sinal para CI local), API JSON
  e página interativa — tudo **só em 127.0.0.1:7760**, sem rede, sem CDN,
  sem telemetria. Go só com a biblioteca padrão, zero dependências.
- Nenhum ambiente real é criado ou destruído: é análise e planejamento local.

## Demo conferida

```text
$ ./bin/ara776 demo
ARA 776 · Ambientes Efêmeros — ronda de demonstração
Ronda do acampamento · 2026-12-16 01:45 (fictício)
Tendas: 8 (2 ativas, 2 expirando, 2 expiradas, 2 órfãs) · higiene 32/100
Custo acumulado: R$ 906,55 · queimando R$ 11,25/hora
Desmontar expiradas+órfãs economiza R$ 151,20/dia e libera 26 recursos presos.
Veredito: acampamento com tendas abandonadas: desmontar os órfãos hoje

  [ORFAO    ] PR #385  feat/relatorios              ana        restante  -32.0h · acumulado R$ 320,00
              → desmontar já: o PR acabou e a tenda ficou de pé
  [ORFAO    ] PR #391  chore/deps                   pedro      restante   42.0h · acumulado R$ 28,50
              → desmontar já: o PR acabou e a tenda ficou de pé
  [EXPIRADO ] PR #399  feat/busca-v2                julia      restante  -48.0h · acumulado R$ 288,00
              → desmontar: TTL vencido
  [EXPIRADO ] PR #402  feat/export-csv              julia      restante  -24.0h · acumulado R$ 129,60
              → desmontar: TTL vencido
  [EXPIRANDO] PR #408  fix/login-safari             rafael     restante    2.0h · acumulado R$ 84,00
              → avisar o autor: desmonta em poucas horas (renovar TTL se ainda usa)
  [EXPIRANDO] PR #410  fix/cache-home               marina     restante    1.0h · acumulado R$ 37,60
              → avisar o autor: desmonta em poucas horas (renovar TTL se ainda usa)
  [ATIVO    ] PR #412  feat/checkout-pix            marina     restante   63.0h · acumulado R$ 16,65
              → manter: dentro do TTL
  [ATIVO    ] PR #415  feat/onboarding              lucas      restante   46.0h · acumulado R$ 2,20
              → manter: dentro do TTL
```

![print do acampamento ao entardecer](assets/print.png)

![gráfico da ronda](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Nenhuma dependência é baixada.

```bash
./bin/ara776 demo                             # ronda de demonstração
./bin/ara776 analisar exemplo/ambientes.json  # analisa o seu JSON
./bin/ara776 analisar exemplo/ambientes.json --json
./bin/ara776 grafico assets/grafico.svg       # regenera o gráfico (determinístico)
./bin/ara776 serve                            # acampamento em http://127.0.0.1:7760/
make check                                    # vet + testes + gráfico byte a byte + demo
```

Formato do JSON de entrada:

```json
{"referencia": "2026-12-16 01:45", "ambientes": [
  {"pr": 412, "branch": "feat/checkout-pix", "autor": "marina",
   "criado_horas_atras": 9, "ttl_horas": 72, "custo_hora": 1.85,
   "pr_status": "aberto", "recursos": 6}]}
```

`pr_status` aceita `aberto`, `fechado` e `merged`.

## API local

| Rota | Método | Resposta |
|---|---|---|
| `/api/health` | GET | `{"ok":true,"agente":"ara776","nome":"Ambientes Efêmeros","porta":7760}` |
| `/api/demo` | GET | resumo da ronda de demonstração em JSON |
| `/api/analisar` | POST | corpo = JSON de ambientes; devolve o resumo (400 se inválido) |
| `/` | GET | página do acampamento |

## Testes

```bash
go test ./...   # 7 testes: estados, demo determinística, erros, gráfico e HTTP
```

## Privacidade

100% local e privado: o servidor escuta apenas em `127.0.0.1:7760`, nada é
enviado para a nuvem, não há contas, CDN nem telemetria. Os dados de
demonstração são fictícios, com referência fixa.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
