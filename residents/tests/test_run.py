import json, sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import run


class TestIdentities:
    def test_a_file_that_others_can_read_is_refused(self, tmp_path):
        file = tmp_path / "identities.json"
        file.write_text(json.dumps([{"id": "test-001", "token": "x"}]))
        file.chmod(0o640)
        with pytest.raises(SystemExit):
            run.identities(file)
        file.chmod(0o600)
        assert run.identities(file)[0]["id"] == "test-001"


class TestJournal:
    def test_the_log_stays_within_two_files_of_its_size(self, tmp_path, monkeypatch):
        monkeypatch.setattr(run, "LOG_SIZE", 2000)
        note = run.journal(tmp_path / "log.jsonl")("test-001")
        for n in range(500):
            note(tool="look", n=n)
        files = list(tmp_path.iterdir())
        assert len(files) == 2 and all(f.stat().st_size <= 2000 for f in files)
        assert json.loads((tmp_path / "log.jsonl").read_text().splitlines()[-1])["n"] == 499
