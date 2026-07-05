#!/bin/bash
# ============================================================================
# Submete o conjunto planejado de configurações (>= 8, incluindo o baseline).
# Respeita os limites de walltime por número de nós do cluster Atlântica:
#   1 nó -> 16h | 2 nós -> 8h | 4 nós -> 4h | 8 nós -> 2h | 16 nós -> 1h
#
# LEMBRE-SE: máximo de 2 jobs na fila por usuário (o wait_for_slot abaixo já
# trata isso automaticamente).
#
# Cores físicos por nó (Cluster Atlântica, confirmado pelo slide oficial do
# LAD): 2 processadores x 8 cores físicos = 16 cores físicos/nó (32 threads
# lógicas com Hyper-Threading).
# ============================================================================
set -e

# O Atlântica aceita no máximo 2 jobs na fila por usuário. Antes de cada
# submissão, espera até haver uma vaga (checa a cada 30s).
wait_for_slot() {
    while [ "$(squeue -u "$USER" -h -t pending,running | wc -l)" -ge 2 ]; do
        echo "   fila cheia (2/2), aguardando vaga..."
        sleep 30
    done
}

submit() {  # submit <nodes> <ntasks> <tasks_per_node> <walltime> <rótulo>
    wait_for_slot
    echo ">> Submetendo: $5  (nodes=$1 ntasks=$2 tpn=$3 time=$4)"
    sbatch --nodes="$1" --ntasks="$2" --ntasks-per-node="$3" --time="$4" \
           --job-name="mm_$5" par.sbatch
}

# --- Baseline sequencial (rode separadamente) ---
# sbatch seq.sbatch

# --- Fator 1: Escalabilidade (1 nó) ---
submit 1 2  2  16:00:00 esc2
submit 1 4  4  16:00:00 esc4
submit 1 8  8  16:00:00 esc8

# --- Fator 3: Hyperthreading (1 nó, 16 cores físicos) ---
submit 1 16 16 16:00:00 ht_fisico    # P == 16 cores físicos (também serve de esc16)
submit 1 32 32 16:00:00 ht_oversub   # P == 32 (2x cores físicos, usa hyperthreads)

# --- Fator 2: Comunicação via rede (mesmo P, 1 nó vs. múltiplos nós) ---
submit 2 8  4  08:00:00 net8_2no     # comparar com esc8 (8 procs em 1 nó)
submit 2 16 8  08:00:00 net16_2no    # comparar com ht_fisico (16 procs em 1 nó)
submit 4 16 4  04:00:00 net16_4no    # 16 procs ainda mais distribuídos

echo "Submissões concluídas. Acompanhe com: squeue -u \$USER"
