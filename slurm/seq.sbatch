#!/bin/bash
#SBATCH --job-name=matmul-seq
#SBATCH --nodes=1
#SBATCH --ntasks=1
#SBATCH --time=16:00:00
#SBATCH --output=seq_%j.out

# ============================================================================
# Baseline SEQUENCIAL — mede Ts (tempo sequencial) no cluster Atlântica.
# Executa 3 vezes; use a MEDIANA dos tempos no relatório.
# ============================================================================

cd "$SLURM_SUBMIT_DIR/../sequencial" || exit 1

echo "Compilando versão sequencial..."
go build -o matmul-seq . || { echo "Falha na compilação"; exit 1; }

for run in 1 2 3; do
    echo "===== Sequencial — execução $run/3 ====="
    ./matmul-seq
    echo
done
