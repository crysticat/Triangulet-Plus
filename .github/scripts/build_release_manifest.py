#!/usr/bin/env python3
"""Create deterministic Triangulet Plus release checksums and updater manifest."""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import sys
from pathlib import Path
from urllib.parse import quote


REPO = "crysticat/Triangulet-Plus"


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--version", required=True, help="Numeric release version, e.g. 108")
    parser.add_argument("--dist", type=Path, default=Path("dist"))
    parser.add_argument("--output", type=Path, default=Path("dist"))
    args = parser.parse_args()

    if not re.fullmatch(r"[1-9][0-9]*", args.version):
        parser.error("--version must be a positive integer without a v prefix")

    version = args.version
    tag = f"v{version}"
    installer_name = f"TrianguletPlus-Setup-{tag}-win-x64.exe"
    portable_name = f"TrianguletPlus-Portable-{tag}-win-x64.zip"
    names = (installer_name, portable_name)

    try:
        artifacts = {}
        for name in names:
            path = args.dist / name
            if not path.is_file():
                raise FileNotFoundError(f"required release asset is missing: {path}")
            size = path.stat().st_size
            if size <= 0:
                raise ValueError(f"release asset is empty: {path}")
            artifacts[name] = {"sha256": sha256_file(path), "size": size}

        args.output.mkdir(parents=True, exist_ok=True)
        checksum_path = args.output / f"TrianguletPlus-SHA256-{tag}.txt"
        checksum_lines = [
            f"{artifacts[name]['sha256']}  {name}" for name in names
        ]
        checksum_path.write_text("\n".join(checksum_lines) + "\n", encoding="utf-8")

        base = f"https://github.com/{REPO}/releases/download/{tag}"
        manifest = {
            "product": "Triangulet Plus",
            "channel": "stable",
            "version": version,
            "build": int(version),
            "platform": "windows",
            "architecture": "x64",
            "release_tag": tag,
            "release_notes_url": (
                f"https://github.com/{REPO}/blob/main/docs/release-notes-{tag}.md"
            ),
            "assets": {
                "installer": {
                    "filename": installer_name,
                    "url": f"{base}/{quote(installer_name)}",
                    **artifacts[installer_name],
                },
                "portable": {
                    "filename": portable_name,
                    "url": f"{base}/{quote(portable_name)}",
                    **artifacts[portable_name],
                },
            },
        }
        manifest_path = args.output / "latest.json"
        manifest_path.write_text(
            json.dumps(manifest, indent=2, sort_keys=False) + "\n",
            encoding="utf-8",
        )

        # Read the written files back and verify the manifest agrees with the artifacts.
        loaded = json.loads(manifest_path.read_text(encoding="utf-8"))
        for kind, name in (("installer", installer_name), ("portable", portable_name)):
            entry = loaded["assets"][kind]
            if entry["filename"] != name:
                raise ValueError(f"{kind} filename does not match the release version")
            if entry["sha256"] != sha256_file(args.dist / name):
                raise ValueError(f"{kind} checksum changed while generating manifest")
            if entry["size"] != (args.dist / name).stat().st_size:
                raise ValueError(f"{kind} size does not match the built artifact")

        print(f"Created {checksum_path}")
        print(f"Created {manifest_path}")
        return 0
    except (OSError, ValueError, json.JSONDecodeError) as exc:
        print(f"release manifest generation failed: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
