#!/usr/bin/env bash
set -euo pipefail

dmg=${1:?usage: notarize-dmg.sh FILE.dmg}
: "${NOTARY_APPLE_ID:?Set the GIODE_NOTARY_ID secret}"
: "${NOTARY_PASSWORD:?Set the GIODE_NOTARY_PASS secret}"
team=${NOTARY_TEAM_ID:-}
if [[ -z "$team" ]]; then
  signing_info=$(codesign -dv "$dmg" 2>&1)
  team=$(sed -n 's/^TeamIdentifier=//p' <<< "$signing_info")
fi
if [[ -z "$team" || "$team" == 'not set' ]]; then
  echo '::error::Could not infer the signing team. Set the GIODE_NOTARY_TEAM_ID secret.'
  exit 1
fi
auth=(--apple-id "$NOTARY_APPLE_ID" --team-id "$team" --password "$NOTARY_PASSWORD")

# Upload once. A timeout checking status does not mean Apple lost the upload.
submission=$(xcrun notarytool submit "$dmg" "${auth[@]}" --output-format json)
id=$(jq -er '.id | strings | select(length > 0)' <<< "$submission")
echo "Notarization submission: $id"
for ((attempt = 1; attempt <= 30; attempt++)); do
  if response=$(xcrun notarytool info "$id" "${auth[@]}" --output-format json 2>&1); then
    status=$(jq -er '.status' <<< "$response")
    case "$status" in
      Accepted)
        xcrun stapler staple "$dmg"
        xcrun stapler validate "$dmg"
        exit 0
        ;;
      'In Progress') ;;
      Invalid|Rejected)
        echo "::error::Apple rejected notarization submission $id ($status)."
        xcrun notarytool log "$id" "${auth[@]}" || true
        exit 1
        ;;
      *)
        echo "::error::Unexpected notarization status for $id: $status"
        exit 1
        ;;
    esac
  elif grep -Eiq 'timed out|timeout|NSURLErrorDomain|HTTP[^[:digit:]]*(429|5[0-9][0-9])' <<< "$response"; then
    echo "::warning::Notarization status check $attempt for $id failed temporarily. Retrying the same submission."
  else
    printf '%s\n' "$response" >&2
    exit 1
  fi
  if ((attempt < 30)); then sleep 20; fi
done
echo "::error::Notarization did not finish within the polling budget. Check submission $id in notarytool."
exit 1
