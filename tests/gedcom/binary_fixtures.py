"""Regenerate or verify the small binary GEDCOM fixtures using the standard library."""
import argparse
import base64
import io
from pathlib import Path
import struct
import zipfile
import zlib

FIXTURES = Path(__file__).resolve().parents[1] / "fixtures" / "gedcom"


def rgb_png():
    def chunk(tag, data):
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data))

    return (
        b"\x89PNG\r\n\x1a\n"
        + chunk(b"IHDR", struct.pack(">IIBBBBB", 1, 1, 8, 2, 0, 0, 0))
        + chunk(b"IDAT", zlib.compress(b"\x00\x44\x65\x4d"))
        + chunk(b"IEND", b"")
    )


def bundle(dataset, image):
    output = io.BytesIO()
    with zipfile.ZipFile(output, "w", compression=zipfile.ZIP_STORED) as archive:
        for name, contents in [("gedcom.ged", dataset), ("medien/Blatt 1.png", image)]:
            entry = zipfile.ZipInfo(name, date_time=(1980, 1, 1, 0, 0, 0))
            entry.create_system = 3
            entry.external_attr = 0o100644 << 16
            archive.writestr(entry, contents)
    return output.getvalue()


def outputs():
    legacy = (FIXTURES / "standard/minimal-5.ged").read_text(encoding="utf-8")
    modern = (FIXTURES / "standard/minimal-7.ged").read_text(encoding="utf-8")
    sample = legacy.replace("Ada", "Äda")
    ansel = sample.replace("UTF-8", "ANSEL").replace("Ä", "\xe8A").encode("latin-1")
    utf16 = b"\xff\xfe" + sample.replace("UTF-8", "UNICODE").encode("utf-16le")
    dataset = (FIXTURES / "standard/media-bundle-7.ged").read_bytes()
    image = rgb_png()
    return {
        "standard/encoding-ansel-5.ged": ansel,
        "standard/encoding-utf16le-5.ged": utf16,
        "standard/encoding-ascii-5.ged": legacy.replace("UTF-8", "ASCII").encode("ascii"),
        "invalid/encoding-utf8-5.ged": legacy.replace("Ada", "\xffda").encode("latin-1"),
        "invalid/encoding-utf8-7.ged": modern.replace("Ada", "\xffda").encode("latin-1"),
        "standard/medien/Blatt 1.png": image,
        "standard/medien/Blatt1.gif": base64.b64decode("R0lGODdhAQABAIAAAP///wAAACwAAAAAAQABAAACAkQBADs="),
        "standard/media-bundle-7.gdz": bundle(dataset, image),
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--write", action="store_true")
    args = parser.parse_args()
    for name, content in outputs().items():
        target = FIXTURES / name
        if args.write:
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(content)
        elif target.read_bytes() != content:
            raise SystemExit(f"binary fixture differs: {name}")
    print(f"{len(outputs())} artifacts {'generated' if args.write else 'verified'}")


if __name__ == "__main__":
    main()
