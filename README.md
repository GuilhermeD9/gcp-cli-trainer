# GCP ACE CLI Trainer

Simulador interativo de terminal (TUI em Go + Bubble Tea) focado na preparação para a certificação **Google Cloud Associate Cloud Engineer (ACE)**.

Pratique comandos `gcloud`, `kubectl`, `gcloud storage` / `gsutil` e `bq` offline, sem precisar subir projetos ou correr risco de cobrança na nuvem.

## Recursos

- **37 cenários práticos da prova ACE** divididos em 8 domínios:
  - Configuração & SDK (`gcloud config`)
  - IAM & Segurança (`gcloud projects`, `gcloud iam`)
  - Compute Engine (`gcloud compute`)
  - GKE & Kubernetes (`gcloud container`, `kubectl`)
  - Networking & VPC (`networks`, `subnets`, `firewall-rules`, `addresses`)
  - Cloud Storage (`gcloud storage` e `gsutil`)
  - BigQuery (`bq`)
  - Cloud Run & Serverless (`gcloud run`, `gcloud functions`, `gcloud app`)
- **Validação semântica inteligente**:
  - Aceita flags em qualquer ordem (`--zone=us-central1-a` ou `--zone us-central1-a`).
  - Aceita valores separados por vírgula em qualquer ordem (ex: `--allow=tcp:80,tcp:443` ou `tcp:443,tcp:80`).
  - Aceita formas equivalentes (ex: `gcloud storage` e `gsutil`, `kubectl deploy` e `deployment`).
  - Mostra diagnóstico exato do erro (flag faltando, valor incorreto, subcomando trocado).
- **Revisão Inteligente com persistência local**:
  - Salva seu histórico em `~/.config/gcp-cli-trainer/progress.json`.
  - Prioriza automaticamente os comandos em que você mais erra e aplica repetição espaçada conforme sua sequência de acertos.
- **Dicas progressivas e explicações de prova** para cada cenário.

## Como rodar

```bash
go run .
```

Ou compile o binário único:

```bash
go build -o gcp-cli-trainer .
./gcp-cli-trainer
```

## Atalhos na tela de prática

| Tecla / Comando | Ação |
| --- | --- |
| `Enter` | Validar comando (ou avançar para o próximo desafio após acertar) |
| `Tab` / `F1` (ou digitar `dica`) | Mostrar próxima dica progressiva |
| `Ctrl+R` / `F2` (ou digitar `resposta`) | Revelar solução canônica + explicação |
| `Ctrl+N` / `F3` | Pular desafio |
| `r` (após resolver/revelar) | Praticar o mesmo desafio novamente |
| `Esc` | Voltar ao menu principal |
| `Ctrl+C` | Sair |

## Testes

```bash
go test ./...
```
