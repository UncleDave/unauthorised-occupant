# Signed updates: release design and status

The v0.8 app does not fetch or install updates. A signed feed verifier and
signing command now exist; there is no production signing key or installer
wired into the tray. The release channel is the public GitHub Releases page
for this repository. Checking it does not require credentials.

The signed envelope commits to the exact version, target, binary size, and
SHA-256 digest. The binary is selected from a version-specific release with a
fixed filename, not a URL in the manifest. Equal and older versions, incorrect
keys, malformed envelopes, partial downloads, and unrelated redirect hosts
are rejected. Neither the helper nor these tests starts a downloaded binary.

## Before enabling production updates

1. Set up a durable, owner-controlled release signing key in a protected,
   backed-up signing service or vault. Keep its private seed out of the repo,
   release files, shell history, and logs. Review and pin the corresponding
   public key in the application. Publish the release manifest only for a
   reviewed, final, Windows x64 artifact; any platform signing happens first.
2. Build the Windows update handoff so the signed binary is staged without
   changing the installed copy or its data. Preserve Windows download trust
   metadata and Defender policy. Do not execute a download where a normal
   Windows launch is blocked. Do not treat the Ed25519 release signature as
   Windows Authenticode or a Defender verdict.
3. On live Windows, test opt-in, failed verification, file-in-use, interruption
   and rollback. Ensure startup still names the intended copy and existing user
   state is intact. Do not enable unattended installation before this test.

## Release file names

- Manifest: `occupant-windows-x64.manifest.json`
- Final binary: `Occupant-windows-x64.exe`
- Release tag: `vMAJOR.MINOR.PATCH`

The command under `cmd/sign-occupant-release` takes the version and final binary
path as arguments, reads a raw Ed25519 seed only from standard input, and emits
the signed envelope to standard output. Integrate it only in the protected
signing process, not in an untrusted pull request workflow.
