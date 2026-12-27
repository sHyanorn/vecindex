"""Plants one error at a time in the kernels of DotBytes and in what hnsw does with
rows of one byte a value, and says which tests fail.

usage: python3 mutants.py [WORDS] > mutants.txt    on amd64 with AVX2, where qemu-aarch64 runs the arm64
                                                   tests; WORDS picks the errors that have them
"""

import os
import re
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor

ROOT = os.path.realpath(os.path.join(os.path.dirname(__file__), "../../.."))
MORE = "; \\\n\t"  # the end of a line of a macro and the start of the next

# The file, and the errors in it: the texts to replace, each found once or as often as the third value says.
ERRORS = {
    "vec/bytes_amd64.s": {
        "none": [],
        "the sign of a is dropped in a block of 64": [("VPSIGNB Y5, Y7, Y7", "NOP")],
        "a and b change places where one has no sign": [("VPMADDUBSW Y7, Y6, Y7", "VPMADDUBSW Y6, Y7, Y7")],
        "half of the sums is left out": [("VPADDD Y1, Y0, Y0", "NOP")],
        "a block of 32 is left out": [(f"VPADDD Y4, Y0, Y0{MORE}ADDQ $32, AX", "ADDQ $32, AX")],
        "a block of 16 is left out": [(f"VPADDD X4, X0, X0{MORE}ADDQ $16, AX", "ADDQ $16, AX")],
        "8 values are taken where 7 are left": [("LEAQ 8(AX), R12", "LEAQ 7(AX), R12")],
        "the last value is left out": [(f"CMPQ AX, CX{MORE}JGE  summed", f"LEAQ 1(AX), R12{MORE}CMPQ R12, CX{MORE}JGE  summed")],
        "a last value is read without its sign": [("MOVBLSX (DI)", "MOVBLZX (DI)")],
        "rows: the offset is cut to 32 bits": [("IMULQ CX, DI", "IMULL CX, DI")],
        "rows: one sum more is written": [("VMOVD X0, (R11)", "VMOVQ X0, (R11)")],
        "rows: no ids are taken for some": [("JGE  rowsret", "NOP")],
    },
    "vec/neon_arm64.s": {
        "none": [],
        "the first products are taken without a sign": [("$0x0e32c214", "$0x2e32c214", 2)],
        "16 values of b are used twice": [("$0x4e338235", "$0x4e328235")],
        "four sums go to another register, which changes no result": [("$0x4e606aa3", "$0x4e606aa1")],
        "four sums are left out": [(f"VADD  V3.S4, V2.S4, V2.S4{MORE}", "")],
        "a block of 32 is left out": [(f"BLT  no32{MORE}BYTES32{MORE}PAIRS0", f"BLT  no32{MORE}BYTES32")],
        "the last value is left out": [(f"ADDS  $8, R2{MORE}BEQ   summed", f"ADDS  $7, R2{MORE}BLE   summed")],
        "a last value is read without its sign": [("MOVB.P 1(R1), R11", "MOVBU.P 1(R1), R11")],
        "one value more is read": [(f"MOVB.P 1(R0), R10{MORE}", f"MOVB.P 1(R0), R10{MORE}MOVB (R0), R11{MORE}")],
        "rows: the bytes of a row are taken as float32": [("ROWS(0, BYTES)", "ROWS(2, BYTES)")],
    },
    "hnsw/bytes.go": {
        "none": [],
        "the codes of the row before stay": [("	clear(row)\n", "")],
        "a row has no offset": [("float32((float64(lo)+float64(hi))/2+0)", "float32(0)")],
        "a code of -128": [("max(c, -127), 127)", "max(c-1, -128), 127)")],
        "a query of NaN is coded": [("n-n != 0 {", "n < 0 {")],
        "the codes come back in another order": [(">> (j % 4 * 8)", ">> (24 - j%4*8)")],
        "the head of a query is not 0": [("	clear(s.q[:headWords])\n", "")],
        "the squares of the query's codes are left out": [(" - h.self // 0", " // 0")],
        "a distance is below 0": [("if d < 0 {", "if false {")],
        "Cosine leaves the length of a row out": [("float64(h.product(g, p)*h.inv) * float64(g.inverse())", "float64(h.product(g, p) * h.inv)")],
        "rows with the same codes are equal whatever their heads": [("slices.Equal(asBytes(a), asBytes(b))", "slices.Equal(codes(a), codes(b))")],
        "rows of one direction are not equal": [("<= 5e-7*step", "<= 0")],
        "a head with NaN is taken": [("!(g.step >= 0 && g.step <= math.MaxFloat32)", "false"), ("!(math.Abs(float64(g.mid)) <= math.MaxFloat32)", "false")],
        "Cosine hashes the step before it is scaled": [("float32(g.step*g.inverse()) * 4096", "float32(g.step) * 4096")],
        "Cosine hashes the middle before it is scaled": [("float32(g.mid*g.inverse()) * 4096", "float32(g.mid) * 4096")],
        "the middle can be -0": [("(float64(lo)+float64(hi))/2+0)", "(float64(lo)+float64(hi))/2)")],
        "rows of one value more than fits are taken": [("math.MaxInt32 / (127 * 127)", "math.MaxInt32/(127*127) + 1")],
        "values from the 4,097th on do not come back": [("for j := range v {\n		c := int8(", "for j := range v[:min(len(v), 4096)] {\n		c := int8(")],
        "Build refuses no length": [("if _, err := inverseLength(v); err != nil {", "if _, err := inverseLength(v); false {")],
    },
    "hnsw/mutable.go": {
        "Grow makes a float32 index": [("Metric: x.metric, Bytes: x.bytes})", "Metric: x.metric})")],
        "Vector returns the words": [("	if m.x.bytes {\n		return m.x.decode", "	if false {\n		return m.x.decode")],
        "NewMutableFrom takes any config": [("if cfg.Bytes != x.bytes {", "if false {")],
    },
    "hnsw/repair.go": {"Repair makes the ring over float32": [("bytes: x.bytes, ", "")]},
    "hnsw/ring.go": {"the ring goes by the inner product": [("return x.byteBetween(i, j, L2)", "return x.byteBetween(i, j, InnerProduct)")]},
    "hnsw/io.go": {
        "a save counts float32": [("w := s.x, s.x.width()", "w := s.x, s.x.dim")],
        "View takes rows beside the file": [("if len(data) > 0 {", "if false {")],
        "WriteTo writes a graph without its rows": [("	if x.bytes {\n		return 0, errors.New", "	if false {\n		return 0, errors.New")],
        "any metric is taken": [("!(bytes && v == int64(InnerProduct))", "!bytes")],
        "ReadMutable takes rows of any length": [("bytes && dim > maxBytesDim || ", "")],
        "View looks at no checksum of the file": [("crc32.ChecksumIEEE(buf[:end]), binary.LittleEndian.Uint32(buf[end:]); got != want", "crc32.ChecksumIEEE(buf[:end]), binary.LittleEndian.Uint32(buf[end:]); false && got != want")],
        "ReadMutable looks at no head": [("err = x.checkBytes(m.used())", "err = nil")],
    },
    "store/file.go": {
        "Open and OpenBytes take each other's stores": [("h.Version != s.version()", "false")],
        "a later version is taken": [("h.Version > versionBytes", "false")],
        "a store in bytes makes an index in float32": [(", Bytes: s.bytes})", "})")],
        "the head of a store in bytes says version 1": [("return head{s.version(), ", "return head{version, ")],
    },
}


def run(job):
    file, error = job
    with open(f"{ROOT}/{file}") as f:
        source = f.read()
    for old, new, *n in ERRORS[file][error]:
        if source.count(old) != (n or [1])[0]:
            return f"{file}: {error}: {old!r} is there {source.count(old)} times"
        source = source.replace(old, new)
    with tempfile.TemporaryDirectory() as d:
        subprocess.run(f"cp -r go.mod go.sum README.md docs vec hnsw store {d}", shell=True, cwd=ROOT, check=True)
        with open(f"{d}/{file}", "w") as f:
            f.write(source)
        package = os.path.dirname(file)
        arch, emulator = ("arm64", ["qemu-aarch64"]) if "arm64" in file else ("amd64", [])
        built = subprocess.run(["go", "test", "-c", "-vet=off", "-o", "t", f"./{package}"], cwd=d, env=os.environ | {"GOOS": "linux", "GOARCH": arch, "CGO_ENABLED": "0"}, capture_output=True, text=True)
        if built.returncode:
            return f"{file}: {error}: does not build: {built.stderr}"
        # A crash ends the program, so each group of tests has its own.
        failed = []
        groups = "TestDotBytes$|Fuzz", "DotBytesRows", "CountEveryValue", "StayInside", "Beyond4GB", "Unaligned", "Words"
        if package == "hnsw":
            groups = "Bytes", "FuzzView|FuzzReadMutable", "TestCopies$", "Exhaustive", "Grow|MutableFrom", "WriteToAmid|InsertConcurrent", "EveryNode"
        if package == "store":
            groups = (".",)
        for tests in groups:
            p = subprocess.run([*emulator, f"{d}/t", "-test.timeout", "3m", "-test.run", tests], cwd=f"{d}/{package}", capture_output=True, text=True, errors="replace")
            found = re.findall(r"^--- FAIL: (\w+)", p.stdout, re.M)
            late = "test timed out" in p.stdout + p.stderr
            failed += found or ([tests + (" by its time" if late else " by a crash")] if p.returncode else [])
            if late:
                break
    return f"{file}: {error}: {', '.join(failed) or 'no test fails'}"


with ThreadPoolExecutor(os.cpu_count()) as pool:
    for line in pool.map(run, [(file, error) for file in ERRORS for error in ERRORS[file] if " ".join(sys.argv[1:]) in f"{file} {error}"]):
        print(line, flush=True)
