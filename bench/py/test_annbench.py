"""Tests of the Python runner and the converter. They need the annbench
binary of bench/cmd/annbench: set ANNBENCH to its path.

  ANNBENCH=/path/to/annbench OMP_NUM_THREADS=1 python -m pytest -q bench/py
"""

import importlib.metadata
import json
import os
import subprocess
import sys

import h5py
import numpy as np
import pytest

import annbench
import convert
import matrix

ANNBENCH = os.environ.get("ANNBENCH", "")
needs_go = pytest.mark.skipif(not ANNBENCH, reason="ANNBENCH is not set")


def go(*args):
    return subprocess.run([ANNBENCH, *args], capture_output=True, text=True)


@pytest.fixture(scope="module")
def synth(tmp_path_factory):
    d = str(tmp_path_factory.mktemp("synth"))
    for args in (["synth", "-dir", d, "-n", "2000", "-q", "50", "-dim", "32", "-seed", "11"], ["truth", "-dir", d, "-k", "10", "-workers", "2"]):
        r = go(*args)
        assert r.returncode == 0, r.stderr
    return d


@needs_go
@pytest.mark.parametrize("impl", sorted(annbench.IMPLS))
def test_exact_top10(synth, tmp_path, impl):
    """With ef at least the row count, each Python comparator built, saved and
    loaded returns the exact top 10; IDs shifted by one are caught."""
    train, test = annbench.load_set(synth)
    truth = matrix.read(os.path.join(synth, "truth-ids.i32"), np.int32)
    ix = annbench.IMPLS[impl]()
    graph = str(tmp_path / "g")
    ix.build(train, 16, 100, graph)
    ix.load(train, graph)
    ix.set_ef(2000)
    got = np.vstack([ix.search(test[i : i + 1], 10) for i in range(test.shape[0])]).astype(np.int32)
    assert np.array_equal(got, truth)
    assert not np.any(np.all(got + 1 == truth, axis=1))


@needs_go
@pytest.mark.parametrize("impl", sorted(annbench.IMPLS))
def test_search_records(synth, tmp_path, impl):
    """A build and an untimed and a timed pass through the command line; batch
    mode returns what single mode returns."""
    graph, out = str(tmp_path / "g"), str(tmp_path / "r.jsonl")
    annbench.main(["build", "--impl", impl, "--dir", synth, "--m", "8", "--efc", "50", "--graph", graph])
    for extra in ([], ["--rep", "1", "--batch"]):
        annbench.main(["search", "--impl", impl, "--dataset", "s", "--dir", synth, "--graph", graph,
                       "--m", "8", "--efc", "50", "--ef", "10,40", "--min-pass", "0", "--preheat", "0", "--out", out, *extra])
    recs = [json.loads(line) for line in open(out)]
    assert [(r["ef"], r["mode"], r["timed"]) for r in recs] == [(10, "single", False), (40, "single", False), (10, "batch", True), (40, "batch", True)]
    assert recs[0]["results_sha256"] == recs[2]["results_sha256"] and recs[1]["results_sha256"] == recs[3]["results_sha256"]
    assert recs[0]["recall"] < recs[1]["recall"] <= 1
    assert len(recs[0]["sentinel_ns"]) == 2  # 50 queries: before the first and after the last
    assert recs[0]["queries"] == 50 and recs[0]["repeats"] == 1 and recs[0]["warmup"] == 1000 and recs[0]["preheat_repeats"] == 0


@needs_go
@pytest.mark.parametrize("impl", sorted(annbench.IMPLS))
def test_search_repeats(synth, tmp_path, impl):
    """A pass runs the query set, whole, until its calls add up to --min-pass,
    with the first run's IDs and recall, QPS over every call and sentinels
    counted across runs, in batch mode one between two calls; --preheat runs
    before the first pass."""
    graph, out = str(tmp_path / "g"), str(tmp_path / "r.jsonl")
    annbench.main(["build", "--impl", impl, "--dir", synth, "--m", "8", "--efc", "50", "--graph", graph])
    timed = ["--rep", "1", "--min-pass", "0.05", "--preheat", "0.05"]
    for extra in (["--min-pass", "0", "--preheat", "0"], timed, [*timed, "--batch"]):
        annbench.main(["search", "--impl", impl, "--dataset", "s", "--dir", synth, "--graph", graph,
                       "--m", "8", "--efc", "50", "--ef", "10", "--out", out, *extra])
    untimed, *passes = [json.loads(line) for line in open(out)]
    for r in passes:
        assert r["repeats"] >= 2 and r["total_ns"] >= 0.05e9
        assert r["qps"] == pytest.approx(r["queries"] * r["repeats"] / (r["total_ns"] / 1e9))
        assert r["results_sha256"] == untimed["results_sha256"] and r["recall"] == untimed["recall"]
        batch = r["mode"] == "batch"
        assert len(r["sentinel_ns"]) == (1 + r["repeats"] if batch else 2 + (r["queries"] * r["repeats"] - 1) // annbench.SENTINEL_EVERY)
        assert r["preheat_repeats"] >= 1 and r["preheat_ns"] >= 0.05e9


class Counter:
    """A fake index: every call returns the number of calls so far."""

    def __init__(self):
        self.calls = 0

    def search(self, q, k):
        self.calls += 1
        return np.array([[self.calls]], dtype=np.int64)


def test_run_pass_refuses_other_ids():
    test = np.zeros((10, 4), dtype=np.float32)
    with pytest.raises(ValueError, match="run 2"):
        annbench.run_pass(Counter(), test, 3, False, 1.0)
    with pytest.raises(ValueError, match="run 2"):
        annbench.run_pass(Counter(), test, 3, True, 1.0)
    ids, times, runs, _ = annbench.run_pass(Counter(), test, 3, False, 0)
    assert runs == 1 and len(times) == 10 and ids[0].tolist() == [annbench.WARMUP + 1, -1, -1]


def test_preheat_whole_runs():
    test, ix = np.zeros((10, 4), dtype=np.float32), Counter()
    runs, ns = annbench.preheat(ix, test, 3, 0.01)
    assert runs >= 1 and ix.calls == 10 * runs and ns >= 0.01e9
    assert annbench.preheat(Counter(), test, 3, 0)[0] == 0


def test_timing():
    """Four calls of 1 ms for two queries run twice: 1,000 QPS."""
    total, qps, p50, p99 = annbench.timing(np.full(4, 1_000_000, dtype=np.int64), 4, False)
    assert (total, qps, p50, p99) == (4_000_000, 1000, 1_000_000, 1_000_000)
    assert annbench.timing(np.array([2_000_000]), 4, True)[1:] == (2000, 0, 0)


def test_hnswlib_source():
    """hnswlib is v0.9.0, installed from its repository at d9b3608."""
    d = importlib.metadata.distribution("hnswlib")
    url = json.loads(d.read_text("direct_url.json"))
    assert d.version == "0.9.0"
    assert url["vcs_info"]["commit_id"] == "d9b3608c83d83b46c96e25088cb1d729b29dcfe9", url


def test_faiss_avx2():
    import faiss

    assert "AVX2" in faiss.get_compile_options().split()
    assert faiss.__version__ == "1.16.0"


@needs_go
def test_counts_equal_ann_benchmarks(synth, tmp_path):
    """Per query, the Go recall's counts equal get_recall_values' on every ef
    of a vecindex run, including low ef where they vary."""
    graph = str(tmp_path / "g")
    assert go("build", "-dir", synth, "-m", "4", "-efc", "20", "-graph", graph).returncode == 0
    dump, out = str(tmp_path / "d"), str(tmp_path / "r.jsonl")
    r = go("search", "-dir", synth, "-dataset", "s", "-graph", graph, "-m", "4", "-efc", "20", "-ef", "10,20,40,800", "-out", out, "-dump", dump)
    assert r.returncode == 0, r.stderr
    train, test = annbench.load_set(synth)
    truth = matrix.read(os.path.join(synth, "truth-dist.f64"), np.float64)
    seen = set()
    for ef, rec in zip((10, 20, 40, 800), (json.loads(line) for line in open(out))):
        ids = matrix.read(f"{dump}.ef{ef}.ids.i32", np.int32)
        want = matrix.read(f"{dump}.ef{ef}.counts.i32", np.int32)[:, 0]
        got = annbench.counts(train, test, truth, ids, 10)
        assert np.array_equal(got, want), ef
        assert rec["recall"] == np.mean(got) / 10.0
        seen.update(got.tolist())
    assert len(seen) > 2, seen  # the counts vary, so the comparison can fail


def fixture_hdf5(path, distance="angular", zero_rows=False):
    """An ann-benchmarks-style file: rows of varied length, neighbors by
    cosine distance, or by Euclidean distance for a euclidean file. With
    zero_rows, row 7 and query 3 have length 0, and their cosine distances
    are NaN, as in nytimes-256-angular."""
    rng = np.random.default_rng(5)
    train = (rng.standard_normal((500, 12)) * rng.uniform(0.5, 3, (500, 1))).astype(np.float32)
    test = (rng.standard_normal((20, 12)) * 2).astype(np.float32)
    if zero_rows:
        train[7], test[3] = 0, 0
    if distance == "euclidean":
        d = np.linalg.norm(test.astype(np.float64)[:, None, :] - train.astype(np.float64)[None, :, :], axis=2)
    else:
        with np.errstate(invalid="ignore"):  # the zero rows
            un = train / np.linalg.norm(train, axis=1, keepdims=True)
            d = 1 - (test / np.linalg.norm(test, axis=1, keepdims=True)) @ un.T
    nb = np.argsort(d, axis=1, kind="stable")[:, :100]  # NaN sorts last
    with h5py.File(path, "w") as f:
        f.attrs["distance"] = distance
        f["train"], f["test"], f["neighbors"] = train, test, nb
        f["distances"] = np.take_along_axis(d, nb, axis=1)


@needs_go
def test_convert_and_check(tmp_path, monkeypatch):
    """A converted file passes `annbench check`, also scaled in chunks; a
    converter that skips the unit scaling fails it."""
    src = str(tmp_path / "x.hdf5")
    fixture_hdf5(src)
    monkeypatch.setattr(convert, "CHUNK", 64)
    good = str(tmp_path / "good")
    convert.convert(src, good)
    assert go("truth", "-dir", good, "-k", "100", "-workers", "2").returncode == 0
    r = go("check", "-dir", good)
    assert r.returncode == 0, r.stdout + r.stderr
    assert "20 of 20 queries" in r.stdout
    train = matrix.read(os.path.join(good, "train.f32"), np.float32)
    with h5py.File(src) as f:
        assert np.array_equal(train, convert.scale(f["train"][:]))
    monkeypatch.setattr(convert, "scale", lambda x: np.asarray(x, dtype=np.float32))
    bad = str(tmp_path / "bad")
    convert.convert(src, bad)
    r = go("truth", "-dir", bad, "-k", "100")
    assert r.returncode != 0 and "unit length" in r.stderr


@needs_go
def test_convert_drops_zero_rows(tmp_path):
    """Rows and queries of length 0 are dropped and the file's neighbors
    renumbered, so the rest pass `annbench check`; neighbors left with their
    old IDs fail it."""
    src = str(tmp_path / "x.hdf5")
    fixture_hdf5(src, zero_rows=True)
    out = str(tmp_path / "out")
    convert.convert(src, out)
    train = matrix.read(os.path.join(out, "train.f32"), np.float32)
    test = matrix.read(os.path.join(out, "test.f32"), np.float32)
    with h5py.File(src) as f:
        assert np.array_equal(train, convert.scale(np.delete(f["train"][:], 7, axis=0)))
        assert np.array_equal(test, convert.scale(np.delete(f["test"][:], 3, axis=0)))
        old = np.delete(f["neighbors"][:], 3, axis=0)
    assert go("truth", "-dir", out, "-k", "100", "-workers", "2").returncode == 0
    r = go("check", "-dir", out)
    assert r.returncode == 0, r.stdout + r.stderr
    assert "19 of 19 queries" in r.stdout
    matrix.write(os.path.join(out, "file-ids.i32"), old.astype(np.int32))
    assert go("check", "-dir", out).returncode != 0


@needs_go
@pytest.mark.parametrize("impl", sorted(annbench.IMPLS))
def test_convert_euclidean(tmp_path, impl):
    """A euclidean file converts to its own rows, a row of length 0
    included, and passes `annbench check`; with ef at least the row count,
    each Python comparator returns the exact top 10 by Euclidean distance,
    all of them counted, and an angular check of the same rows fails."""
    src = str(tmp_path / "x.hdf5")
    fixture_hdf5(src, distance="euclidean", zero_rows=True)
    out = str(tmp_path / "out")
    convert.convert(src, out)
    train, test = annbench.load_set(out)
    with h5py.File(src) as f:
        assert np.array_equal(train, f["train"][:]) and np.array_equal(test, f["test"][:])
    assert annbench.read_space(out) == "euclidean"
    assert go("truth", "-dir", out, "-k", "100", "-workers", "2").returncode == 0
    r = go("check", "-dir", out)
    assert r.returncode == 0, r.stdout + r.stderr
    assert "20 of 20 queries" in r.stdout
    truth = matrix.read(os.path.join(out, "truth-ids.i32"), np.int32)[:, :10]
    ix = annbench.IMPLS[impl]("euclidean")
    graph = str(tmp_path / "g")
    ix.build(train, 16, 100, graph)
    ix.load(train, graph)
    ix.set_ef(500)
    got = np.vstack([ix.search(test[i : i + 1], 10) for i in range(test.shape[0])]).astype(np.int32)
    assert np.array_equal(got, truth)
    dist = matrix.read(os.path.join(out, "truth-dist.f64"), np.float64)
    assert annbench.counts(train, test, dist, got, 10, "euclidean").tolist() == [10] * 20
    with open(os.path.join(out, "space"), "w") as f:
        f.write("angular\n")
    with pytest.raises(ValueError, match="unit length"):
        annbench.load_set(out)


def test_inner_product_runners_refuse_euclidean(tmp_path):
    """stream.py and cycle.py score by inner product, so each refuses a
    euclidean set and names its space."""
    d = str(tmp_path / "d")
    os.makedirs(d)
    rng = np.random.default_rng(1)
    matrix.write(os.path.join(d, "train.f32"), rng.standard_normal((100, 4)).astype(np.float32))
    matrix.write(os.path.join(d, "test.f32"), rng.standard_normal((5, 4)).astype(np.float32))
    with open(os.path.join(d, "space"), "w") as f:
        f.write("euclidean\n")
    here, out = os.path.dirname(__file__), str(tmp_path / "out")
    for args in (["stream.py", "--impl", "hnswlib", "--dir", d, "--ops", out, "--out", out, "--search", "10", "--capacity", "100"],
                 ["cycle.py", "--dir", d, "--rows", "100", "--schedule", out, "--out", out]):
        r = subprocess.run([sys.executable, "-E", "-s", os.path.join(here, args[0]), *args[1:]], capture_output=True, text=True)
        assert r.returncode != 0 and "space euclidean" in r.stderr, (args[0], r.returncode, r.stderr[-300:])


def test_convert_refuses(tmp_path):
    src = str(tmp_path / "x.hdf5")
    fixture_hdf5(src, distance="hamming")
    with pytest.raises(ValueError, match="distance"):
        convert.convert(src, str(tmp_path / "out"))
    fixture_hdf5(src, zero_rows=True)
    with h5py.File(src, "r+") as f:
        f["neighbors"][0, 0] = 7  # a row of length 0 among a query's neighbors
    with pytest.raises(ValueError, match="length 0"):
        convert.convert(src, str(tmp_path / "out"))


def test_matrix_round_trip(tmp_path):
    for a in (np.arange(6, dtype=np.float32).reshape(2, 3), np.array([[-1], [7]], dtype=np.int32), np.array([[0.1, 2.0]])):
        p = str(tmp_path / "m")
        matrix.write(p, a)
        b = matrix.read(p, a.dtype.type)
        assert b.dtype == a.dtype and np.array_equal(a, b)
    with pytest.raises(ValueError, match="magic"):
        matrix.read(p, np.float32)


@needs_go
def test_stream_hnswlib(tmp_path):
    """stream.py's hnswlib path on bench/runbooks/synth-ip.yaml: with fewer
    slots than rows inserted it reuses deleted slots, returns only rows live
    at each search step, and at ef above the live rows has recall 1."""
    d, truth, out = str(tmp_path / "d"), str(tmp_path / "truth"), str(tmp_path / "out")
    rb = os.path.join(os.path.dirname(__file__), "..", "runbooks", "synth-ip.yaml")
    ops = str(tmp_path / "ops.tsv")
    for args in (["synth", "-dir", d, "-n", "10000", "-q", "50", "-dim", "32", "-seed", "11"],
                 ["stream-ops", "-runbook", rb, "-name", "synth-ip", "-dir", d, "-out", ops],
                 ["stream-truth", "-runbook", rb, "-name", "synth-ip", "-dir", d, "-workers", "2", "-out", truth]):
        r = go(*args)
        assert r.returncode == 0, r.stderr
    stream = os.path.join(os.path.dirname(__file__), "stream.py")
    r = subprocess.run([sys.executable, "-E", "-s", stream, "--impl", "hnswlib", "--dir", d, "--ops", ops, "--out", out,
                        "--search", "10000", "--capacity", "5625"], capture_output=True, text=True)
    assert r.returncode == 0, r.stderr
    live, searched = set(), 0
    with open(ops) as f:
        for line in f.read().splitlines()[1:]:
            s, op, start, end = line.split("\t")
            rows = range(int(start), int(end))
            if op == "insert":
                live.update(rows)
            elif op == "delete":
                live.difference_update(rows)
            else:
                ids = matrix.read(os.path.join(out, "search10000", f"step{s}.i32"), np.int32)
                assert ids.shape == (50, 10)
                gone = set(ids.ravel().tolist()) - live
                assert not gone, f"step {s}: rows not live returned: {sorted(gone)[:5]}"
                searched += 1
    assert searched == 20
    score = str(tmp_path / "score.tsv")
    r = go("stream-score", "-runbook", rb, "-name", "synth-ip", "-dir", d, "-truth", truth, "-ids", os.path.join(out, "search10000"),
           "-label", "hnswlib", "-out", score)
    assert r.returncode == 0, r.stderr
    with open(score) as f:
        head, *lines = f.read().splitlines()
    col = head.split("\t").index("recall")
    assert len(lines) == 20 and all(l.split("\t")[col] == "1.0000" for l in lines), lines
