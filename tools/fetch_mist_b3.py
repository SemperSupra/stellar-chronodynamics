#!/usr/bin/env python3
"""Read-only mirror experiment; no raw source publication. Pin commit + Git blob."""
import hashlib
import pathlib
import sys
import urllib.request
URL="https://raw.githubusercontent.com/bethbiller/PHYS10045_MIST/feb888eaecb162e3e7861572caf2e61b8c15c17f/00100M.track.eep"
SIZE=4222480
GIT_BLOB="0d23d85701d2c6e002f02a31597fff821b6fec09"
with urllib.request.urlopen(URL,timeout=30) as f:
    data=f.read(SIZE+1)
assert len(data)==SIZE,("size",len(data))
assert hashlib.sha1(f"blob {len(data)}\0".encode()+data).hexdigest()==GIT_BLOB
assert b"MIST version number  = 1.0" in data[:100]
assert b"1.0000000000E+00    1710      10      77     YES    low-mass" in data[:1000]
pathlib.Path(sys.argv[1]).write_bytes(data)
print("PASS pinned 1.0 solar-mass MIST v1.0 mirror Git blob",GIT_BLOB,"bytes",len(data),"sha256",hashlib.sha256(data).hexdigest())
