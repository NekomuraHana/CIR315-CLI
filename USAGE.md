# Initial MIFARE CLI (Issue #2)

Windows PC/SC implementation, using Go standard library without extra Go packages.

Build:

```powershell
go build -o cir315tools.exe .
.\cir315tools.exe
```

Interactive commands: `list`, `connectReader "<name>"`, `connectCard classic|ultralight`, `cardUID`, `cardAuth <block> <A|B> <slot:0|1> <12-key-hex>`, `cardRead <block/page> [length]`, `cardWrite <block/page> <hex>`, `disconnectCard`, `exit`.

Example with a disposable test MIFARE Classic tag:

```text
list
connectReader "CIR315..."
connectCard classic
cardUID
cardAuth 4 A 0 FFFFFFFFFFFF
cardRead 4
```

For Ultralight, use `connectCard ultralight`, then `cardRead 4`. Ultralight reads default to 4 bytes and accept explicit lengths of 4, 8, 12 or 16 bytes; Classic reads and writes remain 16 bytes. Ultralight writes accept 4 or 16 bytes and pass the actual length as Lc in a single APDU. The 16-byte write is an experimental reader compatibility test: the CIR315B guide specifies only 4-byte Ultralight writes. A 16-byte Compatibility Write does not imply 16 bytes are committed to tag memory.

```text
cardRead 4
cardRead 4 16
cardWrite 4 01020304
cardWrite 4 00112233445566778899AABBCCDDEEFF
```

Commands also accept single-shot execution, but processes do not share state; use interactive mode for multi-step tasks.

**Danger:** `cardWrite` is destructive. It blocks Classic block 0/sector trailers and Ultralight pages 0–3 but does **not** identify variant-specific configuration/lock areas. Use only disposable tags and explicitly known writable data locations. Automatic ATR card-type validation is not implemented. Initial Ultralight UID and 4-byte reads were confirmed by the user; the new length options and writes need hardware verification.

Reference: CIR315B Dual Interface Smart Card Reader Developer Guide v2.00 (August 2021), sections 5.3.1–5.3.2.
