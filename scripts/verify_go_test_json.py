#!/usr/bin/env python3
"""Verify structured `go test -json` output and enforce zero skipped mandatory integration tests."""

import io
import json
import sys

MANDATORY_INTEGRATION_TESTS = {
    ("github.com/ZidanArdi/monetra/services/api/internal/auth/data", "TestPostgresMigrationsAndRepositoryIntegration"),
    ("github.com/ZidanArdi/monetra/services/api/internal/auth/data", "TestPostgresAuthLifecycleAndConcurrentRefreshIntegration"),
    ("github.com/ZidanArdi/monetra/services/api/internal/platform/cache", "TestRedisIntegrationAndRecovery"),
}


def analyze_stream(lines) -> tuple[bool, dict]:
    top_run: set[tuple[str, str]] = set()
    top_pass: set[tuple[str, str]] = set()
    top_fail: set[tuple[str, str]] = set()
    top_skip: set[tuple[str, str]] = set()
    sub_fail: set[tuple[str, str]] = set()
    sub_skip: set[tuple[str, str]] = set()
    pkg_fail: set[str] = set()
    outputs: dict[tuple[str, str], list[str]] = {}

    for raw in lines:
        raw = raw.strip()
        if not raw:
            continue
        ev = json.loads(raw)
        action = ev.get("Action", "")
        pkg = ev.get("Package", "")
        test = ev.get("Test")

        if test is None:
            if action == "fail":
                pkg_fail.add(pkg)
            continue

        key = (pkg, test)
        if action == "output":
            outputs.setdefault(key, []).append(ev.get("Output", ""))
            continue

        is_subtest = "/" in test
        if action == "run" and not is_subtest:
            top_run.add(key)
        elif action == "pass" and not is_subtest:
            top_pass.add(key)
        elif action == "fail":
            (sub_fail if is_subtest else top_fail).add(key)
        elif action == "skip":
            (sub_skip if is_subtest else top_skip).add(key)

    mandatory_run = MANDATORY_INTEGRATION_TESTS & top_run
    mandatory_pass = MANDATORY_INTEGRATION_TESTS & top_pass
    mandatory_missing_or_failed = MANDATORY_INTEGRATION_TESTS - top_pass

    ok = (
        len(top_run) > 0
        and not top_fail
        and not sub_fail
        and not pkg_fail
        and not top_skip
        and not sub_skip
        and not mandatory_missing_or_failed
        and top_pass == top_run
    )
    summary = {
        "total_discovered_top_level": len(top_run),
        "executed_top_level": len(top_run),
        "passed_top_level": len(top_pass),
        "failed_top_level": len(top_fail),
        "skipped_top_level": len(top_skip),
        "failed_subtests": len(sub_fail),
        "skipped_subtests": len(sub_skip),
        "failed_packages": sorted(pkg_fail),
        "mandatory_expected": len(MANDATORY_INTEGRATION_TESTS),
        "mandatory_executed": len(mandatory_run),
        "mandatory_passed": len(mandatory_pass),
        "mandatory_missing_or_failed": sorted(f"{p}.{t}" for p, t in mandatory_missing_or_failed),
        "top_pass_names": sorted(f"{p.rsplit('/', 1)[-1]}.{t}" for p, t in top_pass),
        "top_fail": sorted(top_fail | sub_fail),
        "top_skip": sorted(top_skip | sub_skip),
        "outputs": outputs,
    }
    return ok, summary


def _self_test() -> None:
    good_events = []
    for pkg, test in sorted(MANDATORY_INTEGRATION_TESTS) + [("pkg/unit", "TestUnit")]:
        good_events.append(json.dumps({"Action": "run", "Package": pkg, "Test": test}))
        good_events.append(json.dumps({"Action": "pass", "Package": pkg, "Test": test}))
        good_events.append(json.dumps({"Action": "pass", "Package": pkg}))
    ok, info = analyze_stream(io.StringIO("\n".join(good_events)))
    assert ok and info["passed_top_level"] == 4 and info["mandatory_passed"] == 3, f"expected pass: {info}"

    skipped_events = list(good_events)
    bad_pkg, bad_test = next(iter(MANDATORY_INTEGRATION_TESTS))
    skipped_events = [
        e for e in skipped_events
        if not (bad_test in e and '"pass"' in e)
    ] + [json.dumps({"Action": "skip", "Package": bad_pkg, "Test": bad_test})]
    ok_skip, info_skip = analyze_stream(io.StringIO("\n".join(skipped_events)))
    assert not ok_skip and info_skip["skipped_top_level"] == 1, f"expected skip failure: {info_skip}"
    print("verify_go_test_json self-test: PASS")


def main() -> int:
    if len(sys.argv) == 2 and sys.argv[1] == "--self-test":
        _self_test()
        return 0
    if len(sys.argv) != 2:
        print("usage: verify_go_test_json.py [<go-test-events.jsonl>|--self-test]", file=sys.stderr)
        return 2

    with open(sys.argv[1], encoding="utf-8") as f:
        ok, s = analyze_stream(f)

    for name in s["top_pass_names"]:
        print(f"PASS_TEST: {name}")
    for key in s["top_skip"]:
        print(f"SKIP_TEST: {key[0]}.{key[1]}", file=sys.stderr)
        for line in s["outputs"].get(key, []):
            sys.stderr.write(line)
    for key in s["top_fail"]:
        print(f"FAIL_TEST: {key[0]}.{key[1]}", file=sys.stderr)
        for line in s["outputs"].get(key, []):
            sys.stderr.write(line)

    print("=== GO TEST STRUCTURED EXECUTION SUMMARY ===")
    print(f"Total discovered top-level tests : {s['total_discovered_top_level']}")
    print(f"Executed top-level tests         : {s['executed_top_level']}")
    print(f"Passed top-level tests           : {s['passed_top_level']}")
    print(f"Failed top-level tests           : {s['failed_top_level']} (subtests: {s['failed_subtests']})")
    print(f"Skipped top-level tests          : {s['skipped_top_level']} (subtests: {s['skipped_subtests']})")
    print(f"Mandatory integration executed   : {s['mandatory_executed']}/{s['mandatory_expected']}")
    print(f"Mandatory integration passed     : {s['mandatory_passed']}/{s['mandatory_expected']}")

    if not ok:
        print(
            f"ERROR: Go test verification failed (failed_pkgs={s['failed_packages']}, "
            f"missing_or_failed_mandatory={s['mandatory_missing_or_failed']})",
            file=sys.stderr,
        )
        return 1
    print("GO_INTEGRATION_AND_UNIT_VERIFICATION=PASS")
    return 0


if __name__ == "__main__":
    sys.exit(main())
