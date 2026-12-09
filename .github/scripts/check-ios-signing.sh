#!/usr/bin/env bash
set -euo pipefail

keychain=${1:?usage: check-ios-signing.sh KEYCHAIN}
: "${GIODE_IOS_PROFILE:?Missing iOS app provisioning profile}"
: "${GIODE_IOS_SHARE_PROFILE:?Missing iOS share extension provisioning profile}"
identities=$(security find-identity -v -p codesigning "$keychain")
profile_plist=$(mktemp "${RUNNER_TEMP:-/tmp}/easysend-profile.XXXXXX")
trap 'rm -f "$profile_plist"' EXIT

check_profile() {
  local profile="$1" secret="$2" fingerprint
  security cms -D -i "$profile" -o "$profile_plist"
  # Match Giode, which signs with DeveloperCertificates[0], not any
  # certificate in the profile.
  fingerprint=$(plutil -extract DeveloperCertificates.0 raw -o - "$profile_plist" |
    base64 -D | shasum -a 1 | awk '{print toupper($1)}')
  if ! awk -v hash="$fingerprint" 'toupper($2) == hash {found=1} END {exit !found}' <<< "$identities"; then
    echo "::error::$secret selects certificate $fingerprint, but the imported IOS_CERT_BASE64 has no usable matching signing identity. Use an unexpired Apple Distribution certificate with its private key and regenerate this profile for that certificate."
    return 1
  fi
}
check_profile "$GIODE_IOS_PROFILE" IOS_PROFILE_BASE64
check_profile "$GIODE_IOS_SHARE_PROFILE" IOS_SHARE_PROFILE_BASE64
