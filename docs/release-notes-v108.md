# Triangulet Plus v108

## Release engineering
- Standardized Windows x64 release assets with versioned installer and portable ZIP filenames.
- Added automated SHA-256 checksum generation for both Windows downloads.
- Added a generated `latest.json` release manifest containing exact filenames, URLs, sizes, and hashes.
- Tightened Windows updater selection so it only accepts the exact installer filename for the release tag.
- The updater rejects ambiguous installer assets and releases without a valid SHA-256 digest.
- Portable ZIPs are never eligible for automatic installer updates.

## Compatibility
- Existing releases and already-published v1–v107 assets are unchanged.
- The application keeps its existing integer version sequence.

## Downloads
- Windows installer: `TrianguletPlus-Setup-v108-win-x64.exe`
- Windows portable: `TrianguletPlus-Portable-v108-win-x64.zip`
- Checksums: `TrianguletPlus-SHA256-v108.txt`
- Update manifest: `latest.json`

## Validation
- CI runs the Go test suite before building.
- CI generates checksums from the final build outputs and validates the generated manifest.
- A successful CI run is required before the release is published.
