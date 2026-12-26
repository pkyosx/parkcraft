"""Open the package of a release: unpack.py <package.tar.gz> <new folder>

It takes files and folders inside the one folder that a package has, and nothing else: no
links, no devices, no way out. If anything is wrong, the new folder is not a whole package."""
import os, sys, tarfile

MOST_FILES, MOST_BYTES = 5000, 600 << 20


def unpack(package, folder):
    os.mkdir(folder, 0o700)
    left, title = MOST_BYTES, None
    with tarfile.open(package, "r:gz") as packed:
        for count, item in enumerate(packed):
            parts = item.name.split("/")
            if count >= MOST_FILES or item.name.startswith("/") or any(part in ("", ".", "..") for part in parts) or not item.name.isprintable():
                raise ValueError(f"a wrong name: {item.name!r}")
            title = title or parts[0]
            if parts[0] != title or not (item.isreg() or item.isdir()):
                raise ValueError(f"neither a file nor a folder of the package: {item.name!r}")
            place = os.path.join(folder, *parts[1:])
            if item.isdir():
                os.makedirs(place, 0o755, exist_ok=True)
                continue
            left -= item.size
            if left < 0 or len(parts) < 2:
                raise ValueError("too much for a package")
            os.makedirs(os.path.dirname(place), 0o755, exist_ok=True)
            # A name that comes twice fails here instead of replacing the first one.
            with open(place, "xb") as file, packed.extractfile(item) as data:
                while piece := data.read(1 << 20):
                    file.write(piece)
            os.chmod(place, 0o755 if item.mode & 0o100 else 0o644)


try:
    unpack(*sys.argv[1:])
except (OSError, EOFError, ValueError, tarfile.TarError) as problem:
    sys.exit(f"the package cannot be opened: {problem}")
