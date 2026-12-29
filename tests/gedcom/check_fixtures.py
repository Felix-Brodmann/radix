"""Isolated fixture and SQLite mapping checks. This is not a GEDCOM parser."""
from collections import Counter
import hashlib
from pathlib import Path
import re
import sqlite3
import tempfile
import unicodedata
from urllib.parse import unquote
import zipfile

ROOT = Path(__file__).resolve().parents[2]
FIXTURES = ROOT / "tests/fixtures/gedcom"
MIGRATION = ROOT / "apps/api/internal/database/migrations/00001_initial.sql"

RECORD = re.compile(r"^0 (@[A-Z0-9]+@) ([A-Z]+)(?: |$)", re.MULTILINE)
POINTER = re.compile(r"^\d+ ([A-Z]+) (@[A-Z0-9]+@)$", re.MULTILINE)
POINTER_TYPES = {"SUBM": "SUBM", "FAMC": "FAM", "FAMS": "FAM", "HUSB": "INDI",
                 "WIFE": "INDI", "CHIL": "INDI", "SOUR": "SOUR", "REPO": "REPO",
                 "NOTE": "NOTE", "SNOTE": "SNOTE", "OBJE": "OBJE"}


def fixture_text(path, data):
    if path.name.startswith("encoding-ansel"):
        assert b"1 CHAR ANSEL\n" in data and data.count(b"\xe8A") == 1
        # The fixture uses exactly one Appendix C non-spacing code.
        return unicodedata.normalize("NFC", data.replace(b"\xe8A", b"A\xcc\x88").decode())
    if path.name.startswith("encoding-utf16"):
        assert data.startswith(b"\xff\xfe")
        return data.decode("utf-16")
    return data.decode("ascii" if b"1 CHAR ASCII\n" in data else "utf-8")


def indexing_checks(text):
    errors = set()
    lines = text.splitlines()
    assert lines[0] == "0 HEAD" and lines[-1] == "0 TRLR"
    last_level = 0
    for line in lines:
        level = int(line.partition(" ")[0])
        if level > last_level + 1:
            errors.add("hierarchy")
        last_level = level
        if re.match(r"^\d+ UNBEKANNT ", line):
            errors.add("unknown-standard-tag")

    version = next(line.rsplit(" ", 1)[-1] for line in lines if line.startswith("2 VERS "))
    charset = next((line[7:] for line in lines if line.startswith("1 CHAR ")), None)
    if version == "5.5.1":
        assert "2 FORM LINEAGE-LINKED" in lines
        if charset not in {"UTF-8", "ASCII", "ANSEL", "UNICODE"}:
            errors.add("unsupported-encoding")
    elif version.startswith("7.0"):
        if charset:
            errors.add("unsupported-encoding")
        if any(re.match(r"^\d+ CONC ", line) for line in lines):
            errors.add("unsupported-continuation")
    else:
        raise AssertionError(f"unplanned fixture version: {version}")

    definitions = RECORD.findall(text)
    if any(n > 1 for n in Counter(xref for xref, _ in definitions).values()):
        errors.add("xref-duplicate")
    types = dict(definitions)
    for tag, xref in POINTER.findall(text):
        if tag in POINTER_TYPES and types.get(xref) != POINTER_TYPES[tag]:
            errors.add("xref-missing")
    return errors


def julian_day(year, month, day, gregorian):
    offset = (14 - month) // 12
    y = year + 4800 - offset
    m = month + 12 * offset - 3
    common = day + (153 * m + 2) // 5 + 365 * y + y // 4
    return common - y // 100 + y // 400 - 32045 if gregorian else common - 32083


def check_text_fixtures():
    results = Counter()
    for group in ("standard", "variants", "invalid"):
        for path in sorted((FIXTURES / group).glob("*.ged")):
            data = path.read_bytes()
            try:
                value = fixture_text(path, data)
            except UnicodeDecodeError:
                assert group == "invalid" and path.name.startswith("encoding-utf8-")
                results[group] += 1
                continue
            errors = indexing_checks(value)
            if group == "standard":
                assert not errors, (path, errors)
                if path.name.startswith(("encoding-utf16", "encoding-ansel")):
                    assert "1 NAME Äda /Sternfikt/" in value
            elif group == "invalid":
                expected = path.name.rsplit("-", 1)[0]
                if expected == "date":
                    # Calendar validation for this file is supplied by the independent validator.
                    assert "2 DATE 31 FEB 1900" in value and not errors
                else:
                    assert errors == {expected}, (path, errors)
            elif "continuation" in path.name:
                assert errors == {"unsupported-continuation"}
            results[group] += 1
    print("Fixture structure and encoding checks:", dict(results))


def check_bundle():
    path = FIXTURES / "standard/media-bundle-7.gdz"
    with zipfile.ZipFile(path) as archive:
        assert archive.testzip() is None
        payload = archive.read("gedcom.ged")
        assert payload == path.with_suffix(".ged").read_bytes()
        assert not indexing_checks(payload.decode("utf-8"))
        files = re.findall(r"^1 FILE (.+)$", payload.decode("utf-8"), flags=re.MULTILINE)
        names = [unquote(value) for value in files]
        assert archive.namelist() == ["gedcom.ged", *names]
        assert all(archive.read(name) == (path.parent / name).read_bytes() for name in names)
    print("GEDZIP root, URI reference, media bytes and ZIP CRC verified:",
          hashlib.sha256(path.read_bytes()).hexdigest())


def check_mapping():
    """Map two explicitly selected birth blocks for one person into the real schema."""
    text = (FIXTURES / "standard/research-7.ged").read_text(encoding="utf-8")
    births = re.findall(r"^1 BIRT\n2 DATE (.+)\n2 PLAC (.+)\n(?:[34] .+\n)*"
                        r"2 SOUR @S1@\n3 PAGE (.+)$", text, flags=re.MULTILINE)
    assert len(births) == 2

    def uid(number):
        return f"00000000-0000-7000-8000-{number:012x}"

    project, person, event, date_question, place_question, source = map(uid, range(1, 7))
    with tempfile.TemporaryDirectory() as work:
        with sqlite3.connect(Path(work) / "probe.db") as db:
            db.execute("PRAGMA foreign_keys=ON")
            up = MIGRATION.read_text(encoding="utf-8").split("-- +goose Down", 1)[0]
            db.executescript(up)
            db.execute("INSERT INTO projects(id,name) VALUES (?,?)", (project, "Fiktive GEDCOM-Probe"))
            db.execute("INSERT INTO persons(project_id,id) VALUES (?,?)", (project, person))
            db.execute("INSERT INTO events(project_id,id,kind,person_id) VALUES (?,?,'birth',?)",
                       (project, event, person))
            db.executemany("INSERT INTO questions(project_id,id,kind,event_id) VALUES (?,?,?,?)", [
                (project, date_question, "event_date", event),
                (project, place_question, "event_place", event),
            ])
            db.execute("INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,?,'other')",
                       (project, source, "Fiktives Register der Wolkenmark"))
            chronology = [("julian", 1700, 2, 29), ("gregorian", 1701, 3, None)]
            for index, ((original, place, page), components) in enumerate(zip(births, chronology)):
                date, date_claim, place_claim, citation, group = map(uid, range(10 + 5*index, 15 + 5*index))
                db.execute("""
                    INSERT INTO historical_dates(project_id,id,form,original_text,start_calendar,start_year,start_month,start_day)
                    VALUES (?,?,'single',?,?,?,?,?)
                """, (project, date, original, *components))
                db.execute("""
                    INSERT INTO assertions(project_id,id,kind,question_id,date_id,is_preferred)
                    VALUES (?,?,'event_date',?,?,?)
                """, (project, date_claim, date_question, date, int(index == 0)))
                db.execute("""
                    INSERT INTO assertions(project_id,id,kind,question_id,place_text,is_preferred)
                    VALUES (?,?,'event_place',?,?,?)
                """, (project, place_claim, place_question, place, int(index == 1)))
                db.execute("INSERT INTO citations(project_id,id,source_id,locator) VALUES (?,?,?,?)",
                           (project, citation, source, page))
                db.execute("""
                    INSERT INTO report_groups(project_id,id,event_id,citation_id,locator)
                    VALUES (?,?,?,?,?)
                """, (project, group, event, citation, page))
                for question, claim in [(date_question, date_claim), (place_question, place_claim)]:
                    db.execute("""
                        INSERT INTO evidence(project_id,assertion_id,citation_id,direction)
                        VALUES (?,?,?,'supports')
                    """, (project, claim, citation))
                    db.execute("""
                        INSERT INTO report_members(project_id,report_id,event_id,citation_id,question_id,assertion_id)
                        VALUES (?,?,?,?,?,?)
                    """, (project, group, event, citation, question, claim))

            db.execute("""
                INSERT INTO evidence(project_id,assertion_id,citation_id,direction)
                VALUES (?,?,?,'contradicts')
            """, (project, uid(11), uid(18)))
            projection = db.execute("SELECT date_text,place_text FROM event_facts WHERE id=?", (event,)).fetchall()
            assert projection == [(births[0][0], births[1][1])], projection
            groups = db.execute("SELECT report_id,count(*) FROM report_members GROUP BY report_id").fetchall()
            assert groups == [(uid(14), 2), (uid(19), 2)], groups
            assert db.execute("SELECT direction,count(*) FROM evidence GROUP BY direction").fetchall() == [
                ("contradicts", 1), ("supports", 4)
            ]
            assert db.execute("PRAGMA foreign_key_check").fetchall() == []
            assert db.execute("PRAGMA integrity_check").fetchone() == ("ok",)
            print("SQLite", sqlite3.sqlite_version, "one birth, four variants, two groups, five evidence links")


if __name__ == "__main__":
    check_text_fixtures()
    check_bundle()
    assert julian_day(1700, 2, 29, False) == julian_day(1700, 3, 11, True)
    print("Julian 1700-02-29 and Gregorian 1700-03-11 represent the same day")
    check_mapping()
