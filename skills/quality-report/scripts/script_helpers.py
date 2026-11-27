import json
import subprocess


def run_script(interpreter, script, *paths):
    """Run `interpreter script paths...` and return its stdout parsed as JSON."""
    result = subprocess.run(
        [str(interpreter), str(script), *[str(p) for p in paths]],
        capture_output=True,
        text=True,
        check=True,
    )
    return json.loads(result.stdout)


def by_name(entries, name):
    """Return the single entry called `name`, failing if there is not exactly one."""
    matches = [e for e in entries if e["name"] == name]
    assert len(matches) == 1, f"expected exactly one entry for {name!r}, got {matches}"
    return matches[0]
