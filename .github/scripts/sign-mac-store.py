"""Sign EasySend with its actual Mac capabilities and smoke-test a local copy."""

import os
from pathlib import Path
import plistlib
import subprocess
import tempfile


def entitlements(app, arch=None):
    args = ["codesign", "--display", "--xml", "--entitlements", "-"]
    if arch:
        args.extend(["--arch", arch])
    return plistlib.loads(subprocess.check_output([*args, app]))


def store_permissions(original, bundle_id):
    # Giode copies the profile's grants, including wildcard keychain and app
    # groups, into the signature. The share extension only exists on iOS.
    team = original["com.apple.developer.team-identifier"]
    app_id = original["com.apple.application-identifier"]
    if not team or "*" in team or app_id != f"{team}.{bundle_id}":
        raise ValueError("Unexpected Mac signing team or application identifier")
    sandbox = {}
    for capability in (
        "app-sandbox", "network.client", "network.server",
        "files.bookmarks.app-scope", "files.user-selected.read-write",
        "files.downloads.read-write",
    ):
        key = "com.apple.security." + capability
        if original.get(key) is not True:
            raise ValueError(f"Missing Mac sandbox permission {key}")
        sandbox[key] = True
    return {
        **sandbox,
        "com.apple.application-identifier": app_id,
        "com.apple.developer.team-identifier": team,
    }, sandbox


def sign(app, permissions, path, identity, *options):
    path.write_bytes(plistlib.dumps(permissions))
    subprocess.run(["codesign", "--force", "--options", "runtime", "--sign",
                    identity, *options, "--entitlements", path, app], check=True)
    subprocess.run(["codesign", "--verify", "--deep", "--strict", app], check=True)


def check_launch(app, sandbox, tmp):
    # Distribution signatures are for Apple to process. Launch a disposable
    # copy with the same sandbox and no profile-restricted permissions.
    copy = tmp / app.name
    subprocess.run(["ditto", app, copy], check=True)
    (copy / "Contents/embedded.provisionprofile").unlink()
    sign(copy, sandbox, tmp / "sandbox.plist", "-", "--timestamp=none")
    try:
        result = subprocess.run([copy / "Contents/MacOS/EasySend"], timeout=12)
    except subprocess.TimeoutExpired:
        # subprocess.run killed and reaped the surviving app.
        print("EasySend stayed running for 12 seconds in the Mac sandbox.")
        return
    raise SystemExit(f"EasySend quit during sandbox startup (status {result.returncode})")


def main():
    app = Path("dist/macos/appstore/EasySend.app")
    info = plistlib.loads((app / "Contents/Info.plist").read_bytes())
    store, sandbox = store_permissions(entitlements(app), info["CFBundleIdentifier"])
    with tempfile.TemporaryDirectory(dir=os.environ["RUNNER_TEMP"]) as directory:
        tmp = Path(directory)
        sign(app, store, tmp / "store.plist", os.environ["STORE_SIGNER"],
             "--keychain", os.environ["STORE_KEYCHAIN"])
        for arch in ("arm64", "x86_64"):
            if entitlements(app, arch) != store:
                raise SystemExit(f"Incorrect Mac App Store entitlements for {arch}")
        check_launch(app, sandbox, tmp)


if __name__ == "__main__":
    main()
