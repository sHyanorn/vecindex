"""Plants one error at a time in vec/neon_arm64.s and says which tests of vec fail.

usage: python3 mutants.py > mutants.txt    on arm64, or where qemu-aarch64 is installed
"""

import os
import platform
import re
import subprocess
import tempfile
from concurrent.futures import ThreadPoolExecutor

ROOT = os.path.realpath(os.path.join(os.path.dirname(__file__), "../../.."))
EMULATOR = [] if platform.machine() in ("aarch64", "arm64") else ["qemu-aarch64"]
SOURCE = open(f"{ROOT}/vec/neon_arm64.s").read()
MORE = "; \\\n\t"  # the end of a line of a macro and the start of the next

# The error, and the texts to replace, each found once or as often as the third value says.
ERRORS = {
    "none": [],
    "float32: two registers of sums change places in a block of 32": [("$0x4e30d442", "$0x4e30d463"), ("$0x4e31d463", "$0x4e31d442")],
    "float32: a block of 8 goes to other sums": [(f"EIGHT(TERMS, ADD0){MORE}SUBS $8", f"EIGHT(TERMS, ADD1){MORE}SUBS $8")],
    "float32: the four parts are added in another order": [("$0x4e22d400", "$0x4e24d400"), ("$0x4e26d484", "$0x4e26d442"), ("$0x4e24d400 /* VFADD V4", "$0x4e22d400 /* VFADD V4")],
    "float32: the last value is left out": [(f"ADDS $8, R2{MORE}BEQ ", f"ADDS $7, R2{MORE}BLE ")],
    "Dot32: the last values are fused, L2Sq32 broken": [(f"LAST{MORE}FADDS F16, F0, F0", "FMADDS F18, F0, F16, F0")],
    "float32: one value more is read": [(f"FMOVS.P 4(R0), F16{MORE}", f"FMOVS.P 4(R0), F16{MORE}FMOVS (R0), F20{MORE}")],
    "rows: the offset is cut to 32 bits": [("MADD R7, R3, R1, R1", f"MULW R7, R1, R1{MORE}ADD R3, R1, R1")],
    "rows: an id past the last is read for a prefetch": [(f"CMP  R5, R8{MORE}BHS  fetched{MORE}", "")],
    "rows: ids past the last are read for the first prefetches": [(f"CMP  R5, R8{MORE}BLO  first", "JMP  first")],
    "rows: one sum more is written": [("FMOVS.P F0, 4(R6)", f"FMOVS.P F0, 4(R6){MORE}FMOVS F0, (R6)")],
    "rows: nothing is asked for ahead, which changes the speed alone": [("PRFM (R10), PLDL1KEEP", "NOP"), ("PRFM (R10), PLDL2KEEP", "NOP")],
    "Dot: a register of sums is left out": [("$0x4e66d484", "$0x4e64d484")],
    "Dot: the four parts are added in another order": [("$0x4e62d400", "$0x4e64d400"), ("$0x4e66d484", "$0x4e66d442"), ("$0x4e64d400 /* VFADD V4", "$0x4e62d400 /* VFADD V4")],
    "DotInt8: the codes are widened without their sign": [("$0x0f08a614", "$0x2f08a614")],
    "DotInt8: four query values are used twice": [("$0x4e7382a3", "$0x4e7282a3")],
    "DotInt8: a last value is read as 8 bits of 16": [("MOVH.P 2(R1), R5", "MOVB.P 2(R1), R5")],
}


def run(error):
    source = SOURCE
    for old, new in ERRORS[error]:
        if source.count(old) != 1:
            return f"{error}: {old!r} is there {source.count(old)} times"
        source = source.replace(old, new)
    with tempfile.TemporaryDirectory() as d:
        subprocess.run(f"cp -r go.mod go.sum vec {d}", shell=True, cwd=ROOT, check=True)
        with open(f"{d}/vec/neon_arm64.s", "w") as f:
            f.write(source)
        env = os.environ | {"GOOS": "linux", "GOARCH": "arm64", "CGO_ENABLED": "0"}
        subprocess.run(["go", "test", "-c", "-o", "t", "./vec"], cwd=d, env=env, check=True)
        # A crash ends the program, so each group of tests has its own.
        failed = []
        for tests in "SumsIn|Equals|DotInt8", "CountEveryValue", "StayInside", "Beyond4GB", "Unaligned":
            p = subprocess.run([*EMULATOR, "./t", "-test.run", tests], cwd=f"{d}", capture_output=True, text=True)
            found = re.findall(r"^--- FAIL: (\w+)", p.stdout, re.M)
            failed += found or ([tests + " by a crash"] if p.returncode else [])
    return f"{error}: {', '.join(failed) or 'no test fails'}"


with ThreadPoolExecutor(os.cpu_count()) as pool:
    print(*pool.map(run, ERRORS), sep="\n")
