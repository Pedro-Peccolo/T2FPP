package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/mvneves/gompi"
)

// N deve ser idêntico ao da versão sequencial para que a verificação de
// corretude (cantos e checksum) coincida bit a bit.
const N = 5000

// ============================================================================
// CAMADA DE ADAPTAÇÃO MPI (pacote github.com/mvneves/gompi)
//
// A versão do pacote `gompi` usada aqui é a pública do repositório
// github.com/mvneves/gompi. Todas as chamadas MPI são concentradas nesta
// camada de adaptação. Se o cluster Atlântica usar uma API diferente, ajuste
// apenas estas funções.
//
// Operações MPI utilizadas (mínimas e universais): Init/Finalize, NewComm,
// GetRank, GetSize, Barrier, Send/Recv e broadcast via Send/Recv.
// ============================================================================

type mpiComm struct {
	c    gompi.Communicator
	rank int
	size int
}

func mpiInit() *mpiComm {
	gompi.Init()
	c := gompi.NewComm(true)
	return &mpiComm{c: c, rank: c.GetRank(), size: c.GetSize()}
}

func (m *mpiComm) finalize() { gompi.Finalize() }

func (m *mpiComm) barrier() { m.c.Barrier() }

// sendF64 envia o slice `buf` (bloqueante) para o processo `to`.
func (m *mpiComm) sendF64(buf []float64, to int) { m.c.Send(buf, to, 0) }

// recvF64 preenche `buf` com dados vindos do processo `from` (bloqueante).
// `buf` já deve ter o tamanho exato esperado.
func (m *mpiComm) recvF64(buf []float64, from int) { m.c.Recv(buf, from, 0) }

// bcastF64 difunde `buf` a partir da raiz (rank 0) para todos os processos.
// Na raiz envia; nos demais processos preenche `buf`.
func (m *mpiComm) bcastF64(buf []float64) {
	bcastViaP2P(m, buf)
}

// --- Fallback (caso a sua versão do gompi não exponha um broadcast tipado) ---
// Difunde B usando apenas Send/Recv ponto a ponto a partir da raiz. Basta
// trocar a chamada `comm.bcastF64(B)` por `bcastViaP2P(comm, B)` no main.
// Funciona, porém com custo O(P) em vez de O(log P).
func bcastViaP2P(m *mpiComm, buf []float64) {
	if m.rank == 0 {
		for w := 1; w < m.size; w++ {
			m.sendF64(buf, w)
		}
	} else {
		m.recvF64(buf, 0)
	}
}

// ============================================================================
// PARTICIONAMENTO POR LINHAS (decomposição de dados)
//
// As N linhas da matriz C são divididas em blocos contíguos entre os P
// processos. Divisão balanceada: os primeiros (N mod P) processos recebem uma
// linha a mais. Cada processo calcula exatamente as linhas do seu bloco, na
// mesma ordem do laço sequencial -> resultado idêntico bit a bit.
// ============================================================================

// rowsForRank devolve (linhaInicial, numeroDeLinhas) do bloco do processo r.
func rowsForRank(r, size int) (start, count int) {
	base := N / size
	rem := N % size
	if r < rem {
		count = base + 1
		start = r * (base + 1)
	} else {
		count = base
		start = rem*(base+1) + (r-rem)*base
	}
	return
}

// multiplyBlock calcula C_local = A_local x B.
//
//	aBlock: rows*N (as `rows` linhas de A pertencentes a este processo)
//	b:      N*N    (matriz B completa)
//	saída:  rows*N (as mesmas linhas de C)
//
// A ordem do laço k é idêntica à da versão sequencial, garantindo que a soma
// em ponto flutuante seja exatamente a mesma.
func multiplyBlock(aBlock, b []float64, rows int) []float64 {
	cBlock := make([]float64, rows*N)
	for i := 0; i < rows; i++ {
		for j := 0; j < N; j++ {
			sum := 0.0
			for k := 0; k < N; k++ {
				sum += aBlock[i*N+k] * b[k*N+j]
			}
			cBlock[i*N+j] = sum
		}
	}
	return cBlock
}

func main() {
	comm := mpiInit()
	defer comm.finalize()

	rank, size := comm.rank, comm.size

	if rank == 0 {
		fmt.Printf("Multiplicação de matrizes %dx%d (MPI, %d processo(s))\n", N, N, size)
	}

	// ------------------------------------------------------------------
	// 1) Geração das matrizes — SOMENTE no mestre (rank 0), na MESMA ordem
	//    e com a MESMA seed da versão sequencial (A inteira, depois B inteira).
	//    Fica FORA da medição de tempo, conforme o enunciado.
	// ------------------------------------------------------------------
	var A, B, C []float64
	if rank == 0 {
		src := rand.NewSource(42)
		rng := rand.New(src)

		A = make([]float64, N*N)
		B = make([]float64, N*N)
		C = make([]float64, N*N)

		for i := range A {
			A[i] = rng.Float64()
		}
		for i := range B {
			B[i] = rng.Float64()
		}
		fmt.Println("Matrizes geradas. Iniciando distribuição + cálculo...")
	} else {
		// Escravos só precisam de B completa (e do seu bloco de A).
		B = make([]float64, N*N)
	}

	// ------------------------------------------------------------------
	// 2) Início da medição: distribuição + cálculo + coleta.
	//    Barreira para sincronizar todos os processos antes do cronômetro.
	// ------------------------------------------------------------------
	comm.barrier()
	start := time.Now()

	// 2a) Difusão de B para todos os processos.
	comm.bcastF64(B) // (alternativa portátil: bcastViaP2P(comm, B))

	// 2b) Distribuição dos blocos de linhas de A.
	myStart, myRows := rowsForRank(rank, size)
	var aBlock []float64
	if rank == 0 {
		// O mestre fica com o seu próprio bloco (sem cópia via rede)...
		aBlock = A[myStart*N : (myStart+myRows)*N]
		// ...e envia o bloco de cada escravo.
		for w := 1; w < size; w++ {
			ws, wr := rowsForRank(w, size)
			comm.sendF64(A[ws*N:(ws+wr)*N], w)
		}
	} else {
		aBlock = make([]float64, myRows*N)
		comm.recvF64(aBlock, 0)
	}

	// 2c) Cálculo local do bloco de C.
	cBlock := multiplyBlock(aBlock, B, myRows)

	// 2d) Coleta dos blocos de C no mestre.
	if rank == 0 {
		// Copia o bloco do próprio mestre.
		copy(C[myStart*N:(myStart+myRows)*N], cBlock)
		// Recebe os blocos dos escravos.
		for w := 1; w < size; w++ {
			ws, wr := rowsForRank(w, size)
			comm.recvF64(C[ws*N:(ws+wr)*N], w)
		}
	} else {
		comm.sendF64(cBlock, 0)
	}

	// Barreira final para garantir que a coleta terminou antes de parar o cronômetro.
	comm.barrier()
	elapsed := time.Since(start)

	// ------------------------------------------------------------------
	// 3) Saída (fora da medição) — somente o mestre imprime.
	//    Verificação idêntica à da versão sequencial.
	// ------------------------------------------------------------------
	if rank == 0 {
		fmt.Printf("\nTempo total (distribuição + cálculo + coleta): %v\n", elapsed)
		fmt.Printf("Tempo total (segundos): %.6f\n", elapsed.Seconds())

		fmt.Printf("\nVerificação (valores nos cantos da matriz C):\n")
		fmt.Printf("  C[0][0]       = %.15f\n", C[0])
		fmt.Printf("  C[0][N-1]     = %.15f\n", C[N-1])
		fmt.Printf("  C[N-1][0]     = %.15f\n", C[(N-1)*N])
		fmt.Printf("  C[N-1][N-1]   = %.15f\n", C[(N-1)*N+(N-1)])

		checksum := 0.0
		for i := range C {
			checksum += C[i]
		}
		fmt.Printf("  Checksum(C)   = %.15f\n", checksum)
	}
}
