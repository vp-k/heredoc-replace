#!/usr/bin/env python3
"""Build the npm tarball from the six verified GitHub release archives."""

import argparse
import hashlib
import io
import json
import tarfile
import zipfile
from pathlib import Path


def release_files(assets, name, version):
    checksums = {}
    for row in (assets / "SHA256SUMS").read_text(encoding="ascii").splitlines():
        checksum, filename = row.split(maxsplit=1)
        checksums[filename] = checksum

    for release_os, node_os in (("windows", "win32"), ("darwin", "darwin"), ("linux", "linux")):
        for release_arch, node_arch in (("amd64", "x64"), ("arm64", "arm64")):
            stem = f"{name}_{version}_{release_os}_{release_arch}"
            windows = release_os == "windows"
            filename = f"{stem}.zip" if windows else f"{stem}.tar.gz"
            executable = f"{name}.exe" if windows else name
            archive = (assets / filename).read_bytes()
            if hashlib.sha256(archive).hexdigest() != checksums.get(filename):
                raise ValueError(f"SHA-256 mismatch for {filename}")

            member = f"{stem}/{executable}"
            if windows:
                with zipfile.ZipFile(io.BytesIO(archive)) as package:
                    binary = package.read(member)
            else:
                with tarfile.open(fileobj=io.BytesIO(archive), mode="r:gz") as package:
                    with package.extractfile(member) as stream:
                        binary = stream.read()
            yield f"vendor/{node_os}-{node_arch}/{executable}", binary, 0o755


def add_file(package, filename, contents, mode):
    member = tarfile.TarInfo(f"package/{filename}")
    member.size = len(contents)
    member.mode = mode
    package.addfile(member, io.BytesIO(contents))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("assets", type=Path, help="directory containing archives and SHA256SUMS")
    parser.add_argument("output_dir", type=Path, help="directory for the npm tarball")
    args = parser.parse_args()

    source = Path(__file__).resolve().parent
    root = source.parent.parent
    metadata = json.loads((source / "package.json").read_text(encoding="utf-8"))
    metadata.pop("private")
    name = metadata["name"]
    version = metadata["version"]
    launcher = metadata["bin"][name]
    files = list(release_files(args.assets, name, version))
    args.output_dir.mkdir(parents=True, exist_ok=True)
    filename = args.output_dir / f"{name}-{version}.tgz"
    with tarfile.open(filename, "w:gz") as package:
        add_file(package, "package.json", (json.dumps(metadata, indent=2) + "\n").encode(), 0o644)
        for relative_path in ("README.md", launcher):
            mode = 0o755 if relative_path == launcher else 0o644
            add_file(package, relative_path, (source / relative_path).read_bytes(), mode)
        for relative_path in ("LICENSE", "third_party/x-sys-LICENSE"):
            add_file(package, relative_path, (root / relative_path).read_bytes(), 0o644)
        for relative_path, contents, mode in files:
            add_file(package, relative_path, contents, mode)
    print(filename)


if __name__ == "__main__":
    main()
