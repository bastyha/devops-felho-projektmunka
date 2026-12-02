#!/usr/bin/env python3
import re
import sys
from pathlib import Path


TAG_PATTERN = re.compile(r"(?:v\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?|sha-[0-9a-f]{7,40})")
KUSTOMIZATION = Path("deploy/overlays/staging/kustomization.yaml")


def main() -> None:
    if len(sys.argv) != 2 or not TAG_PATTERN.fullmatch(sys.argv[1]):
        raise SystemExit("usage: update-staging-images.py <vX.Y.Z[-suffix] | sha-<7..40 hex>>")

    content = KUSTOMIZATION.read_text(encoding="utf-8")
    updated, count = re.subn(
        r"(?m)^(\s*newTag:\s*).+$",
        lambda match: f"{match.group(1)}{sys.argv[1]}",
        content,
    )
    if count != 3:
        raise SystemExit(f"expected exactly 3 image tags in {KUSTOMIZATION}, found {count}")
    KUSTOMIZATION.write_text(updated, encoding="utf-8")


if __name__ == "__main__":
    main()
