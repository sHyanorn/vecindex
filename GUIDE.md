# Programs that time filling, building and searching

They were written for a comparison of vecindex with hnswlib, FAISS, USearch, zvec and vecgo. `S` is the working folder, exported before every command; the two folders here go into it, and beside them `data/sift data/cohere dl-sift dl-cohere idx out logs work`.

**Python 3.13**, a venv at `$S/env`: numpy 2.6.0, h5py 3.16.0, pyarrow 27.0.0, faiss-cpu 1.16.1, usearch 2.26.6, and hnswlib from the source of tag v0.9.0.

**Go:** in `gobench`, `go mod tidy`, then `go build -o $S/NAME ./NAME`. To time another version of vecindex add a `replace` to go.mod. `st` also needs vecgo, `zv` and `sz` need zvec-go v0.9.0 cloned into `src/zvec-go-src`, its libraries (`go run ./cmd/download-libs -version v0.9.0` there) and `LD_LIBRARY_PATH=$S/src/zvec-go-src/lib/linux_amd64`. Without them drop these folders and the lines in go.mod.

**Data:**
- SIFT: https://ann-benchmarks.com/sift-128-euclidean.hdf5 as `dl-sift/sift.hdf5`, SHA-256 dd6f0a6ed6b7ebb8934680f861a33ed01ff33991eaee4fd60914d854a0ca5984.
- Cohere, 768 values, in `dl-cohere`, from U=https://assets.zilliz.com/benchmark/cohere_medium_1m: `curl -o test.parquet $U/test.parquet`, `curl -r -4000000 -D h.txt -o tail.bin $U/train.parquet`, `curl -r 0-899999999 -o head.bin $U/train.parquet`.
- `env/bin/python -I src/prep.py $S` takes the first 280,000 rows and finds the true neighbors by a scan. SHA-256 afterwards: `data/cohere/train.f32` 456b5eaf5aebbf9e832938bf391843f76208784e525b916c5027490ec55b4ff0, `test.f32` 03139cf22783b7bac9278264cfc515682a268ca14162e0c850618eebfb811ab3, `truth.i32` 2ec3d6ad95c8830ecbd5e33841f90683a1a370e143007e429f23b5df8958d087; `data/sift/train.f32` ac8e11ed111b09e882bcf0ef1a77ebdd36c89f495bce8fd596603f69c35148e6.

**To fill:** `./st vecindex|vecindex-bytes sift|cohere 200000 1000 0`; the last number is how many documents are replaced afterwards beside two searchers, 40000 in the comparison. `./pf 100000` fills by `Build`, `InsertAll` and a store, and writes the profiles `out/pf-*`; take a multiple of 20,000 rows, or leave out its last line. `src/stores.sh` runs all libraries in turns.

**To search:** `./vi build cohere f32 16`, then `./vi search cohere f32 16 12,20,32,48,72,110,160,240 1500`; `src/table.py` reads the lines.

Nothing else may run on the machine while they measure.
