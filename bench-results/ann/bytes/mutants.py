"""Plants one error at a time in the kernels of DotBytes and says which tests of vec fail.

usage: python3 mutants.py > mutants.txt    on amd64 with AVX2, where qemu-aarch64 runs the arm64 tests
"""

import os
import re
import subprocess
import tempfile
from concurrent.futures import ThreadPoolExecutor

ROOT = os.path.realpath(os.path.join(os.path.dirname(__file__), "../../.."))
MORE = "; \\\n\t"  # the end of a line of a macro and the start of the next

# The file, and the errors in it: the texts to replace, each found once or as often as the third value says.
ERRORS = {
    "bytes_amd64.s": {
        "none": [],
        "the sign of a is dropped in a block of 64": [("VPSIGNB Y5, Y7, Y7", "NOP")],
        "a and b change places where one has no sign": [("VPMADDUBSW Y7, Y6, Y7", "VPMADDUBSW Y6, Y7, Y7")],
        "half of the sums is left out": [("VPADDD Y1, Y0, Y0", "NOP")],
        "a block of 32 is left out": [(f"VPADDD Y4, Y0, Y0{MORE}ADDQ $32, AX", "ADDQ $32, AX")],
        "8 values are taken where 7 are left": [("LEAQ 8(AX), R12", "LEAQ 7(AX), R12")],
        "the last value is left out": [(f"CMPQ AX, CX{MORE}JGE  summed", f"LEAQ 1(AX), R12{MORE}CMPQ R12, CX{MORE}JGE  summed")],
        "a last value is read without its sign": [("MOVBLSX (DI)", "MOVBLZX (DI)")],
        "rows: the offset is cut to 32 bits": [("IMULQ CX, DI", "IMULL CX, DI")],
        "rows: one sum more is written": [("VMOVD X0, (R11)", "VMOVQ X0, (R11)")],
        "rows: no ids are taken for some": [("JGE  rowsret", "NOP")],
    },
    "neon_arm64.s": {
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
}


def run(job):
    file, error = job
    with open(f"{ROOT}/vec/{file}") as f:
        source = f.read()
    for old, new, *n in ERRORS[file][error]:
        if source.count(old) != (n or [1])[0]:
            return f"{file}: {error}: {old!r} is there {source.count(old)} times"
        source = source.replace(old, new)
    with tempfile.TemporaryDirectory() as d:
        subprocess.run(f"cp -r go.mod go.sum vec {d}", shell=True, cwd=ROOT, check=True)
        with open(f"{d}/vec/{file}", "w") as f:
            f.write(source)
        arch, emulator = ("amd64", []) if "amd64" in file else ("arm64", ["qemu-aarch64"])
        subprocess.run(["go", "test", "-c", "-o", "t", "./vec"], cwd=d, env=os.environ | {"GOOS": "linux", "GOARCH": arch, "CGO_ENABLED": "0"}, check=True)
        # A crash ends the program, so each group of tests has its own.
        failed = []
        for tests in "TestDotBytes$|Fuzz", "DotBytesRows", "CountEveryValue", "StayInside", "Beyond4GB", "Unaligned", "Words":
            p = subprocess.run([*emulator, f"{d}/t", "-test.run", tests], cwd=f"{d}/vec", capture_output=True, text=True)
            found = re.findall(r"^--- FAIL: (\w+)", p.stdout, re.M)
            failed += found or ([tests + " by a crash"] if p.returncode else [])
    return f"{file}: {error}: {', '.join(failed) or 'no test fails'}"


with ThreadPoolExecutor(os.cpu_count()) as pool:
    print(*pool.map(run, [(file, error) for file in ERRORS for error in ERRORS[file]]), sep="\n")
