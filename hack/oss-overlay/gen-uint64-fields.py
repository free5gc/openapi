#!/usr/bin/env python3
"""Print uint64-fields.json: every TS 32.291 property that refers to Uint64.

Usage: gen-uint64-fields.py <internal-openapi>/spec/R<version> > uint64-fields.json
Reads the preprocessed specs, so the schema names carry the generator prefix.
Requires PyYAML.
"""
import glob
import json
import os
import sys

import yaml

out = []
for path in sorted(glob.glob(os.path.join(sys.argv[1], "TS32291_*.yaml"))):
    with open(path, encoding="utf-8") as f:
        schemas = yaml.safe_load(f)["components"]["schemas"]
    for name, schema in schemas.items():
        for prop, value in (schema.get("properties") or {}).items():
            if isinstance(value, dict) and value.get("$ref", "").endswith("/Uint64"):
                out.append({"struct": name, "json": prop})
print(json.dumps(out, indent=1))
