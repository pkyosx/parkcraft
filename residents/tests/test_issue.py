import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import issue


class TestRoster:
    def test_a_second_group_shares_no_id_or_name_with_the_first(self):
        first, second = issue.roster("test-", 10, 0), issue.roster("test2-", 10, 10)
        assert first[0] == ("test-001", "小浪") and second[0][0] == "test2-001"
        assert len({who for who, _ in first + second}) == len({name for _, name in first + second}) == 20

    def test_there_are_enough_names_for_the_last_group(self):
        assert len(issue.roster("test9-", issue.MOST, len(issue.NAMES) - issue.MOST)) == issue.MOST
        assert len(set(issue.NAMES)) == len(issue.NAMES)
