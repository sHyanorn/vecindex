import pytest

import p99numa as p


def test_parse_stat_with_brackets_in_the_name():
    fields = ["S"] + [str(n) for n in range(4, 53)]  # state is field 3 of proc(5)
    assert p.parse_stat("12 (a) b (c) " + " ".join(fields)) == (10, 20, 24)


def test_node_megabytes():
    text = "7f0 default anon=512 N0=256 N1=512 kernelpagesize_kB=4\n7f1 default huge N1=2 kernelpagesize_kB=2048\n7f2 default\n"
    assert p.node_megabytes(text) == "N0=1 N1=6"


def test_window_lies_in_the_timed_part():
    looks = [p.Look(100 + t / 2, t, 1, 1, None) for t in range(40)]
    first, last = p.window(looks, 100, 10)
    assert (first.time, last.time) == (102, 110)
    assert p.window(looks, 100, 2.5) is None
    assert p.window([], 100, 10) is None


# The medians of S4's first machine on sift-128-euclidean at M 16 and ef 40: a gap of 2.07.
TAIL = {p.VECINDEX: 2.9, p.HNSWLIB: 1.4}
FAULTS = {p.VECINDEX: 10000, p.HNSWLIB: 13}


@pytest.mark.parametrize("tail, faults, on, want", [
    ({p.IDLE: 2.7}, {p.IDLE: 11000}, True, "shown"),
    ({p.IDLE: 2.7, p.LOCAL: 1.5}, {p.IDLE: 11000, p.LOCAL: 5}, True, "shown"),
    ({p.IDLE: 2.7, p.LOCAL: 2.8}, {p.IDLE: 11000, p.LOCAL: 5}, True, "open"),
    ({p.IDLE: 1.45, p.LOCAL: 2.8}, {p.IDLE: 11000, p.LOCAL: 5}, True, "refuted"),
    ({p.IDLE: 1.45}, {p.IDLE: 11000}, True, "refuted"),
    ({p.IDLE: 1.8}, {p.IDLE: 11000}, True, "open"),
    ({p.IDLE: 2.7}, {p.IDLE: 2500}, True, "shown"),
    ({p.IDLE: 2.7}, {p.IDLE: 2400}, True, "open"),
    ({p.IDLE: 1.45}, {p.IDLE: 20}, True, "open"),
    ({p.IDLE: 2.7, p.LOCAL: 1.5}, {p.IDLE: 11000, p.LOCAL: 9000}, True, "open"),
    ({p.LOCAL: 1.5}, {p.LOCAL: 5}, True, "open"),
    ({p.MAPPED: 1.5}, {p.MAPPED: 5}, True, "open"),
    ({p.IDLE: 2.7}, {p.VECINDEX: 50, p.IDLE: 50}, True, "refuted"),
    ({p.IDLE: 2.7}, {p.VECINDEX: None, p.IDLE: None}, True, "open"),
    ({p.VECINDEX: 1.5}, {}, True, "level"),
    ({}, {}, False, "refuted"),
])
def test_judge_point(tail, faults, on, want):
    assert p.judge_point({**TAIL, **tail}, {**FAULTS, **faults}, on)[0] == want


def test_judge_point_without_a_program():
    assert p.judge_point({p.VECINDEX: 2.9}, {p.VECINDEX: 10000}, True)[0] == "missing"


def rows(point, tail, faults):
    return [dict(zip(p.COLUMNS, ("t", point, prog, "1", "0", "0", "5", "9000", "100", str(100 * t), str(t), "1", "8", str(faults[prog]),
                                 "2", "N0=1", "900", "0.9", "25"))) for prog, t in tail.items()]


def test_judge():
    full, count = {**TAIL, p.IDLE: 2.7}, {**FAULTS, p.IDLE: 11000}
    shown = rows("a", full, count)
    refuted = rows("b", {**full, p.IDLE: 1.45}, count)
    level = rows("c", {**full, p.VECINDEX: 1.5}, count)

    def outcome(r, nodes="2", balancing="1"):
        return p.judge(r, nodes, balancing).rpartition("Outcome: ")[2]

    assert outcome(shown + level).startswith("shown")
    assert outcome(refuted).startswith("refuted")
    assert outcome(shown + refuted) == "open"
    assert outcome(level).startswith("p99 is level here")
    assert outcome([]).startswith("none")
    assert outcome(rows("d", {p.HNSWLIB: 1.4}, count)).startswith("none")
    assert outcome(shown, balancing="0").startswith("refuted")
    assert outcome(shown, nodes="1", balancing="0").startswith("refuted")
    assert outcome(shown, balancing="2").startswith("refuted")
    assert "The balancing is off" in outcome(level, balancing="0")
    assert "did not raise p99" in outcome(level)
    assert "nothing is judged" in outcome(shown, balancing="unknown")
