# docs.py DIR: writes 100,000 consumer complaints as documents to
# DIR/docs.jsonl, their vectors of 384 float32 values to DIR/rows.f32, and
# those of 1,000 other complaints as queries to DIR/q.f32. If it is stopped it
# goes on where it was. DIR holds, with these SHA-256:
#   has-text/train-00000-of-00003.parquet of the dataset
#   BEE-spoke-data/consumer-finance-complaints on Hugging Face at revision
#   088cc7308d4afc2a880f2329d08e2f7a09188ec6, as complaints.parquet
#     60902c32f0a6b3db25a378570d421765d0a15ced396c0c471a9d60e49b38d833
#   onnx/model.onnx and tokenizer.json of sentence-transformers/all-MiniLM-L6-v2
#   at revision 1110a243fdf4706b3f48f1d95db1a4f5529b4d41
#     6fd5d72fe4589f189f8ebc006442dbb529bb7ce38f8082112682524616046452
#     be50c3628f2bf5bb5e3a7f17b1f74611b2561a3a27eeab05e5aa30f411572037
# Ran with Python 3.13, onnxruntime 1.32.0, tokenizers 0.23.3, numpy 2.5.5 and
# pyarrow 27.0.0.
import json
import os
import random
import sys

import numpy as np
import onnxruntime as ort
import pyarrow.parquet as pq
from tokenizers import Tokenizer

n, queries, batch = 100_000, 1_000, 64
directory = sys.argv[1]
fields = {"Product": "product", "State": "state", "Company": "company"}
table = pq.read_table(f"{directory}/complaints.parquet", columns=["Consumer complaint narrative", *fields])
random.seed(1)
rows = table.take(random.sample(range(table.num_rows), n + queries)).to_pylist()
texts = [(r["Consumer complaint narrative"] or "").strip()[:500] for r in rows]
with open(f"{directory}/docs.jsonl", "w") as f:
    for i, (r, text) in enumerate(zip(rows[:n], texts)):
        f.write(json.dumps({"id": f"complaint-{i:06d}", "text": text, "fields": {k: r[c] or "" for c, k in fields.items()}}) + "\n")

tokenizer = Tokenizer.from_file(f"{directory}/tokenizer.json")
tokenizer.enable_truncation(128)
tokenizer.enable_padding()
model = ort.InferenceSession(f"{directory}/model.onnx", providers=["CPUExecutionProvider"])
order = sorted(range(len(texts)), key=lambda i: len(texts[i]))
path, done = f"{directory}/all.f32", f"{directory}/done"
start = int(open(done).read()) if os.path.exists(done) else 0
vectors = np.memmap(path, np.float32, "r+" if start else "w+", shape=(len(texts), 384))
for b in range(start, len(order), batch):
    ids_of = order[b : b + batch]
    encoded = tokenizer.encode_batch([texts[i] for i in ids_of])
    ids = np.array([e.ids for e in encoded], np.int64)
    mask = np.array([e.attention_mask for e in encoded], np.int64)
    hidden = model.run(None, {"input_ids": ids, "attention_mask": mask, "token_type_ids": np.zeros_like(ids)})[0]
    weight = mask[:, :, None].astype(np.float32)
    v = (hidden * weight).sum(1) / weight.sum(1)
    vectors[ids_of] = v / np.linalg.norm(v, axis=1, keepdims=True)
    if b // batch % 50 == 0:
        vectors.flush()
        with open(done, "w") as f:
            f.write(str(b + batch))
        print(b, "of", len(order), flush=True)
vectors[:n].tofile(f"{directory}/rows.f32")
vectors[n:].tofile(f"{directory}/q.f32")
_, count = np.unique(vectors[:n], axis=0, return_counts=True)
print(f"{len(count)} distinct vectors, the largest group has {count.max()}")
