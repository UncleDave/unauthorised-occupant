# Signed updates: release design and status

v0.8 does not fetch or install updates. A later source build adds opt-in
automatic checks and **Install on quit**, but the tray menu stays disabled
until both packaged executables have the same trusted release public key.
The release channel is this repository's public GitHub Releases page. Checking
it does not require credentials.

The user accepts an exact signed release in the tray. The already-installed
companion waits until Occupant quits, verifies the same version and digest
again, and downloads the new binary. It swaps into the same folder and keeps
a recovery executable. It never silently starts the downloaded executable.
User data and the existing startup entry are left alone.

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
2. Run Build.ps1 with the actual three-part release version and the trusted
   public key (not the signing seed) using its Version and ReleasePublicKey
   parameters. Include Occupant-updater.exe in the initial ZIP alongside
   Occupant.exe. Future downloadable binaries keep the same public key.
   The manual-launch flow verifies the release signature, marks the staged
   file as from the internet, and uses ReplaceFileW with a recovery destination.
   It never starts either executable. A separate, unused unattended primitive
   additionally requires WinVerifyTrust. The release signature is not a
   Defender verdict or a reason to bypass Windows security.
3. On live Windows, test opt-in, failed verification, file-in-use, interruption
   and rollback. Ensure startup still names the intended copy and existing user
   state is intact. Do not enable unattended installation before this test.

## Windows-only checks

With the repo checked out in a disposable Windows workspace on NTFS, run
`go test ./internal/releasefeed` through the normal Windows security policy.
The native tests use temporary fixture files, not a real installation. They
check that the replacement carries the Internet zone marker, the original
bytes are recoverable, and unsigned content fails the platform trust check.
A successful install of a genuinely signed test release is still a separate
acceptance check.

## Release file names

- Manifest: `occupant-windows-x64.manifest.json`
- Final binary: `Occupant-windows-x64.exe`
- Release tag: `vMAJOR.MINOR.PATCH`

The command under `cmd/sign-occupant-release` takes the version and final binary
path as arguments, reads a raw Ed25519 seed only from standard input, and emits
the signed envelope to standard output. Integrate it only in the protected
signing process, not in an untrusted pull request workflow.
