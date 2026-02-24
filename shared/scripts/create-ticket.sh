#!/usr/bin/env bash
set -euo pipefail

severity="${1:-P3}"
summary="${2:-AEEF incident}"
description="${3:-Automated incident ticket created by AEEF}"

: "${JIRA_URL:?JIRA_URL is required}"
: "${JIRA_TOKEN:?JIRA_TOKEN is required}"
project_key="${JIRA_PROJECT_KEY:-AEEF}"

case "$severity" in
  P1) priority="Highest" ;;
  P2) priority="High" ;;
  P3) priority="Medium" ;;
  P4) priority="Low" ;;
  *) echo "invalid severity" >&2; exit 1 ;;
esac

payload="$(jq -n --arg project "$project_key" --arg summary "$summary" --arg desc "$description" --arg priority "$priority" '{fields:{project:{key:$project},summary:$summary,description:$desc,issuetype:{name:"Bug"},priority:{name:$priority}}}')"

curl -fsSL -X POST "${JIRA_URL%/}/rest/api/2/issue" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer ${JIRA_TOKEN}" \
  -d "$payload"
