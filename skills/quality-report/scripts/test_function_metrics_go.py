import json
import os
import shutil
import subprocess
from pathlib import Path

import pytest
from script_helpers import by_name

SCRIPT = Path(__file__).parent / "function_metrics.go"
FIXTURE = Path(__file__).resolve().parents[3] / "test-fixtures" / "go"

GO = shutil.which("go")

pytestmark = pytest.mark.skipif(GO is None, reason="needs the go toolchain on PATH")

@pytest.fixture(scope="module")
def binary(tmp_path_factory):
    out = tmp_path_factory.mktemp("bin") / "function_metrics"
    env = {**os.environ, "GOTOOLCHAIN": "local", "GOWORK": "off", "GOFLAGS": ""}
    subprocess.run(
        [GO, "build", "-C", str(SCRIPT.parent), "-o", str(out), SCRIPT.name],
        check=True,
        env=env,
    )
    return out


def _run(binary, *paths):
    """Run the built metrics binary on `paths` and return its JSON output."""
    return json.loads(subprocess.run([str(binary), *map(str, paths)], capture_output=True, text=True, check=True).stdout)


@pytest.fixture(scope="module")
def entries(binary):
    return _run(binary, FIXTURE)


def test_functions_present(entries):
    assert {e["name"] for e in entries} == {
        "ProcessData",
        "BuildReport",
        "SummarizeSales",
        "SummarizeRefunds",
        "unusedHelper",
        "Cleanup",
        "Store.Save",
        "Register",
        "Double",
        "<anonymous>",
    }
    assert {e["file"] for e in entries} == {str(FIXTURE / "bad_code.go")}


def test_process_data(entries):
    e = by_name(entries, "ProcessData")
    assert (e["lineno"], e["length"], e["args"]) == (7, 59, 2)
    assert (e["nesting"], e["complexity"], e["has_doc"]) == (5, 21, True)


def test_build_report_counts_grouped_parameters_per_name(entries):
    e = by_name(entries, "BuildReport")
    assert (e["args"], e["length"], e["nesting"], e["complexity"]) == (6, 3, 0, 1)
    assert e["has_doc"] is True


def test_duplicated_functions(entries):
    for name, lineno in (("SummarizeSales", 73), ("SummarizeRefunds", 84)):
        e = by_name(entries, name)
        assert (e["lineno"], e["length"], e["args"]) == (lineno, 9, 1)
        assert (e["nesting"], e["complexity"], e["has_doc"]) == (2, 3, True)


def test_variadic_and_undocumented(entries):
    e = by_name(entries, "unusedHelper")
    assert (e["lineno"], e["length"], e["args"], e["complexity"]) == (94, 3, 1, 1)
    assert e["has_doc"] is False


def test_cleanup(entries):
    e = by_name(entries, "Cleanup")
    assert (e["lineno"], e["length"], e["args"]) == (99, 7, 1)
    assert (e["nesting"], e["complexity"], e["has_doc"]) == (1, 2, True)


def test_method_is_named_with_its_receiver_and_receiver_is_not_an_argument(entries):
    e = by_name(entries, "Store.Save")
    assert (e["lineno"], e["length"], e["args"], e["has_doc"]) == (111, 4, 2, True)


def test_single_go_file_argument_works(binary):
    assert len(_run(binary, FIXTURE / "bad_code.go")) == 10


def test_func_literal_is_its_own_record(entries):
    e = by_name(entries, "<anonymous>")
    assert (e["lineno"], e["length"], e["args"], e["complexity"]) == (118, 1, 1, 1)
    assert e["has_doc"] is False
    assert by_name(entries, "Register")["length"] == 3


def _write(tmp_path, source, name="x.go"):
    (tmp_path / name).write_text(source)
    return tmp_path


def test_else_if_chain_is_a_single_nesting_level(binary, tmp_path):
    _write(
        tmp_path,
        "package p\n\n"
        "func chain(x int) int {\n"
        "\tif x == 1 {\n\t\treturn 1\n"
        "\t} else if x == 2 {\n\t\treturn 2\n"
        "\t} else if x == 3 {\n\t\treturn 3\n"
        "\t}\n\treturn 0\n}\n",
    )
    chain = by_name(_run(binary, tmp_path), "chain")
    assert chain["nesting"] == 1
    assert chain["complexity"] == 4


def test_detached_comment_above_is_not_a_doc(binary, tmp_path):
    _write(
        tmp_path,
        "package p\n\n"
        "// detached\n\n\n"
        "func undocumented() {}\n\n"
        "// directly above\n"
        "func documented() {}\n",
    )
    entries = _run(binary, tmp_path)
    assert by_name(entries, "undocumented")["has_doc"] is False
    assert by_name(entries, "documented")["has_doc"] is True


def test_directory_recursion_skips_vendor_and_testdata(binary, tmp_path):
    (tmp_path / "sub").mkdir()
    (tmp_path / "sub" / "a.go").write_text("package p\nfunc inSub() {}\n")
    (tmp_path / "a_test.go").write_text("package p\nfunc inTest() {}\n")
    (tmp_path / "notes.txt").write_text("func ignored() {}\n")
    for skipped in ("vendor", "testdata"):
        (tmp_path / skipped).mkdir()
        (tmp_path / skipped / "x.go").write_text("package p\nfunc ignored() {}\n")
    assert {e["name"] for e in _run(binary, tmp_path)} == {"inSub", "inTest"}


def test_skips_unreadable_files(binary, tmp_path):
    (tmp_path / "good.go").write_text("package p\nfunc good() {}\n")
    unreadable = tmp_path / "unreadable.go"
    unreadable.write_text("package p\nfunc nope() {}\n")
    unreadable.chmod(0o000)

    result = subprocess.run(
        [str(binary), str(tmp_path)], capture_output=True, text=True, check=True
    )

    assert {e["name"] for e in json.loads(result.stdout)} == {"good"}
    assert "warning: skipping" in result.stderr
    assert "unreadable.go" in result.stderr


def test_directive_comments_are_not_a_doc(binary, tmp_path):
    _write(
        tmp_path,
        "package p\n\n"
        "//go:noinline\n"
        "func a() {}\n\n"
        "//nolint:unused\n"
        "func b() {}\n",
    )
    entries = _run(binary, tmp_path)
    assert by_name(entries, "a")["has_doc"] is False
    assert by_name(entries, "b")["has_doc"] is False


def test_skips_unparseable_files(binary, tmp_path):
    (tmp_path / "good.go").write_text("package p\nfunc good() {}\n")
    (tmp_path / "broken.go").write_text("package p\nfunc (\n")

    result = subprocess.run(
        [str(binary), str(tmp_path)], capture_output=True, text=True, check=True
    )

    assert {e["name"] for e in json.loads(result.stdout)} == {"good"}
    assert "warning: skipping" in result.stderr
    assert "broken.go" in result.stderr


def test_long_function_with_a_how_comment(entries):
    """The fixture plants a function over 10 lines whose comment narrates HOW."""
    e = by_name(entries, "Double")
    assert e["length"] > 10
    assert e["has_doc"] is True
