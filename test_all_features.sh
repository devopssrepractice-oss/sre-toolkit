#!/bin/bash
# Comprehensive production test of all sre-toolkit features
set -o pipefail
BIN="./bin/sre-toolkit"
PASS=0
FAIL=0
RESULTS=""

run_test() {
  local name="$1"
  shift
  if "$@" > /dev/null 2>&1; then
    PASS=$((PASS + 1))
    RESULTS="${RESULTS}  ✅ PASS: ${name}\n"
  else
    local code=$?
    # Some commands intentionally return non-zero (e.g. burn-rate alerts)
    if [ "$code" -eq 1 ] && [[ "$name" == *"expected-fail"* ]]; then
      PASS=$((PASS + 1))
      RESULTS="${RESULTS}  ✅ PASS: ${name} (expected exit 1)\n"
    else
      FAIL=$((FAIL + 1))
      RESULTS="${RESULTS}  ❌ FAIL: ${name} (exit ${code})\n"
    fi
  fi
}

run_test_allow_fail() {
  local name="$1"
  shift
  "$@" > /dev/null 2>&1
  local code=$?
  if [ "$code" -le 1 ]; then
    PASS=$((PASS + 1))
    RESULTS="${RESULTS}  ✅ PASS: ${name} (exit ${code})\n"
  else
    FAIL=$((FAIL + 1))
    RESULTS="${RESULTS}  ❌ FAIL: ${name} (exit ${code})\n"
  fi
}

echo "════════════════════════════════════════════════════════════"
echo "  SRE Toolkit — Full Production Feature Test"
echo "════════════════════════════════════════════════════════════"
echo ""

# ------- 1. General Commands -------
echo "▸ Testing general commands..."
run_test "version" $BIN version
run_test "help" $BIN --help
run_test "init" $BIN init

# ------- 2. Config -------
echo "▸ Testing config..."
run_test "config show" $BIN config show
run_test "config validate" $BIN config validate

# ------- 3. SLO Commands -------
echo "▸ Testing SLO commands..."
run_test "slo list" $BIN slo list
run_test "slo calculate (offline)" $BIN slo calculate --offline --sli-value 99.95
run_test_allow_fail "slo burn-rate" $BIN slo burn-rate --service api-gateway
run_test "slo validate" $BIN slo validate
run_test "slo generate-rules" $BIN slo generate-rules
run_test "slo dashboard --help" $BIN slo dashboard --help

# ------- 4. Incident Commands -------
echo "▸ Testing incident commands..."
run_test "incident create" $BIN incident create --title "Test-$(date +%s)" --severity P2
run_test "incident list" $BIN incident list
# Get a real incident ID
INC_ID=$($BIN incident list -o json 2>/dev/null | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
if [ -n "$INC_ID" ]; then
  run_test "incident update" $BIN incident update "$INC_ID" --status investigating --note "Testing"
  run_test "incident timeline" $BIN incident timeline "$INC_ID"
  run_test "incident postmortem" $BIN incident postmortem "$INC_ID"
  run_test "incident resolve" $BIN incident resolve "$INC_ID" --note "Test resolved"
else
  echo "  ⚠️  SKIP: Could not get incident ID for update/resolve/timeline tests"
fi

# ------- 5. Runbook Commands -------
echo "▸ Testing runbook commands..."
run_test "runbook list" $BIN runbook list
run_test "runbook validate" $BIN runbook validate restart-service
run_test "runbook run (dry-run)" $BIN runbook run restart-service --dry-run --param namespace=test --param deployment=api

# ------- 6. Budget Commands -------
echo "▸ Testing budget commands..."
run_test "budget status" $BIN budget status
run_test_allow_fail "budget alert" $BIN budget alert --threshold 80
run_test "budget report (md)" $BIN budget report --format md
run_test "budget report (json)" $BIN budget report --format json

# ------- 7. Toil Commands -------
echo "▸ Testing toil commands..."
run_test "toil log" $BIN toil log --category deployment --description "Test toil entry" --duration 30m
run_test "toil report" $BIN toil report --period monthly
run_test "toil analyze" $BIN toil analyze
run_test "toil categories" $BIN toil categories

# ------- 8. Cloud Commands -------
echo "▸ Testing cloud commands..."
run_test "cloud --help" $BIN cloud --help
run_test "cloud quotas --help" $BIN cloud quotas --help
run_test "cloud services --help" $BIN cloud services --help

# ------- 9. Integrations -------
echo "▸ Testing integrations..."
run_test "integrations status" $BIN integrations status

# ------- 10. Metrics -------
echo "▸ Testing metrics..."
run_test "metrics" $BIN metrics

# ------- 11. Output Formats -------
echo "▸ Testing output formats..."
run_test "slo list (json)" $BIN slo list -o json
run_test "slo list (yaml)" $BIN slo list -o yaml
run_test "incident list (json)" $BIN incident list -o json

# ------- 12. Verbose Mode -------
echo "▸ Testing verbose mode..."
run_test "slo calculate -v" $BIN slo calculate --offline --sli-value 99.8 -v

# ------- Summary -------
echo ""
echo "════════════════════════════════════════════════════════════"
echo "  TEST RESULTS"
echo "════════════════════════════════════════════════════════════"
printf "$RESULTS"
echo ""
echo "────────────────────────────────────────────────────────────"
echo "  Total: $((PASS + FAIL)) | Passed: ${PASS} | Failed: ${FAIL}"
echo "────────────────────────────────────────────────────────────"

if [ "$FAIL" -gt 0 ]; then
  exit 1
fi
exit 0
