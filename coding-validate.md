## information

- Target runtime: Windows PC/SC using winscard.dll. Linux/macOS backends have not yet been implemented.
- Simulated unit tests cover APDU encoding, state, errors, and command dispatch. CIR315B and real MIFARE card communication is unverified.
- Card type must be supplied explicitly; ATR identification is not implemented.
- A single selected reader/card session is maintained only within interactive mode. One-shot commands close the process and lose state.
- Authentication is tracked per Classic sector in the CLI. Actual access permissions remain under card/reader control.
- Write guard blocks Classic manufacturer/trailer blocks and Ultralight pages 0 through 3; other model-specific protected or configuration pages may exist. Test with disposable cards only.
- A key typed as an argument can appear in process listings/history. Do not use production keys.
- Validation commands on the draft source: go test -v ./... (7 PASS), GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o cir315tools.exe . (PASS). The code uploaded to GitHub needs its own CI/build verification.

## incident

- No simulated-test incidents. Accidental writes to writable special pages remain possible without model-specific page maps.
