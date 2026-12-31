# more.py DIR MORE N: goes on where ../store/docs.py DIR ended. MORE/docs.jsonl and
# MORE/rows.f32 get its 100,000 documents and then those that the same draw takes next,
# without its queries, 20,000 at a time up to N, and MORE/q.f32 is that of DIR. If it is
# stopped it goes on where it was. Same files in DIR and same packages as docs.py.
import json
import os
import random
import shutil
import sys

import numpy as np
import onnxruntime as ort
import pyarrow.parquet as pq
from tokenizers import Tokenizer

old, new, n = sys.argv[1], sys.argv[2], int(sys.argv[3])
first, queries, part, batch = 100_000, 1_000, 20_000, 64
if not os.path.exists(f"{new}/q.f32"):
    for name in ("docs.jsonl", "rows.f32", "q.f32"):
        shutil.copy(f"{old}/{name}", new)
fields = {"Product": "product", "State": "state", "Company": "company"}
table = pq.read_table(f"{old}/complaints.parquet", columns=["Consumer complaint narrative", *fields])
n = min(n, table.num_rows - queries)
random.seed(1)
draw = random.sample(range(table.num_rows), table.num_rows)[first + queries :]

tokenizer = Tokenizer.from_file(f"{old}/tokenizer.json")
tokenizer.enable_truncation(128)
tokenizer.enable_padding()
model = ort.InferenceSession(f"{old}/model.onnx", providers=["CPUExecutionProvider"])


def embed(texts):
    vectors = np.empty((len(texts), 384), np.float32)
    order = sorted(range(len(texts)), key=lambda i: len(texts[i]))
    for b in range(0, len(order), batch):
        encoded = tokenizer.encode_batch([texts[i] for i in order[b : b + batch]])
        ids = np.array([e.ids for e in encoded], np.int64)
        mask = np.array([e.attention_mask for e in encoded], np.int64)
        hidden = model.run(None, {"input_ids": ids, "attention_mask": mask, "token_type_ids": np.zeros_like(ids)})[0]
        weight = mask[:, :, None].astype(np.float32)
        v = (hidden * weight).sum(1) / weight.sum(1)
        vectors[order[b : b + batch]] = v / np.linalg.norm(v, axis=1, keepdims=True)
    return vectors


start = os.path.getsize(f"{new}/rows.f32") // (384 * 4)
with open(f"{new}/docs.jsonl", "r+") as f:  # the rows are written last
    for _ in range(start):
        f.readline()
    f.seek(f.tell())
    f.truncate()
for i in range(start, n, part):
    rows = table.take(draw[i - first : min(i + part, n) - first]).to_pylist()
    texts = [(r["Consumer complaint narrative"] or "").strip()[:500] for r in rows]
    with open(f"{new}/docs.jsonl", "a") as f:
        for k, (r, text) in enumerate(zip(rows, texts), i):
            f.write(json.dumps({"id": f"complaint-{k:06d}", "text": text, "fields": {k: r[c] or "" for c, k in fields.items()}}) + "\n")
    vectors = embed(texts)
    with open(f"{new}/rows.f32", "ab") as f:
        vectors.tofile(f)
    print(i + len(rows), "of", n, flush=True)
