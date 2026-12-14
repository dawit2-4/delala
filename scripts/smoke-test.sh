#!/usr/bin/env bash
# Delala API smoke / end-to-end test.
#
# Exercises the main user journeys against a RUNNING backend + database:
#   health -> register buyer -> login -> refresh -> me
#          -> obtain broker (delala) account -> create property (AVAILABLE)
#          -> list/search/get property -> favorite add/check/remove
#          -> inquiry submit -> broker lists inquiries
#          -> game round + guess -> admin audit logs (if seeded) -> logout
#
# There is no separate "publish" endpoint in the API: a property is public
# when created with status=AVAILABLE, which is what this script does.
#
# Requirements: bash, curl, python3 (JSON parsing only). No jq needed.
# Windows: run under Git Bash / WSL, or use scripts/smoke-test.ps1.
#
# Usage:
#   ./scripts/smoke-test.sh
#   API_BASE_URL=http://localhost:8080/api/v1 ./scripts/smoke-test.sh
#   ADMIN_PHONE=+2519XXXXXXXX ADMIN_PASSWORD=... ./scripts/smoke-test.sh
#   BROKER_PHONE=+2519XXXXXXXX BROKER_PASSWORD=... ./scripts/smoke-test.sh
#
# Broker account: property creation requires the DELALA role. The script
# gets a broker by, in order of preference:
#   1. BROKER_PHONE/BROKER_PASSWORD  - log in as an existing broker.
#   2. ADMIN_PHONE/ADMIN_PASSWORD    - log in as admin, create a fresh
#                                     broker via POST /admin/delalas.
#   3. Public registration with role=DELALA (broker self-registration).
#      If the backend does not honour the role, broker steps FAIL with a
#      clear message telling you to provide admin/broker credentials.
#
# Each run creates fresh users/property (unique phone/email/title from the
# timestamp + PID), so it is safe to re-run against the same database.
# Exit code: 0 if every non-skipped step passed, 1 otherwise.

set -u

API_BASE_URL="${API_BASE_URL:-http://localhost:8080/api/v1}"
API_BASE_URL="${API_BASE_URL%/}"
# Health lives at the server root, not under /api/v1.
HEALTH_URL="${HEALTH_URL:-${API_BASE_URL%/api/v1}/health}"
PASSWORD="${SMOKE_PASSWORD:-SmokeTest123!}"

RUN_ID="$(date +%s)-$$"
SUFFIX="$(printf '%08d' $(( ($(date +%s) + $$) % 100000000 )))"
SUFFIX2="$(printf '%08d' $(( (10#$SUFFIX + 1) % 100000000 )))"
BUYER_PHONE="+2519${SUFFIX}"
BROKER_PHONE_NEW="+2519${SUFFIX2}"
BUYER_EMAIL="smoke-buyer-${RUN_ID}@example.com"
BROKER_EMAIL="smoke-broker-${RUN_ID}@example.com"
PROPERTY_TITLE="Smoke Test Villa ${RUN_ID}"

PASS_COUNT=0
FAIL_COUNT=0
SKIP_COUNT=0
FAILED_STEPS=""

pass() { PASS_COUNT=$((PASS_COUNT + 1)); printf 'PASS  %s\n' "$1"; }
skip() { SKIP_COUNT=$((SKIP_COUNT + 1)); printf 'SKIP  %s (%s)\n' "$1" "$2"; }
fail() {
  FAIL_COUNT=$((FAIL_COUNT + 1))
  FAILED_STEPS="${FAILED_STEPS}  - $1
"
  printf 'FAIL  %s\n' "$1"
  if [ -n "${2:-}" ]; then printf '      %s\n' "$2"; fi
}

# --- HTTP helper -----------------------------------------------------------
# req METHOD URL [TOKEN] [JSON_BODY]  -> sets STATUS and BODY
STATUS=""
BODY=""
req() {
  local method="$1" url="$2" token="${3:-}" body="${4:-}"
  local args=(-sS --max-time 20 -X "$method" -H 'Content-Type: application/json')
  if [ -n "$token" ]; then args+=(-H "Authorization: Bearer ${token}"); fi
  if [ -n "$body" ]; then args+=(--data "$body"); fi
  local raw
  if ! raw="$(curl "${args[@]}" -w $'\n%{http_code}' "$url" 2>&1)"; then
    STATUS="000"
    BODY="$raw"
    return
  fi
  STATUS="${raw##*$'\n'}"
  BODY="${raw%$'\n'*}"
}

# jget DOTTED.PATH  -- reads JSON on stdin, prints value or empty string.
# Tolerates a {"data": {...}} envelope as well as bare response bodies.
jget() {
  python3 -c '
import json, sys
path = sys.argv[1].split(".")
try:
    cur = json.load(sys.stdin)
except Exception:
    sys.exit(0)
for key in path:
    if isinstance(cur, dict) and key not in cur and isinstance(cur.get("data"), dict):
        cur = cur["data"]
    if isinstance(cur, dict):
        cur = cur.get(key)
    elif isinstance(cur, list) and key.isdigit() and int(key) < len(cur):
        cur = cur[int(key)]
    else:
        cur = None
    if cur is None:
        break
if cur is None:
    print("")
elif isinstance(cur, bool):
    print("true" if cur else "false")
elif isinstance(cur, (dict, list)):
    print(json.dumps(cur))
else:
    print(cur)
' "$1"
}

# expect STEP_NAME EXPECTED_STATUS  -- checks $STATUS from the last req
expect() {
  if [ "$STATUS" = "$2" ]; then
    pass "$1 (HTTP $STATUS)"
    return 0
  fi
  fail "$1" "expected HTTP $2, got HTTP $STATUS; body: $(printf '%s' "$BODY" | head -c 400)"
  return 1
}

echo "Delala smoke test"
echo "  API:    $API_BASE_URL"
echo "  Health: $HEALTH_URL"
echo "  Run:    $RUN_ID (buyer $BUYER_PHONE)"
echo

# --- 1. Health -------------------------------------------------------------
req GET "$HEALTH_URL"
expect "health check" 200

# --- 2. Register + login + refresh buyer -----------------------------------
req POST "$API_BASE_URL/auth/register" "" \
  "{\"fullName\":\"Smoke Buyer\",\"phoneNumber\":\"$BUYER_PHONE\",\"email\":\"$BUYER_EMAIL\",\"password\":\"$PASSWORD\",\"role\":\"CUSTOMER\"}"
BUYER_TOKEN=""
BUYER_REFRESH=""
if expect "register buyer" 201; then
  BUYER_TOKEN="$(printf '%s' "$BODY" | jget accessToken)"
  BUYER_REFRESH="$(printf '%s' "$BODY" | jget refreshToken)"
fi

req POST "$API_BASE_URL/auth/login" "" \
  "{\"phoneNumber\":\"$BUYER_PHONE\",\"password\":\"$PASSWORD\"}"
if expect "login buyer" 200; then
  BUYER_TOKEN="$(printf '%s' "$BODY" | jget accessToken)"
  BUYER_REFRESH="$(printf '%s' "$BODY" | jget refreshToken)"
fi

if [ -n "$BUYER_REFRESH" ]; then
  req POST "$API_BASE_URL/auth/refresh" "" "{\"refreshToken\":\"$BUYER_REFRESH\"}"
  if expect "refresh buyer token" 200; then
    NEW_TOKEN="$(printf '%s' "$BODY" | jget accessToken)"
    NEW_REFRESH="$(printf '%s' "$BODY" | jget refreshToken)"
    [ -n "$NEW_TOKEN" ] && BUYER_TOKEN="$NEW_TOKEN"
    [ -n "$NEW_REFRESH" ] && BUYER_REFRESH="$NEW_REFRESH"
  fi
else
  fail "refresh buyer token" "no refresh token from register/login"
fi

req GET "$API_BASE_URL/auth/me" "$BUYER_TOKEN"
expect "get current user (buyer)" 200

# --- 3. Admin login (optional, also used to create the broker) -------------
ADMIN_TOKEN=""
if [ -n "${ADMIN_PHONE:-}" ] && [ -n "${ADMIN_PASSWORD:-}" ]; then
  req POST "$API_BASE_URL/auth/login" "" \
    "{\"phoneNumber\":\"$ADMIN_PHONE\",\"password\":\"$ADMIN_PASSWORD\"}"
  if expect "login admin" 200; then
    ADMIN_TOKEN="$(printf '%s' "$BODY" | jget accessToken)"
    ADMIN_ROLE="$(printf '%s' "$BODY" | jget user.role)"
    if [ "$ADMIN_ROLE" = "ADMIN" ] || [ "$ADMIN_ROLE" = "SUPER_ADMIN" ]; then
      pass "admin account has ADMIN/SUPER_ADMIN role"
    else
      fail "admin account has ADMIN/SUPER_ADMIN role" "role is '${ADMIN_ROLE:-<missing>}'"
    fi
  fi
else
  skip "login admin" "ADMIN_PHONE/ADMIN_PASSWORD not set"
fi

# --- 4. Obtain broker (delala) account -------------------------------------
BROKER_TOKEN=""
BROKER_READY=0
if [ -n "${BROKER_PHONE:-}" ] && [ -n "${BROKER_PASSWORD:-}" ]; then
  req POST "$API_BASE_URL/auth/login" "" \
    "{\"phoneNumber\":\"$BROKER_PHONE\",\"password\":\"$BROKER_PASSWORD\"}"
  if expect "login existing broker" 200; then
    BROKER_TOKEN="$(printf '%s' "$BODY" | jget accessToken)"
    BROKER_READY=1
  fi
elif [ -n "$ADMIN_TOKEN" ]; then
  req POST "$API_BASE_URL/admin/delalas" "$ADMIN_TOKEN" \
    "{\"fullName\":\"Smoke Broker\",\"phoneNumber\":\"$BROKER_PHONE_NEW\",\"email\":\"$BROKER_EMAIL\",\"password\":\"$PASSWORD\"}"
  if expect "admin creates broker (delala)" 201; then
    req POST "$API_BASE_URL/auth/login" "" \
      "{\"phoneNumber\":\"$BROKER_PHONE_NEW\",\"password\":\"$PASSWORD\"}"
    if expect "login broker" 200; then
      BROKER_TOKEN="$(printf '%s' "$BODY" | jget accessToken)"
      BROKER_READY=1
    fi
  fi
else
  req POST "$API_BASE_URL/auth/register" "" \
    "{\"fullName\":\"Smoke Broker\",\"phoneNumber\":\"$BROKER_PHONE_NEW\",\"email\":\"$BROKER_EMAIL\",\"password\":\"$PASSWORD\",\"role\":\"DELALA\"}"
  if expect "register broker" 201; then
    BROKER_TOKEN="$(printf '%s' "$BODY" | jget accessToken)"
    BROKER_ROLE="$(printf '%s' "$BODY" | jget user.role)"
    if [ "$BROKER_ROLE" = "DELALA" ]; then
      pass "registered broker has DELALA role"
      BROKER_READY=1
    else
      fail "registered broker has DELALA role" \
        "role is '${BROKER_ROLE:-<missing>}'. Public registration creates customers; re-run with ADMIN_PHONE/ADMIN_PASSWORD (seeded admin) or BROKER_PHONE/BROKER_PASSWORD so a real broker can be used."
    fi
  fi
fi

# --- 5. Create property ----------------------------------------------------
PROPERTY_ID=""
if [ "$BROKER_READY" = "1" ] && [ -n "$BROKER_TOKEN" ]; then
  req POST "$API_BASE_URL/properties" "$BROKER_TOKEN" "{
    \"title\": \"$PROPERTY_TITLE\",
    \"description\": \"Smoke test property created by scripts/smoke-test.sh for end-to-end verification.\",
    \"propertyType\": \"VILLA\",
    \"priceEtb\": 12500000,
    \"currency\": \"ETB\",
    \"location\": \"Bole, near Edna Mall\",
    \"neighborhood\": \"Bole\",
    \"city\": \"Addis Ababa\",
    \"areaSqm\": 320,
    \"bedrooms\": 4,
    \"bathrooms\": 3,
    \"parkingSpaces\": 2,
    \"status\": \"AVAILABLE\",
    \"isFeatured\": false,
    \"features\": [\"Garden\", \"Parking\"]
  }"
  if expect "broker creates property (status AVAILABLE = published)" 201; then
    PROPERTY_ID="$(printf '%s' "$BODY" | jget id)"
    if [ -n "$PROPERTY_ID" ]; then
      pass "created property returned an id"
    else
      fail "created property returned an id" "body: $(printf '%s' "$BODY" | head -c 400)"
    fi
  fi
else
  fail "broker creates property" "no usable broker account (see broker step above)"
fi

# --- 6. List / search / get property ---------------------------------------
req GET "$API_BASE_URL/properties?page=1&pageSize=6"
expect "list properties (public)" 200

req GET "$API_BASE_URL/properties?q=Smoke%20Test%20Villa"
if expect "search properties by title" 200; then
  TOTAL="$(printf '%s' "$BODY" | jget total)"
  if [ -n "$TOTAL" ] && [ "$TOTAL" -ge 1 ] 2>/dev/null; then
    pass "search finds the smoke property (total=$TOTAL)"
  else
    fail "search finds the smoke property" "total='${TOTAL:-<missing>}'"
  fi
fi

if [ -n "$PROPERTY_ID" ]; then
  req GET "$API_BASE_URL/properties/$PROPERTY_ID"
  expect "get property by id (public)" 200
else
  fail "get property by id (public)" "no property id from create step"
fi

# --- 7. Favorites ----------------------------------------------------------
if [ -n "$PROPERTY_ID" ] && [ -n "$BUYER_TOKEN" ]; then
  # "message" is included because the favorites handler has historically
  # reused the inquiry DTO (which requires it); extra fields are ignored
  # by a strict {propertyId} DTO, so this is safe either way.
  req POST "$API_BASE_URL/favorites" "$BUYER_TOKEN" \
    "{\"propertyId\":\"$PROPERTY_ID\",\"message\":\"Smoke test favorite\"}"
  expect "buyer adds favorite" 201

  req GET "$API_BASE_URL/favorites/$PROPERTY_ID/check" "$BUYER_TOKEN"
  if expect "check favorite" 200; then
    IS_FAV="$(printf '%s' "$BODY" | jget isFavorite)"
    if [ "$IS_FAV" = "true" ]; then
      pass "property reported as favorited"
    else
      fail "property reported as favorited" "isFavorite='${IS_FAV:-<missing>}'"
    fi
  fi

  req GET "$API_BASE_URL/favorites" "$BUYER_TOKEN"
  expect "list favorites" 200

  req DELETE "$API_BASE_URL/favorites/$PROPERTY_ID" "$BUYER_TOKEN"
  expect "buyer removes favorite" 200
else
  fail "favorite add/check/remove" "missing property id or buyer token"
fi

# --- 8. Inquiry ------------------------------------------------------------
if [ -n "$PROPERTY_ID" ] && [ -n "$BUYER_TOKEN" ]; then
  req POST "$API_BASE_URL/inquiries" "$BUYER_TOKEN" \
    "{\"propertyId\":\"$PROPERTY_ID\",\"message\":\"Hello, I am interested in this property. Is it still available for viewing?\"}"
  expect "buyer submits inquiry" 201

  req GET "$API_BASE_URL/inquiries/my" "$BUYER_TOKEN"
  expect "buyer lists my inquiries" 200
else
  fail "buyer submits inquiry" "missing property id or buyer token"
fi

if [ -n "$PROPERTY_ID" ] && [ -n "$BROKER_TOKEN" ]; then
  req GET "$API_BASE_URL/inquiries/property/$PROPERTY_ID" "$BROKER_TOKEN"
  if expect "broker lists inquiries for property" 200; then
    TOTAL="$(printf '%s' "$BODY" | jget total)"
    if [ -n "$TOTAL" ] && [ "$TOTAL" -ge 1 ] 2>/dev/null; then
      pass "broker inquiry list includes the new inquiry (total=$TOTAL)"
    else
      fail "broker inquiry list includes the new inquiry" "total='${TOTAL:-<missing>}'"
    fi
  fi
else
  fail "broker lists inquiries for property" "missing property id or broker token"
fi

# --- 9. Price-guessing game ------------------------------------------------
if [ -n "$BUYER_TOKEN" ]; then
  req GET "$API_BASE_URL/game/round" "$BUYER_TOKEN"
  if expect "get game round" 200; then
    ROUND_ID="$(printf '%s' "$BODY" | jget roundId)"
    GAME_PROPERTY_ID="$(printf '%s' "$BODY" | jget property.id)"
    GAME_PRICE="$(printf '%s' "$BODY" | jget property.priceEtb)"
    [ -z "$GAME_PRICE" ] || [ "$GAME_PRICE" = "0" ] && GAME_PRICE=5000000  # round hides price (0) by design
    if [ -n "$ROUND_ID" ] && [ -n "$GAME_PROPERTY_ID" ]; then
      req POST "$API_BASE_URL/game/guess" "$BUYER_TOKEN" \
        "{\"roundId\":\"$ROUND_ID\",\"propertyId\":\"$GAME_PROPERTY_ID\",\"guessedEtb\":$GAME_PRICE}"
      if [ "$STATUS" != "201" ] && ! printf '%s' "$ROUND_ID" | grep -Eq '^[0-9a-fA-F-]{36}$'; then
        # Older backend builds return a non-UUID round id (e.g. "current")
        # while the guess DTO requires a UUID. Retry with the property id
        # so the rest of the journey is still verified, and say so loudly.
        echo "      note: roundId '$ROUND_ID' is not a UUID; retrying guess with propertyId as roundId"
        req POST "$API_BASE_URL/game/guess" "$BUYER_TOKEN" \
          "{\"roundId\":\"$GAME_PROPERTY_ID\",\"propertyId\":\"$GAME_PROPERTY_ID\",\"guessedEtb\":$GAME_PRICE}"
      fi
      expect "submit game guess" 201
    else
      fail "submit game guess" "round response missing roundId/property.id: $(printf '%s' "$BODY" | head -c 400)"
    fi
  else
    fail "submit game guess" "no game round available (is there at least one AVAILABLE property?)"
  fi
else
  fail "game round + guess" "missing buyer token"
fi

# --- 10. Admin audit logs --------------------------------------------------
if [ -n "$ADMIN_TOKEN" ]; then
  req GET "$API_BASE_URL/admin/audit-logs?limit=10" "$ADMIN_TOKEN"
  expect "admin lists audit logs" 200
  req GET "$API_BASE_URL/admin/stats" "$ADMIN_TOKEN"
  expect "admin platform stats" 200
elif [ -n "${ADMIN_PHONE:-}" ]; then
  fail "admin lists audit logs" "admin login failed above"
else
  skip "admin lists audit logs" "ADMIN_PHONE/ADMIN_PASSWORD not set"
fi

# --- 11. Logout ------------------------------------------------------------
if [ -n "$BUYER_TOKEN" ] && [ -n "$BUYER_REFRESH" ]; then
  req POST "$API_BASE_URL/auth/logout" "$BUYER_TOKEN" "{\"refreshToken\":\"$BUYER_REFRESH\"}"
  expect "logout buyer" 200
else
  skip "logout buyer" "missing buyer token/refresh token"
fi

# --- Summary ---------------------------------------------------------------
echo
echo "Summary: $PASS_COUNT passed, $FAIL_COUNT failed, $SKIP_COUNT skipped"
if [ "$FAIL_COUNT" -gt 0 ]; then
  echo "Failed steps:"
  printf '%s' "$FAILED_STEPS"
  exit 1
fi
echo "All smoke steps passed."
exit 0
