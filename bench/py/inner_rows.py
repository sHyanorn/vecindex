"""Write sets that are searched by inner product as the matrix files train.f32
and test.f32, and say what they are like (bench-results/ann/inner).

usage: python -I inner_rows.py vibe FILE.hdf5 DIR
       python -I inner_rows.py text MODEL REVISION collectionandqueries.tar.gz DIR
       python -I inner_rows.py plays multi_event.parquet DIR
       python -I inner_rows.py unit DIR OUT
       python -I inner_rows.py about DIR...

vibe takes the rows and the first 1,000 queries of a file of VIBE. text embeds
100,000 passages of MS MARCO, drawn at random, and as queries the
first 1,000 of its small dev set. plays factors with ALS which users of
Yambda-50M liked a track or played half of it or more: the rows are the
200,000 tracks with the most such users, and the queries 1,000 users, drawn at
random. unit scales the rows of DIR to length 1. about prints a line for each
set.
"""

import os
import sys
import tarfile

import numpy as np

ROWS, TRACKS, QUERIES, K = 100_000, 200_000, 1000, 10


def write(path, x):
    with open(path, "wb") as f:
        f.write(b"annf32\n\x00" + np.array(x.shape, "<u8").tobytes() + x.astype("<f4").tobytes())


def read(path):
    rows, cols = np.fromfile(path, "<u8", 2, offset=8)
    return np.fromfile(path, "<f4", offset=24).reshape(int(rows), int(cols))


def save(out, rows, queries):
    os.makedirs(out, exist_ok=True)
    write(out + "/train.f32", rows)
    write(out + "/test.f32", queries)


def vibe(file, out):
    import h5py

    with h5py.File(file) as f:
        save(out, f["train"][:], f["test"][:QUERIES])


def text(model, revision, archive, out):
    import torch
    from transformers import AutoModel, AutoTokenizer

    drawn = set(np.random.default_rng(1).choice(8_841_823, ROWS, replace=False).tolist())
    with tarfile.open(archive, "r|gz") as t:
        for m in t:
            if m.name == "collection.tsv":
                rows = [line.decode().split("\t", 1)[1].strip() for i, line in enumerate(t.extractfile(m)) if i in drawn]
            elif m.name == "queries.dev.small.tsv":
                queries = [line.decode().split("\t", 1)[1].strip() for line, _ in zip(t.extractfile(m), range(QUERIES))]
    tokens, net = AutoTokenizer.from_pretrained(model, revision=revision), AutoModel.from_pretrained(model, revision=revision).eval()

    def embed(texts):
        out = np.empty((len(texts), net.config.hidden_size), np.float32)
        order = sorted(range(len(texts)), key=lambda i: len(texts[i]))
        for i in range(0, len(order), 32):
            batch = order[i : i + 32]
            with torch.inference_mode(), torch.autocast("cpu", torch.bfloat16):
                x = net(**tokens([texts[j] for j in batch], padding=True, truncation=True, max_length=512, return_tensors="pt"))
            out[batch] = x.last_hidden_state[:, 0].float().numpy()  # both models take the first token's
        return out

    save(out, embed(rows), embed(queries))


def plays(events, out):
    import pyarrow.compute as pc
    import pyarrow.parquet as pq
    from implicit.als import AlternatingLeastSquares
    from scipy.sparse import csr_matrix

    t = pq.read_table(events, columns=["uid", "item_id", "event_type", "played_ratio_pct"])
    liked = pc.equal(pc.cast(t["event_type"], "string"), "like")
    t = t.filter(pc.or_(liked, pc.fill_null(pc.greater_equal(t["played_ratio_pct"], 50), False)))
    user, track = (np.unique(t[c].to_numpy(), return_inverse=True)[1] for c in ("uid", "item_id"))
    pairs = csr_matrix((np.ones(len(user), np.float32), (user, track)))
    pairs.data[:] = 1  # one for each pair, however often it was played
    most = np.argsort(-np.asarray(pairs.sum(0)).ravel(), kind="stable")[:TRACKS]
    pairs = pairs[:, np.sort(most)]
    als = AlternatingLeastSquares(factors=128, random_state=1)  # else the package's defaults
    als.fit(pairs[pairs.getnnz(1) > 0])  # a user without any of these tracks has no vector
    save(out, als.item_factors, als.user_factors[np.random.default_rng(1).choice(len(als.user_factors), QUERIES, replace=False)])


def lengths(x):
    return np.linalg.norm(x.astype(np.float64), axis=1)


def about(path):
    rows, queries = read(path + "/train.f32"), read(path + "/test.f32")
    n = lengths(rows)
    low, mid, high = np.percentile(n, [1, 50, 99])
    unit = (rows / n[:, None]).astype(np.float32)
    some = np.random.default_rng(1).choice(len(rows), QUERIES, replace=False)
    # The cosine to the nearest row, of the queries and of rows without themselves.
    near = (queries / lengths(queries)[:, None]).astype(np.float32) @ unit.T
    among = unit[some] @ unit.T
    among[np.arange(QUERIES), some] = -1
    # Mahalanobis' distance from the rows, of the queries over that of rows.
    mean = rows.mean(0, dtype=np.float64)
    inverse = np.linalg.pinv(np.cov(rows, rowvar=False, dtype=np.float64))
    far = [np.median(np.sqrt(np.einsum("ij,jk,ik->i", x - mean, inverse, x - mean))) for x in (queries, rows[some])]
    # The ten nearest by inner product: how many are the ten by cosine, and how many rows they are.
    best, cosine = (np.argpartition(-s, K, axis=1)[:, :K] for s in (queries @ rows.T, near))
    same = np.mean([len(np.intersect1d(a, b)) / K for a, b in zip(best, cosine)])
    print(os.path.basename(path), *rows.shape, f"{low / mid:.3f}", f"{high / mid:.3f}", f"{n.max() / mid:.3f}", f"{np.median(near.max(1)):.3f}", f"{np.median(among.max(1)):.3f}", f"{far[0] / far[1]:.2f}", f"{same:.3f}", len(np.unique(best)), sep="\t", flush=True)


command, args = sys.argv[1], sys.argv[2:]
if command == "vibe":
    vibe(*args)
elif command == "text":
    text(*args)
elif command == "plays":
    plays(*args)
elif command == "unit":
    rows = read(args[0] + "/train.f32")
    save(args[1], rows / lengths(rows)[:, None], read(args[0] + "/test.f32"))
else:
    print("set\trows\tvalues\tlength 1%\tlength 99%\tlongest\tcosine of a query\tcosine of a row\tfar\tby cosine\tanswers")
    for path in args:
        about(path)
