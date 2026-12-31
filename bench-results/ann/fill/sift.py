"""Write the first 400,000 rows of sift-128-euclidean.hdf5 and its 10,000 queries
as float32 values: python -I sift.py FILE.hdf5 DIR"""

import sys

import h5py
import numpy as np

with h5py.File(sys.argv[1], "r") as f:
    np.asarray(f["train"][:400000], dtype="<f4").tofile(sys.argv[2] + "/base.f32")
    np.asarray(f["test"], dtype="<f4").tofile(sys.argv[2] + "/query.f32")
