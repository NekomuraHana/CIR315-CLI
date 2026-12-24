## information

- Target runtime: Windows PC/SC using winscard.dll. Linux/macOS backends have not yet been implemented.
- Simulated unit tests cover APDU encoding, state, errors, and command dispatch. The user confirmed CIR315 reader selection, Ultralight connection, UID retrieval and 4-byte reads of pages 4 and 5.
- Card type must be supplied explicitly; ATR identification is not implemented.
- A single selected reader/card session is maintained only within interactive mode. One-shot commands close the process and lose state.
- Authentication is tracked per Classic sector in the CLI. Actual access permissions remain under card/reader control.
- Write guard blocks Classic manufacturer/trailer blocks and Ultralight pages 0 through 3; other model-specific protected or configuration pages may exist. Test with disposable cards only.
- A key typed as an argument can appear in process listings/history. Do not use production keys.
- Initial draft validation: `go test -v ./...` (7 PASS), `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o cir315tools.exe .` (PASS); these results were for the earlier local draft, not the branch commit.
- Length change: Ultralight reads accept 4/8/12/16 bytes; write lengths 4/16 are sent as a single APDU. Classic remains 16 bytes. The CIR315B guide documents 4-byte Ultralight writes only; 16-byte write acceptance and resulting card memory contents are unverified. No automatic fallback or multi-page splitting is performed.
- Added tests for APDU lengths, invalid lengths, protected pages, and CLI defaults. Execution and Windows build of this update are not verified: the current environment has no Go compiler. Coverage was not measured.

## incident

- No simulated-test incidents. Accidental writes to writable special pages remain possible without model-specific page maps.
