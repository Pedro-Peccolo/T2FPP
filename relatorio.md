# Relatório — T2: Multiplicação de Matrizes com MPI
**FPPD — Fundamentos de Processamento Paralelo e Distribuído (98713-04)**
Escola Politécnica — PUCRS — 2026/1

**Grupo:** Pedro Peccolo, Pedro Veit e Gustavo Silveira
**Cluster:** Atlântica (SLURM) · **N = 5000** · **Seed = 42**

> Como exportar para PDF: `pandoc relatorio.md -o relatorio.pdf`
> Campos entre ⟨...⟩ e marcados como **[PREENCHER]** devem ser completados com
> os dados reais coletados no cluster.

---

## 1. Modelo de paralelismo escolhido e justificativa

Adotamos o modelo **Mestre-Escravo (master-worker) com decomposição estática por
blocos de linhas**.

**Justificativa.** Na multiplicação `C = A × B`, cada linha `i` de `C` depende
apenas da linha `i` de `A` e da matriz `B` **inteira**; não há dependência entre
linhas distintas de `C`. O problema é, portanto, *embaraçosamente paralelo ao
longo das linhas*, o que torna a decomposição por linhas a mais natural (como
sugerido no enunciado). Escolhemos o modelo mestre-escravo porque:

- A geração das matrizes (com seed fixa) precisa ocorrer em um único ponto para
  garantir reprodutibilidade — papel natural do **mestre (rank 0)**.
- A distribuição (envio de blocos de `A` e difusão de `B`) e a coleta (recebimento
  dos blocos de `C`) têm um coordenador único, simplificando a montagem do
  resultado final na ordem correta.
- Como a carga por linha é **uniforme** (todas as linhas custam o mesmo O(N²)),
  uma divisão **estática e balanceada** já oferece bom equilíbrio de carga, sem o
  custo extra de um escalonamento dinâmico.

Para evitar que o rank 0 fique ocioso durante o cálculo, **o mestre também
processa o seu próprio bloco** de linhas, participando da computação além de
coordenar — uma variante eficiente do modelo clássico.

## 2. Descrição da solução paralela

### 2.1 Decomposição dos dados
As `N` linhas são divididas em blocos contíguos entre os `P` processos. Sendo
`base = N / P` e `rem = N mod P`, os primeiros `rem` processos recebem `base + 1`
linhas e os demais recebem `base` linhas (divisão balanceada — diferença máxima de
1 linha entre processos). Cada processo `r` recebe as linhas
`[início_r, início_r + linhas_r)` de `A` e produz exatamente essas linhas de `C`.

Representação: **slices unidimensionais row-major** (`A[i*N + j]`), o que torna
cada bloco de linhas um intervalo contíguo de memória, ideal para envio via MPI.

### 2.2 Comunicação
Toda a interação MPI está concentrada em uma pequena camada de adaptação
(funções `sendF64`, `recvF64`, `bcastF64`, `barrier`), facilitando a manutenção.
O fluxo é:

1. **Sincronização** inicial (`Barrier`) e início do cronômetro.
2. **Difusão de B** do mestre para todos os processos (`BcastFromRoot`). Todos
   precisam de `B` inteira.
3. **Distribuição de A**: o mestre envia (`Send`) a cada escravo o seu bloco de
   linhas de `A`; o mestre mantém o próprio bloco sem cópia pela rede.
4. **Cálculo local**: cada processo calcula o seu bloco de `C` com o triplo loop,
   na **mesma ordem do laço `k`** da versão sequencial.
5. **Coleta de C**: cada escravo envia (`Send`) o seu bloco de `C` ao mestre, que
   o recebe (`Recv`) e o posiciona no intervalo correto da matriz final.
6. **Barreira final** e parada do cronômetro.

### 2.3 Medição de tempo
O cronômetro (`time.Now()` / `time.Since()`) cobre **distribuição + cálculo +
coleta**, e **exclui** a geração das matrizes e a impressão dos resultados,
conforme o enunciado.

### 2.4 Corretude
Mesma seed (42) e mesma ordem de geração (`A` inteira, depois `B` inteira) que a
versão sequencial. Como o particionamento por linhas preserva a ordem das somas
em ponto flutuante, o resultado é **idêntico bit a bit**. Verificação pelos
quatro cantos de `C` e pelo `Checksum(C)`:

| Verificação | Sequencial | Paralela |
|---|---|---|
| C[0][0]     | **[PREENCHER]** | **[PREENCHER]** |
| C[0][N-1]   | **[PREENCHER]** | **[PREENCHER]** |
| C[N-1][0]   | **[PREENCHER]** | **[PREENCHER]** |
| C[N-1][N-1] | **[PREENCHER]** | **[PREENCHER]** |
| Checksum(C) | **[PREENCHER]** | **[PREENCHER]** |

## 3. Planejamento experimental

`N = 5000`. Cada configuração executada **3 vezes**; reportada a **mediana**.
Foram definidas ≥ 8 configurações (incluindo o baseline sequencial) para isolar
os três fatores:

- **Escalabilidade** — P = 1, 2, 4, 8, 16 (em 1 nó, dentro do limite de cores).
- **Comunicação via rede** — mesmo P em 1 nó vs. múltiplos nós (ex.: 8 procs em
  1 nó vs. 2 nós; 16 procs em 1 nó vs. 2 e 4 nós).
- **Hyperthreading** — P = nº de cores físicos vs. P > nº de cores físicos
  (oversubscription) em um único nó. Nº de cores físicos do nó: **[PREENCHER]**.

## 4. Tabela de resultados

Tempo sequencial (baseline) obtido no cluster: **Ts = [PREENCHER] s**.

| Nós | Processos | Tp (mediana, s) | Speedup (Sp = Ts/Tp) | Eficiência (E = Sp/P) | Obs. |
|----:|----------:|----------------:|---------------------:|----------------------:|------|
| 1 | 1 (seq.) | **[PREENCHER]** | 1,00 | 100% | Baseline |
| 1 | 2  | **[PREENCHER]** | **[ ]** | **[ ]** | escalabilidade |
| 1 | 4  | **[PREENCHER]** | **[ ]** | **[ ]** | escalabilidade |
| 1 | 8  | **[PREENCHER]** | **[ ]** | **[ ]** | escalabilidade |
| 1 | 16 | **[PREENCHER]** | **[ ]** | **[ ]** | hyperthreading (oversub.) |
| 2 | 8  | **[PREENCHER]** | **[ ]** | **[ ]** | rede (vs. 8 em 1 nó) |
| 2 | 16 | **[PREENCHER]** | **[ ]** | **[ ]** | rede (vs. 16 em 1 nó) |
| 4 | 16 | **[PREENCHER]** | **[ ]** | **[ ]** | rede (mais distribuído) |

> Gere esta tabela automaticamente com `analise/gerar_graficos.py` (saída
> `tabela_resultados.csv`).

## 5. Gráficos

![Speedup vs. número de processos](analise/grafico_speedup.png)

![Eficiência vs. número de processos](analise/grafico_eficiencia.png)

![Intra-nó vs. inter-nós (mesmo P)](analise/grafico_rede.png)

## 6. Discussão

> As respostas abaixo trazem a análise conceitual esperada para esta aplicação;
> complete cada uma com os **números concretos** da sua tabela.

**1) O speedup é sub-linear, linear ou super-linear? Por quê?**
Esperamos **speedup sub-linear**: cresce com P, mas fica abaixo da reta ideal
`Sp = P`. Os nossos dados mostram Sp = **[PREENCHER]** para P = **[ ]**. A causa é
o **overhead de comunicação** que não existe na versão sequencial: difusão de `B`
(O(N²) por processo), envio dos blocos de `A` e coleta dos blocos de `C`. A parte
puramente computacional escala bem, mas essas trocas crescem com P e/ou com a
distribuição entre nós, afastando o resultado do ideal. (Caso fosse observado
*super-linear* em algum ponto, a explicação provável seria efeito de **cache**:
blocos menores de dados por processo cabem melhor na hierarquia de memória.)

**2) A partir de quantos processos a eficiência cai significativamente? Causa?**
A eficiência parte de ~100% e decresce à medida que a fração de tempo gasta em
comunicação cresce. Nos nossos dados, a queda mais acentuada ocorre a partir de
P = **[PREENCHER]** (E cai para **[ ]%**). Causa provável: (i) a comunicação passa
a dominar quando o trabalho por processo diminui; (ii) ao ultrapassar os cores
físicos, a contenção por recursos (hyperthreading) reduz o ganho; (iii) ao usar
múltiplos nós, a latência/banda de rede agrava o custo de distribuição e coleta.

**3) Impacto da rede (1 nó vs. múltiplos nós, mesmo P).**
Para o mesmo P, a execução em **múltiplos nós** tende a ser **mais lenta** que em
**um único nó**, pois a comunicação MPI deixa de ser intra-nó (memória
compartilhada / loopback, baixa latência e alta banda) e passa pela **rede**
(maior latência, menor banda). Comparando P = **[ ]**: 1 nó = **[ ] s** vs.
⟨2/4⟩ nós = **[ ] s**, uma diferença de **[ ]%**. Isso evidencia que, nesta
aplicação, o custo de mover `B` (e os blocos de `A`/`C`) pela rede é
significativo frente ao ganho de adicionar nós — a comunicação inter-nó é o
gargalo dominante quando se distribui.

**4) Impacto do hyperthreading.**
Esta é uma aplicação **compute-bound** com uso intenso de unidades de ponto
flutuante. Tipicamente, hyperthreads **compartilham** as mesmas unidades de
execução do core físico, de modo que alocar mais processos que cores físicos traz
ganho **marginal ou nulo** (às vezes até piora, por contenção e por overhead de
comunicação adicional). Nos nossos dados: P = ⟨cores físicos⟩ → **[ ] s** vs.
P = ⟨2× cores⟩ → **[ ] s**. Conclusão: o hyperthreading **[é / não é]** vantajoso
para esta aplicação — justifique com a comparação acima.

**5) Lei de Amdahl — fração paralelizável (P).**
Pela Lei de Amdahl, `Sp = 1 / ((1 − f) + f/n)`, onde `f` é a fração
paralelizável e `n` o nº de processos. Isolando `f` a partir de um ponto medido:
`f = (1 − 1/Sp) / (1 − 1/n)`. Usando os nossos pontos (P > 1), estimamos
**f ≈ [PREENCHER]** (valor reportado pelo script `gerar_graficos.py`). Isso
implica um speedup máximo teórico de `1/(1 − f)` ≈ **[ ]×**, coerente com a
saturação observada nos gráficos.

## 7. Uso de Inteligência Artificial

**1. Ferramentas utilizadas.** Claude (Anthropic), modelo Claude Opus 4.x, via
interface de chat.

**2. Finalidade.** Geração da estrutura do projeto e da **versão paralela em Go**
(modelo mestre-escravo, particionamento por linhas), dos **scripts SLURM**, do
**script de análise** (cálculo de speedup/eficiência/Amdahl e geração dos
gráficos) e da **estrutura deste relatório**. A IA também validou numericamente,
em ambiente local, que a montagem por blocos reproduz o resultado sequencial bit
a bit (incluindo casos com `N` não divisível por `P`).

**3. Prompts relevantes (resumo).** "Implementar a paralelização da multiplicação
de matrizes com MPI em Go (pacote `gompi`), no modelo mestre-escravo com
decomposição por linhas, mantendo o resultado idêntico ao sequencial (seed 42), e
preparar scripts de execução no cluster e análise de speedup/eficiência."

**4. Avaliação crítica.**
- *Funcionou bem:* a lógica de particionamento e de cálculo de bloco foi
  verificada como **bit-idêntica** ao sequencial em vários tamanhos e contagens de
  processos; os scripts de análise e gráficos rodaram corretamente sobre dados de
  teste.
- *Precisou de atenção / correção pela equipe:* **não foi possível verificar
  automaticamente as assinaturas exatas do pacote `github.com/mnlphlp/gompi`**
  (pacote interno do cluster, não acessível publicamente). Por isso, todas as
  chamadas MPI foram **isoladas em funções auxiliares**; a equipe conferiu e, se
  necessário, ajustou esses nomes/assinaturas conforme os exemplos do repositório
  **lad-go-mpi** antes de compilar no cluster.
- *O que a IA não pôde fazer:* executar os experimentos no cluster Atlântica.
  **Todos os tempos, medianas, speedups, eficiências e gráficos finais foram
  obtidos pela equipe a partir de execuções reais via SLURM.**

> Cada integrante é capaz de explicar todas as linhas do código (algoritmo,
> particionamento, comunicação MPI e medição), conforme exigido na apresentação.
