# Initial MIFARE CLI (Issue #2)

Windows PC/SC implementation, using Go standard library without extra Go packages.

Build:

```powershell
go build -o cir315tools.exe .
.\cir315tools.exe
```

Interactive commands: `list`, `connectReader "<name>"`, `connectCard classic|ultralight`, `cardUID`, `cardAuth <block> <A|B> <slot:0|1> <12-key-hex>`, `cardRead <block/page>`, `cardWrite <block/page> <hex>`, `disconnectCard`, `exit`.

Example with a disposable test MIFARE Classic tag:

```text
list
connectReader "CIR315..."
connectCard classic
cardUID
cardAuth 4 A 0 FFFFFFFFFFFF
cardRead 4
```

For Ultralight, use `connectCard ultralight`, then `cardRead 4`. The guide specifies 4-byte reads (and writes) for Ultralight in this APDU interface, and 16-byte reads/writes for Classic. Commands also accept single-shot execution, but processes do not share state; use interactive mode for multi-step tasks.

**Danger:** `cardWrite` is destructive. It blocks Classic block 0/sector trailers and Ultralight pages 0–3 but does **not** identify variant-specific configuration/lock areas. Use only disposable tags and explicitly known writable data locations. No automatic ATR card-type validation or physical-device validation has been performed.

Reference: CIR315B Dual Interface Smart Card Reader Developer Guide v2.00 (August 2021), sections 5.3.1–5.3.2.
