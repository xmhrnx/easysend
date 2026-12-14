#!/usr/bin/env bash
set -euo pipefail
umask 077

# Avoid the Developer ID keychain used for the DMG. The installer private
# key must be usable by productsign without a desktop permission prompt.
keychain="$RUNNER_TEMP/easysend-store.keychain-db"
profile="$RUNNER_TEMP/store.provisionprofile"
tmp=$(mktemp -d "$RUNNER_TEMP/store-import.XXXXXX")
trap 'rm -f "$tmp/app.p12" "$tmp/installer.p12" "$tmp/profile.plist"; rmdir "$tmp"' EXIT
password=$(openssl rand -hex 24)
security create-keychain -p "$password" "$keychain"
security set-keychain-settings -lut 3600 "$keychain"
security unlock-keychain -p "$password" "$keychain"
security list-keychains -d user -s "$keychain"
security default-keychain -d user -s "$keychain"

printf '%s' "$MACOS_STORE_CERT_BASE64" | base64 -D > "$tmp/app.p12"
printf '%s' "$MACOS_INSTALLER_CERT_BASE64" | base64 -D > "$tmp/installer.p12"
printf '%s' "$MACOS_PROFILE_BASE64" | base64 -D > "$profile"
# Both certificates can use the same private key. Set the full tool list
# on the first import too, in case the second import reuses that key.
access=(-T /usr/bin/codesign -T /usr/bin/productsign)
security import "$tmp/app.p12" -k "$keychain" -P "$MACOS_STORE_CERT_PASS" "${access[@]}"
security import "$tmp/installer.p12" -k "$keychain" -P "$MACOS_INSTALLER_CERT_PASS" "${access[@]}"
security set-key-partition-list -S apple-tool:,apple:,codesign: -s -k "$password" "$keychain" >/dev/null

# Match the exact certificate Giode uses for signing the .app.
security cms -D -i "$profile" -o "$tmp/profile.plist"
fingerprint=$(plutil -extract DeveloperCertificates.0 raw -o - "$tmp/profile.plist" |
  base64 -D | shasum -a 1 | awk '{print toupper($1)}')
identities=$(security find-identity -v -p codesigning "$keychain")
if ! awk -v hash="$fingerprint" 'toupper($2) == hash {found=1} END {exit !found}' <<< "$identities"; then
  echo '::error::MACOS_STORE_CERT_BASE64 must include the private key for the first certificate in MACOS_PROFILE_BASE64.'
  exit 1
fi

installer=$(security find-identity -v -p basic "$keychain" |
  awk -F '"' '$2 ~ /^(3rd Party Mac Developer Installer|Mac Installer Distribution):/ {print $2}')
if [[ -z "$installer" || "$installer" == *$'\n'* ]]; then
  echo '::error::MACOS_INSTALLER_CERT_BASE64 must contain exactly one valid Mac Installer Distribution identity with its private key.'
  exit 1
fi
{
  echo "GIODE_MACOS_STORE_PROFILE=$profile"
  echo "STORE_KEYCHAIN=$keychain"
  echo "STORE_SIGNER=$fingerprint"
  echo "STORE_INSTALLER=$installer"
} >> "$GITHUB_ENV"
