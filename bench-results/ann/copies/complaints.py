# complaints.py DIR: writes the vectors of the complaints data, 50,000 rows and
# 1,000 queries of 384 float32 values, to DIR/complaints/rows.f32 and q.f32.
# DIR holds, with these SHA-256:
#   has-text/train-00000-of-00003.parquet of the dataset
#   BEE-spoke-data/consumer-finance-complaints on Hugging Face at revision
#   088cc7308d4afc2a880f2329d08e2f7a09188ec6, as complaints.parquet
#     60902c32f0a6b3db25a378570d421765d0a15ced396c0c471a9d60e49b38d833
#   onnx/model.onnx and tokenizer.json of sentence-transformers/all-MiniLM-L6-v2
#   at revision 1110a243fdf4706b3f48f1d95db1a4f5529b4d41
#     6fd5d72fe4589f189f8ebc006442dbb529bb7ce38f8082112682524616046452
#     be50c3628f2bf5bb5e3a7f17b1f74611b2561a3a27eeab05e5aa30f411572037
# Ran with Python 3.13, onnxruntime 1.32.0, tokenizers 0.23.3, numpy 2.5.5 and
# pyarrow 27.0.0, in 6 minutes on 4 cores.
import os
import random
import sys

import numpy as np
import onnxruntime as ort
import pyarrow.parquet as pq
from tokenizers import Tokenizer

directory = sys.argv[1]
table = pq.read_table(f"{directory}/complaints.parquet", columns=["Consumer complaint narrative"])
random.seed(1)
picked = random.sample(range(table.num_rows), 57000)[:51000]
texts = [(s or "").strip()[:1500] for s in table.take(picked).column(0).to_pylist()]
tokenizer = Tokenizer.from_file(f"{directory}/tokenizer.json")
tokenizer.enable_truncation(128)
tokenizer.enable_padding()
model = ort.InferenceSession(f"{directory}/model.onnx", providers=["CPUExecutionProvider"])
order = sorted(range(len(texts)), key=lambda i: len(texts[i]))
vectors = np.empty((len(texts), 384), np.float32)
for b in range(0, len(order), 64):
    batch = tokenizer.encode_batch([texts[i] for i in order[b : b + 64]])
    ids = np.array([e.ids for e in batch], np.int64)
    mask = np.array([e.attention_mask for e in batch], np.int64)
    hidden = model.run(None, {"input_ids": ids, "attention_mask": mask, "token_type_ids": np.zeros_like(ids)})[0]
    weight = mask[:, :, None].astype(np.float32)
    v = (hidden * weight).sum(1) / weight.sum(1)
    vectors[order[b : b + 64]] = v / np.linalg.norm(v, axis=1, keepdims=True)
os.makedirs(f"{directory}/complaints", exist_ok=True)
vectors[:50000].tofile(f"{directory}/complaints/rows.f32")
vectors[50000:].tofile(f"{directory}/complaints/q.f32")
_, count = np.unique(vectors[:50000], axis=0, return_counts=True)
print(f"{len(count)} distinct vectors, the largest group has {count.max()}")
