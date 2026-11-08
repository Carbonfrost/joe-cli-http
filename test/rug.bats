#!/usr/bin/env bats

export BUILD_FIRST=

@test "json input cases" {
  run_case_stdin "json simple" \
    '{ "name":"alice" }' \
    'https://example.com/{name}' \
    'https://example.com/alice'

  run_case_stdin "json array + map" \
    '{ "path":["a","b"], "query":{"q":"x"} }' \
    'https://example.com{/path*}{?query*}' \
    'https://example.com/a/b?q=x'
}


@test "usage errors" {
  run rug
  [ "$status" -eq 2 ]
}

# ---- helpers ---------------------------------------------------------------

run_case() {
  local name="$1"
  local template="$2"
  local expected="$3"
  shift 3

  run rug "$template" "$@"

  [ "$status" -eq 0 ] || {
    echo "FAIL: $name (status $status)"
    return 1
  }

  [ "$output" = "$expected" ] || {
    echo "FAIL: $name"
    echo "expected: $expected"
    echo "got:      $output"
    return 1
  }
}

run_case_stdin() {
  local name="$1"
  local json="$2"
  local template="$3"
  local expected="$4"

  run bash -c "echo '$json' | rug '$template' -t @-"

  [ "$status" -eq 0 ] || {
    echo "FAIL: $name (status $status)"
    return 1
  }

  [ "$output" = "$expected" ] || {
    echo "FAIL: $name"
    echo "expected: $expected"
    echo "got:      $output"
    return 1
  }
}