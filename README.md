# Video Converter

Conversor de vídeos em lote com ffmpeg que **escolhe automaticamente o melhor encoder disponível**
(GPU ou CPU) e é **configurável por máquina** via flags ou `.env`. Pensado para times com hardware
heterogêneo: NVIDIA, Intel, AMD, Apple Silicon — ou nenhuma GPU dedicada.

## 📑 Índice

> **Não é de tecnologia? Sem problema.** Siga os 3 passos do "Começando" e depois clique no seu caso
> em "Vá direto no seu caso". É só copiar e colar os comandos.

**Começando**
- [Por que usar](#por-que-usar)
- [Passo 1 — Instalar o ffmpeg](#passo-1--instalar-o-ffmpeg)
- [Passo 2 — Compilar o conversor](#passo-2--compilar-o-conversor)
- [Passo 3 — Converter](#passo-3--converter)

**Vá direto no seu caso** (qual máquina você tem?)
- [Não tenho placa de vídeo / quero usar o processador](#-não-tenho-gpu-dedicada-ou-quero-usar-a-cpu)
- [Tenho placa NVIDIA](#-tenho-gpu-nvidia-windows-ou-linux)
- [Tenho Intel (Quick Sync)](#-tenho-intel-com-quick-sync-windows-ou-linux)
- [Tenho placa AMD no Windows](#-tenho-gpu-amd-no-windows)
- [Tenho placa AMD/Intel no Linux](#-tenho-gpu-amd-ou-intel-no-linux)
- [Estou no Mac](#-estou-no-mac)
- [Ajustes comuns (qualidade, sobrescrever)](#ajustes-comuns)

**Referência**
- [Configuração (todas as opções)](#configuração)
- [Rodar com Docker](#docker-cpu-only)
- [Verificação / testes](#verificação)
- [Como funciona (visão técnica)](#como-funciona)

## Por que usar

- **Aceleração por hardware multi-plataforma**: NVENC (NVIDIA), QSV (Intel), AMF (AMD/Windows),
  VAAPI (AMD/Intel no Linux) e VideoToolbox (macOS). Cai para **CPU (libx264/x265/SVT-AV1)** quando
  não há GPU utilizável.
- **À prova de falhas**: antes de usar um encoder, faz um *probe* real (codifica 1 frame). Se a GPU/driver
  não funcionarem de verdade, ele detecta e usa o próximo backend — terminando sempre na CPU.
- **Não engole a máquina**: número de workers por backend, limite de threads na CPU e prioridade (`nice`).
- **Seguro**: grava em arquivo temporário e só renomeia ao concluir (nunca deixa arquivo corrompido),
  pula o que já foi convertido, captura o erro do ffmpeg em log, e encerra limpo no Ctrl-C.

## Passo 1 — Instalar o ffmpeg

O programa usa o `ffmpeg` por baixo, então ele precisa estar instalado e no `PATH`.

| SO | Como instalar | Como conferir |
|---|---|---|
| **Linux (Debian/Ubuntu)** | `sudo apt update && sudo apt install ffmpeg` | `ffmpeg -version` |
| **macOS** | `brew install ffmpeg` | `ffmpeg -version` |
| **Windows** | `winget install Gyan.FFmpeg` (ou baixe em https://ffmpeg.org/download.html e adicione ao PATH) | `ffmpeg -version` no PowerShell |

> No Windows com NVIDIA/AMD e no Mac, o ffmpeg oficial já vem com os encoders de GPU. No Linux,
> os pacotes da distro normalmente incluem NVENC/VAAPI; QSV pode exigir o pacote da Intel.

## Passo 2 — Compilar o conversor

Precisa de **Go 1.22+** (ou pule para a seção [Docker](#docker-cpu-only)).

```bash
git clone https://github.com/PierryMedeiros/video-converter.git
cd video-converter
go build -o video-converter .      # gera o executável ./video-converter (.exe no Windows)
```

## Passo 3 — Converter

O jeito mais simples (recomendado): deixe ele **detectar sozinho** o melhor encoder da sua máquina.

```bash
./video-converter -input ./in -output ./out
```

- `-input`  = pasta com seus vídeos (varre subpastas).
- `-output` = onde salvar. A saída vai para `<output>/<nome-da-pasta-de-entrada>_CONV/`,
  espelhando a estrutura, e os arquivos saem em `.mp4`.

Ele imprime qual encoder escolheu, por exemplo:

```
Detecção de encoder:
  - nvenc: OK — selected
Backend: nvenc (h264_nvenc) | Codec: h264 | Qualidade: 60 | Workers: 2
```

---

## Guia por máquina (qual comando usar)

Não sabe o que sua máquina tem? Use o `auto` acima — ele testa e escolhe. Se quiser **forçar** um
caminho específico, veja seu caso:

### 🟢 Não tenho GPU dedicada (ou quero usar a CPU)
Funciona em qualquer máquina. Use `-intensity` para equilibrar velocidade × uso do processador.

```bash
# balanced (padrão): usa ~metade dos núcleos, máquina continua usável
./video-converter -input ./in -output ./out -backend cpu

# max: usa quase todos os núcleos (mais rápido, máquina fica pesada)
./video-converter -input ./in -output ./out -backend cpu -intensity max

# light: bem leve, pra deixar rodando em segundo plano
./video-converter -input ./in -output ./out -backend cpu -intensity light
```

### 🟩 Tenho GPU NVIDIA (Windows ou Linux)
Usa **NVENC** — muito mais rápido que a CPU.

```bash
./video-converter -input ./in -output ./out -backend nvenc
# Quer arquivos menores com a mesma qualidade? Use HEVC:
./video-converter -input ./in -output ./out -backend nvenc -codec hevc
```

### 🔷 Tenho Intel com Quick Sync (Windows ou Linux)
Usa **QSV** (ótimo em notebooks: rápido e econômico).

```bash
./video-converter -input ./in -output ./out -backend qsv
```

### 🔴 Tenho GPU AMD no Windows
Usa **AMF**.

```bash
./video-converter -input ./in -output ./out -backend amf
```

### 🐧 Tenho GPU AMD ou Intel no Linux
Usa **VAAPI** (precisa de `/dev/dri`). Se o seu render node for diferente, ajuste `-vaapi-device`.

```bash
./video-converter -input ./in -output ./out -backend vaapi
./video-converter -input ./in -output ./out -backend vaapi -vaapi-device /dev/dri/renderD129
```

### 🍎 Estou no Mac
Usa **VideoToolbox** (aceleração da Apple). Qualidade constante funciona melhor no Apple Silicon (M1+).

```bash
./video-converter -input ./in -output ./out -backend videotoolbox
# ou simplesmente deixe no auto, que ele escolhe o videotoolbox sozinho:
./video-converter -input ./in -output ./out
```

> **Dica:** se você forçar uma GPU e ela não estiver disponível, por padrão o programa **avisa e cai
> para a CPU** automaticamente. Para em vez disso *falhar* (útil para confirmar que a GPU está mesmo
> funcionando), adicione `-fallback=false`.

### Ajustes comuns

```bash
# Qualidade (0..100, maior = melhor; padrão 60)
./video-converter -input ./in -output ./out -quality 75

# Sobrescrever saídas já existentes (por padrão ele PULA o que já converteu)
./video-converter -input ./in -output ./out -overwrite

# Sem digitar flags toda vez: copie .env.example para .env e edite (veja abaixo)
```

## Configuração

Precedência: **flags de linha de comando > `.env`/ambiente > padrões**. Copie `.env.example` para `.env`.

| `.env` | Flag | Padrão | Descrição |
|---|---|---|---|
| `INPUT_DIR` | `-input` | (obrigatório) | pasta de entrada |
| `OUTPUT_DIR` | `-output` | (obrigatório) | pasta base de saída |
| `BACKEND` | `-backend` | `auto` | `auto`/`cpu`/`nvenc`/`qsv`/`amf`/`vaapi`/`videotoolbox` |
| `CODEC` | `-codec` | `h264` | `h264`/`hevc`/`av1` |
| `QUALITY` | `-quality` | `60` | 0..100 (maior = melhor) |
| `INTENSITY` | `-intensity` | `balanced` | `light`/`balanced`/`max` |
| `WORKERS` | `-workers` | auto | jobs simultâneos (0 = automático por backend) |
| `THREADS` | `-threads` | derivado | threads do ffmpeg por job (CPU) |
| `EXTENSIONS` | `-ext` | `mp4,mov,mkv,avi` | extensões de entrada (case-insensitive) |
| `OVERWRITE` | `-overwrite` | `false` | sobrescrever saídas existentes |
| `FALLBACK_ON_FAILURE` | `-fallback` | `true` | cair para CPU se o backend falhar |
| `VAAPI_DEVICE` | `-vaapi-device` | `/dev/dri/renderD128` | render node (Linux) |
| `NICE` | `-nice` | `0` | prioridade de escalonamento (Unix) |
| `LOG_DIR` | `-log-dir` | `logs` | pasta de logs de erro (criada só se houver erro) |

### Backends por plataforma

| Backend | SO | Observações |
|---|---|---|
| `nvenc` | Linux/Windows | GPUs NVIDIA. AV1 só em Ada/Blackwell. |
| `qsv` | Linux/Windows | Intel Quick Sync (precisa de iGPU/GPU Intel). |
| `amf` | Windows | GPUs AMD. |
| `vaapi` | Linux | AMD/Intel via `/dev/dri`. |
| `videotoolbox` | macOS | H.264/HEVC; qualidade constante só no Apple Silicon. |
| `cpu` | todos | libx264/libx265/libsvtav1. Fallback garantido. |

> O **knob único de qualidade (0..100)** é mapeado para o controle nativo de cada encoder
> (`crf`/`cq`/`global_quality`/`qp`/`q:v`), para que `QUALITY=60` fique visualmente parecido entre
> máquinas diferentes.

## Docker (CPU-only)

A imagem é intencionalmente **só CPU**: codificação por GPU em container exige passthrough específico
do host (NVIDIA Container Toolkit, `/dev/dri`, etc.) que não cabe numa imagem portátil.

```bash
docker build -t video-converter .
docker run --rm -v "$PWD/in":/app/in -v "$PWD/out":/app/out \
  video-converter -input /app/in -output /app/out
```

## Verificação

```bash
go test ./...        # unitários + integração (gera um clipe com ffmpeg e converte na CPU)
go test -short ./... # só unitários (sem ffmpeg)
```

Checklist manual: pasta com subpastas e extensões mistas (`.mp4/.MOV/.mkv`) → confira a estrutura
espelhada e o `_CONV`; rode de novo → deve **pular** o que já existe; `Ctrl-C` no meio → não sobra
arquivo `.part` nem processo ffmpeg órfão.

## Como funciona

```
config (.env + flags) → detecção + probe funcional → varredura de arquivos
   → pool de workers (errgroup + context) → relatório
```

- Concorrência com `golang.org/x/sync/errgroup` (`SetLimit`) e `context`; `Ctrl-C` mata os ffmpeg em
  andamento via `exec.CommandContext`.
- Adicionar um novo encoder = 1 arquivo implementando a interface `EncoderBackend` + 1 entrada no registry.