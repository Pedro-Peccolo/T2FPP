#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Gera a análise de desempenho do T2 (FPPD) a partir de resultados.csv.

Saídas:
  - tabela impressa no terminal (Tp mediano, Speedup, Eficiência)
  - tabela_resultados.csv (mesma tabela, para colar no relatório)
  - grafico_speedup.png      (Speedup vs P, com reta ideal Sp = P)
  - grafico_eficiencia.png   (Eficiência vs P, com reta ideal E = 1)
  - grafico_rede.png         (intra-nó vs inter-nós para o mesmo P)
  - estimativa de P (fração paralelizável) pela Lei de Amdahl

Uso:
  python3 gerar_graficos.py [resultados.csv]

Requisitos: pandas, numpy, matplotlib.
"""
import sys
import numpy as np
import pandas as pd
import matplotlib.pyplot as plt


def carregar(caminho):
    df = pd.read_csv(caminho, comment="#")
    # mediana dos 3 tempos; ignora linhas sem dados
    tempos = df[["t1", "t2", "t3"]].apply(pd.to_numeric, errors="coerce")
    df["tp"] = tempos.median(axis=1)
    df = df.dropna(subset=["tp"]).reset_index(drop=True)
    if df.empty:
        sys.exit("Nenhuma linha com tempos preenchidos. Preencha t1,t2,t3 em resultados.csv.")
    return df


def baseline(df):
    # Ts = tempo do baseline sequencial (procs == 1). Se não houver, usa o menor P.
    seq = df[df["procs"] == 1]
    if not seq.empty:
        return float(seq["tp"].iloc[0])
    menor = df.loc[df["procs"].idxmin()]
    print(f"[aviso] sem baseline procs=1; usando P={int(menor['procs'])} como referência.")
    return float(menor["tp"])


def tabela(df, ts):
    df = df.copy()
    df["speedup"] = ts / df["tp"]
    df["eficiencia"] = df["speedup"] / df["procs"]
    cols = ["config", "nodes", "procs", "tp", "speedup", "eficiencia"]
    out = df[cols].copy()
    out.columns = ["Config", "Nos", "Procs", "Tp(med,s)", "Speedup", "Eficiencia"]
    print("\n=== TABELA DE RESULTADOS ===")
    with pd.option_context("display.float_format", lambda x: f"{x:.4f}"):
        print(out.to_string(index=False))
    out.to_csv("tabela_resultados.csv", index=False)
    print("\n[ok] tabela_resultados.csv gravada.")
    return df


def grafico_speedup(df):
    d = df.sort_values("procs")
    p = d["procs"].to_numpy()
    plt.figure(figsize=(7, 5))
    plt.plot(p, d["speedup"], "o-", label="Speedup medido")
    plt.plot(p, p, "k--", label="Speedup ideal (Sp = P)")
    plt.xlabel("Número de processos (P)")
    plt.ylabel("Speedup (Sp = Ts / Tp)")
    plt.title("Speedup vs. Número de processos")
    plt.legend()
    plt.grid(True, alpha=0.3)
    plt.tight_layout()
    plt.savefig("grafico_speedup.png", dpi=150)
    plt.close()
    print("[ok] grafico_speedup.png")


def grafico_eficiencia(df):
    d = df.sort_values("procs")
    plt.figure(figsize=(7, 5))
    plt.plot(d["procs"], d["eficiencia"], "s-", label="Eficiência medida")
    plt.axhline(1.0, color="k", linestyle="--", label="Eficiência ideal (E = 1)")
    plt.xlabel("Número de processos (P)")
    plt.ylabel("Eficiência (E = Sp / P)")
    plt.title("Eficiência vs. Número de processos")
    plt.ylim(0, 1.1)
    plt.legend()
    plt.grid(True, alpha=0.3)
    plt.tight_layout()
    plt.savefig("grafico_eficiencia.png", dpi=150)
    plt.close()
    print("[ok] grafico_eficiencia.png")


def grafico_rede(df):
    # Para cada P presente em mais de uma contagem de nós, compara os tempos.
    pares = df.groupby("procs")["nodes"].nunique()
    ps = pares[pares > 1].index.tolist()
    if not ps:
        print("[aviso] sem pares intra-nó vs inter-nós (mesmo P em nº de nós diferente); "
              "gráfico de rede não gerado.")
        return
    sub = df[df["procs"].isin(ps)].copy()
    plt.figure(figsize=(7, 5))
    largura = 0.35
    xs = np.arange(len(ps))
    nodes_vals = sorted(sub["nodes"].unique())
    for i, nv in enumerate(nodes_vals):
        alturas = []
        for p in ps:
            linha = sub[(sub["procs"] == p) & (sub["nodes"] == nv)]
            alturas.append(float(linha["tp"].iloc[0]) if not linha.empty else 0.0)
        plt.bar(xs + i * largura, alturas, largura, label=f"{nv} nó(s)")
    plt.xticks(xs + largura * (len(nodes_vals) - 1) / 2, [f"P={p}" for p in ps])
    plt.ylabel("Tempo Tp (s)")
    plt.title("Comparação intra-nó vs. inter-nós (mesmo P)")
    plt.legend()
    plt.grid(True, axis="y", alpha=0.3)
    plt.tight_layout()
    plt.savefig("grafico_rede.png", dpi=150)
    plt.close()
    print("[ok] grafico_rede.png")


def amdahl(df, ts):
    # Lei de Amdahl: Sp = 1 / ((1-P) + P/N_proc). Estima P a partir de cada
    # ponto: P = (1 - 1/Sp) / (1 - 1/n)  e reporta a mediana (ignora n=1).
    d = df[df["procs"] > 1].copy()
    if d.empty:
        print("[aviso] sem pontos P>1 para estimar Amdahl.")
        return
    d["sp"] = ts / d["tp"]
    fracs = (1 - 1 / d["sp"]) / (1 - 1 / d["procs"])
    p_est = float(np.median(fracs))
    print("\n=== LEI DE AMDAHL ===")
    print(f"Fração paralelizável estimada (mediana): P ≈ {p_est:.4f} "
          f"({p_est*100:.2f}%)")
    if p_est < 1:
        print(f"Speedup máximo teórico (P->inf): {1/(1-p_est):.2f}x")


def main():
    caminho = sys.argv[1] if len(sys.argv) > 1 else "resultados.csv"
    df = carregar(caminho)
    ts = baseline(df)
    print(f"Ts (baseline) = {ts:.4f} s")
    df = tabela(df, ts)
    grafico_speedup(df)
    grafico_eficiencia(df)
    grafico_rede(df)
    amdahl(df, ts)


if __name__ == "__main__":
    main()
