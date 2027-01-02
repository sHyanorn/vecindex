"""First rows of the Cohere set by ranges: python -I part.py DIR ROWS"""
import io, sys, urllib.request
import pyarrow.parquet as pq
import pyarrow as pa
U = "https://assets.zilliz.com/benchmark/cohere_medium_1m/"
class R(io.RawIOBase):
    def __init__(s, u):
        s.u, s.p, s.got = u, 0, 0
        s.n = int(urllib.request.urlopen(urllib.request.Request(u, method="HEAD"), timeout=30).headers["content-length"])
    def seekable(s): return True
    def readable(s): return True
    def tell(s): return s.p
    def seek(s, o, w=0):
        s.p = [0, s.p, s.n][w] + o
        return s.p
    def read(s, k=-1):
        k = s.n - s.p if k < 0 else min(k, s.n - s.p)
        if k <= 0: return b""
        b = urllib.request.urlopen(urllib.request.Request(s.u, headers={"Range": f"bytes={s.p}-{s.p+k-1}"}), timeout=300).read()
        assert len(b) == k
        s.p += k; s.got += k
        return b
for name, out, rows in ("train", "base", int(sys.argv[2])), ("test", "query", 1000):
    r = R(U + name + ".parquet"); f = pq.ParquetFile(r, buffer_size=8 << 20, pre_buffer=False)
    print(name, r.n, "bytes,", f.metadata.num_rows, "rows,", f.num_row_groups, "groups, first of", f.metadata.row_group(0).num_rows, f.schema_arrow.names, flush=True)
    with open(f"{sys.argv[1]}/{out}.f32", "wb") as w:
        for b in f.iter_batches(2000, columns=["emb"]):
            c = b.column(0)[:rows]
            c.flatten().to_numpy().astype("<f4").tofile(w); rows -= len(c)
            if rows <= 0 or r.got > 4e8: break
    print("read", r.got, "bytes", flush=True)
