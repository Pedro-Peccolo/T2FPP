#!/bin/bash
# ============================================================================
# Versão PARALELA (MPI) — script parametrizável.
#
# NÃO submeta este arquivo diretamente: ele é chamado por run_all.sh, que passa
# --nodes, --ntasks e --ntasks-per-node por linha de comando. Exemplo manual:
#
#   sbatch --nodes=2 --ntasks=8 --ntasks-per-node=4 --time=08:00:00 par.sbatch
#
# Cada submissão roda o binário 3 vezes; use a MEDIANA no relatório.
# ============================================================================
#SBATCH --job-name=matmul-par
#SBATCH --output=par_%j.out

# Setup confirmado no repositório de referência lad-go-mpi (setup.sh):
# Go e OpenMPI já estão no PATH por padrão no Atlântica; só falta apontar o
# pkg-config para o OpenMPI, que o cgo do gompi precisa para compilar.
export PKG_CONFIG_PATH=/LADAPPs/OpenMPI/openmpi-4.1.1/lib/pkgconfig

cd "$SLURM_SUBMIT_DIR/../paralelo" || exit 1

echo "Compilando versão paralela (cgo + MPI)..."
go build -o matmul-par . || { echo "Falha na compilação"; exit 1; }

echo "Config: nodes=$SLURM_NNODES ntasks=$SLURM_NTASKS tasks/node=$SLURM_NTASKS_PER_NODE"
for run in 1 2 3; do
    echo "===== Paralelo P=$SLURM_NTASKS nós=$SLURM_NNODES — execução $run/3 ====="
    # Use mpirun OU srun conforme a configuração do cluster (ver lad-go-mpi):
    mpirun -np "$SLURM_NTASKS" ./matmul-par
    # Alternativa: srun ./matmul-par
    echo
done
