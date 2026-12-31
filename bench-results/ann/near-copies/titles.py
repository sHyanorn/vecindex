# titles.py LISTINGS MODEL OUT: writes the vectors of 100,000 product titles and
# of 1,000 others as queries, 384 float32 values each, to OUT/train.f32 and
# OUT/test.f32 in the format of bench/py/matrix.py.
#   LISTINGS holds the 16 files listings/metadata/listings_*.json.gz of the
#   Amazon Berkeley Objects dataset (CC BY 4.0), abo-listings.tar unpacked:
#     b7f7ceacb328fa5ab6e143b88e1f948443a877cfc95b67ff09c8ebabd50644e3
#   MODEL holds onnx/model.onnx and tokenizer.json of
#   sentence-transformers/all-MiniLM-L6-v2 (Apache 2.0) at revision
#   1110a243fdf4706b3f48f1d95db1a4f5529b4d41:
#     6fd5d72fe4589f189f8ebc006442dbb529bb7ce38f8082112682524616046452
#     be50c3628f2bf5bb5e3a7f17b1f74611b2561a3a27eeab05e5aa30f411572037
# Ran with Python 3.13, onnxruntime 1.32.0, tokenizers 0.23.3 and numpy 2.5.5.
import glob
import gzip
import json
import os
import random
import sys

import numpy as np
import onnxruntime as ort
from tokenizers import Tokenizer

listings, model, out = sys.argv[1:]
titles = []
for name in sorted(glob.glob(f"{listings}/listings/metadata/listings_*.json.gz")):
    with gzip.open(name, "rt", encoding="utf-8") as f:
        for line in f:
            english = [t["value"].strip() for t in json.loads(line).get("item_name", []) if t.get("language_tag", "").startswith("en")]
            if english and english[0]:
                titles.append(english[0])
random.seed(1)
texts = random.sample(titles, 101000)
tokenizer = Tokenizer.from_file(f"{model}/tokenizer.json")
tokenizer.enable_truncation(128)
tokenizer.enable_padding()
session = ort.InferenceSession(f"{model}/model.onnx", providers=["CPUExecutionProvider"])
order = sorted(range(len(texts)), key=lambda i: len(texts[i]))
vectors = np.empty((len(texts), 384), np.float32)
for b in range(0, len(order), 64):
    batch = tokenizer.encode_batch([texts[i] for i in order[b : b + 64]])
    ids = np.array([e.ids for e in batch], np.int64)
    mask = np.array([e.attention_mask for e in batch], np.int64)
    hidden = session.run(None, {"input_ids": ids, "attention_mask": mask, "token_type_ids": np.zeros_like(ids)})[0]
    weight = mask[:, :, None].astype(np.float32)
    v = (hidden * weight).sum(1) / weight.sum(1)
    vectors[order[b : b + 64]] = v / np.linalg.norm(v, axis=1, keepdims=True)
os.makedirs(out, exist_ok=True)
for name, v in ("train", vectors[:100000]), ("test", vectors[100000:]):
    with open(f"{out}/{name}.f32", "wb") as f:
        f.write(b"annf32\n\x00" + np.array(v.shape, "<u8").tobytes() + v.astype("<f4").tobytes())
rows = vectors[:100000]
sizes = {}
for at in 0.95, 0.98:  # neighbors by the cosine, of a sample
    sizes[at] = np.concatenate([((rows[i : i + 200] @ rows.T) >= at).sum(1) - 1 for i in range(0, 10000, 200)])
print(f"{len(titles)} English titles, {len(set(titles))} different; of the 100,000 taken {len(set(texts[:100000]))} titles and {len(np.unique(rows, axis=0))} vectors are different")
for at, n in sizes.items():
    print(f"of a sample of 10,000 rows {(n >= 32).mean():.1%} have 32 or more others at a cosine of {at} or above and {(n >= 100).mean():.1%} have 100 or more")
