"""The same rows in FAISS's HNSW: python -I fa.py NAME DIM SPECIAL"""
import sys, numpy as np, faiss
S = "S/rows/"
name, d, sp = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
faiss.omp_set_num_threads(1)
x = np.fromfile(S + name + "-rows.f32", "<f4").reshape(-1, d); q = np.fromfile(S + name + "-queries.f32", "<f4").reshape(-1, d)
ix = faiss.IndexHNSWFlat(d, 16); ix.hnsw.efConstruction = 200; ix.add(x)
o = faiss.vector_to_array(ix.hnsw.offsets); nb = faiss.vector_to_array(ix.hnsw.neighbors); m0 = ix.hnsw.nb_neighbors(0)
deg = np.mean([(nb[int(a):int(a) + m0] >= 0).sum() for a in o[:-1]])
out = f"faiss {faiss.__version__} {name} links {deg:.1f}"
for ef in (50, 200, 1000):
    ix.hnsw.efSearch = ef; D, I = ix.search(x[sp:], 1); out += f" self{ef} {100*np.mean(D[:,0] > 0):.2f}%"
b = faiss.IndexFlatL2(d); b.add(x[sp:]); T, _ = b.search(q, 10)
for ef in (50, 200):
    ix.hnsw.efSearch = ef; D, I = ix.search(q, 11); g = 0
    for k in range(len(q)):
        keep = [a for a, i in zip(D[k], I[k]) if i >= sp][:10]; g += sum(a <= T[k, 9] * (1 + 1e-6) for a in keep)
    out += f" recall{ef} {g/10/len(q):.4f}"
print(out, flush=True)
