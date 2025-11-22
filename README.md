# Finalyzer

Finalyzer is a Go-based CLI that extracts enums from C translation units using libclang. It is meant to be paired with KMax and the Linux kernel so you can inspect how enum values change across configurations and catch duplicate values that may signal bugs.

## Features

- `finalyzer analyze`: process a `compile_commands.json` for one kernel configuration and emit a JSON report that lists every enum's resolved values and source locations.
- `finalyzer merge`: combine multiple per-configuration JSON reports into a single Markdown document that highlights positions with conflicting definitions or duplicated values.
- Parallel translation-unit processing for fast analysis on large code bases.

## Prerequisites

- Go 1.21+ toolchain.
- libclang and headers (e.g., `libclang-dev` on Debian or `llvm` packages for your distro).
- Linux kernel source tree with `make compile_commands.json` support.
- [KMax](https://github.com/stg-tud/kmax) or an equivalent tool that emits per-config `.config` files.

## Building

```bash
git clone <repo-url>
cd finalyzer
go build ./cmd/finalyzer
```

This produces the `finalyzer` binary in the current directory. Ensure `libclang` is discoverable via your system's library search path.

## Usage

### Analyze one configuration

```bash
./finalyzer analyze \
  --compile-commands /path/to/compile_commands.json \
  --config-id x86_64_defconfig \
  --out reports/x86_64_defconfig.enums.json \
  --jobs 16
```

This reads the compile database, parses each C translation unit with libclang, and writes a JSON payload shaped as:

```json
{
  "configId": "x86_64_defconfig",
  "enums": [
    {
      "file": "/abs/path/include/linux/foo.h",
      "line": 42,
      "column": 5,
      "tagName": "color",
      "typedefName": null,
      "enumerators": [
        { "name": "RED", "value": 1 },
        { "name": "GREEN", "value": 2 }
      ]
    }
  ]
}
```

### Merge multiple configs

```bash
./finalyzer merge \
  --out kernel_enums_report.md \
  reports/x86_64_defconfig.enums.json \
  reports/arm64_defconfig.enums.json
```

The resulting Markdown contains a summary plus one section per source position, listing every configuration's enum definition and flagging duplicates or mismatched values.

## Workflow with Linux kernel + KMax

1. Use KMax to enumerate interesting kernel configurations.
2. For each configuration:
   - Prepare a dedicated build directory (e.g., `build/config_<id>`).
   - Drop the `.config` file there and run `make O=... olddefconfig`.
   - Produce `compile_commands.json` via `make O=... LLVM=1 compile_commands.json`.
   - Run `finalyzer analyze` for that configuration and store its JSON report under `reports/`.
3. After all configs are processed, run `finalyzer merge` on every JSON file to produce a Markdown report.

See `kernel_enum_analysis.sh` for an end-to-end orchestration script that wires these steps together.

## Bash automation

`kernel_enum_analysis.sh` demonstrates how to invoke KMax, build per-config compile databases, call Finalyzer, and finally merge the reports. Adjust the placeholder commands marked in the script to match your environment and KMax output format.

## Caveats

- Finalyzer expects libclang to understand the compiler flags from the compile database; make sure you generate the database from the same host/toolchain you analyze on.
- The tool focuses on enums declared in `.c` translation units. Header-only enums that never participate in a TU compilation will not be seen.
- Markdown reports emphasize enums with duplicates or cross-config differences; identical definitions across configs are listed but produce no "Issues" section.
