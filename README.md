# T2 — Multiplicação de Matrizes com MPI (FPPD 2026/1)

Implementação sequencial (baseline) e paralela com MPI (Go + `github.com/mnlphlp/gompi`)
da multiplicação de matrizes `C = A × B` (N×N, algoritmo ingênuo O(N³)), para
execução no cluster **Atlântica** via SLURM.

## Estrutura

```
t2-matmul-mpi/
├── sequencial/        # baseline (triplo loop)
│   ├── main.go
│   └── go.mod
├── paralelo/          # versão MPI (mestre-escravo, decomposição por linhas)
│   ├── main.go
│   └── go.mod
├── slurm/             # scripts de submissão
│   ├── seq.sbatch     # baseline sequencial
│   ├── par.sbatch     # paralelo (parametrizável por nós/processos)
│   └── run_all.sh     # submete o conjunto planejado de experimentos
├── analise/
│   ├── resultados.csv        # PREENCHER com os tempos do cluster
│   └── gerar_graficos.py     # gera tabela + gráficos + estimativa de Amdahl
├── relatorio.md       # modelo do relatório (preencher com os dados reais)
└── README.md
```

## Modelo de paralelismo (resumo)

**Mestre-escravo com decomposição estática por blocos de linhas.** As linhas de
A (e, portanto, de C) são divididas em blocos contíguos entre os P processos
(divisão balanceada: os primeiros `N mod P` processos recebem uma linha extra).
O rank 0 (mestre) gera A e B, difunde B para todos, envia a cada escravo o seu
bloco de A, **também calcula o seu próprio bloco** (para não ficar ocioso) e
coleta os blocos de C dos escravos. A ordem do laço `k` é idêntica à da versão
sequencial, garantindo resultado **idêntico bit a bit** (mesma seed = 42).

## Pré-requisitos no cluster

> Confirme os módulos e o lançador (`mpirun`/`srun`) exatos no repositório de
> referência **lad-go-mpi**. A versão paralela usa **cgo** e normalmente exige
> um wrapper MPI como compilador C.

```bash
module load go            # ou caminho do Go disponível no cluster
module load openmpi       # ou mpich (conforme o cluster)
export CC=mpicc           # cgo do gompi costuma precisar do wrapper MPI
```

## Compilação

```bash
# Sequencial
cd sequencial && go build -o matmul-seq . && cd ..

# Paralelo (resolve o pacote gompi; pode exigir GOPROXY/credenciais do cluster)
cd paralelo && go build -o matmul-par . && cd ..
```

## Execução

```bash
# Baseline sequencial (mede Ts)
cd slurm && sbatch seq.sbatch

# Um experimento paralelo manual (ex.: 2 nós, 8 processos, 4 por nó):
sbatch --nodes=2 --ntasks=8 --ntasks-per-node=4 --time=08:00:00 par.sbatch

# Todos os experimentos planejados de uma vez (respeita os limites de walltime):
bash run_all.sh
```

Limites de walltime por nº de nós (Atlântica): 1→16h, 2→8h, 4→4h, 8→2h, 16→1h.
Máximo de **2 jobs na fila** por usuário.

### Descobrir o nº de cores físicos (para o fator hyperthreading)

```bash
srun --nodes=1 --ntasks=1 lscpu | grep -E 'Core|Socket|Thread'
```

Ajuste em `run_all.sh` as configurações `P == cores físicos` vs `P > cores físicos`.

## Análise

1. Preencha `analise/resultados.csv` com os 3 tempos medidos por configuração
   (o script usa a **mediana**).
2. Gere tabela e gráficos:

```bash
cd analise && python3 gerar_graficos.py resultados.csv
```

Saídas: `tabela_resultados.csv`, `grafico_speedup.png`, `grafico_eficiencia.png`,
`grafico_rede.png`, e a estimativa da fração paralelizável (Lei de Amdahl).

## Verificação de corretude

Ambas as versões usam seed 42 e imprimem `C[0][0]`, `C[0][N-1]`, `C[N-1][0]`,
`C[N-1][N-1]` e o `Checksum(C)`. Os valores devem ser **idênticos** entre a
versão sequencial e a paralela, para qualquer número de processos.
