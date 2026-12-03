<!-- markdownlint-disable no-inline-html no-emphasis-as-heading first-line-h1 -->
# hexicao

![hexicao banner](./assets/hexicao_banner-1200x400.png)

`hexicao` is a command-line utility for converting a 24-bit ICAO identifier
into commonly used formats.

The input format is detected automatically based on the shape of the
provided string: a 6-character hexadecimal address (e.g., "a1b2c3"), an
8-character octal string, or a 24-character binary string.

Additionally, an FAA N-Number (tail number) can be provided. It will be
resolved to its corresponding ICAO identifier before conversion.

The command outputs the identifier in binary, hexadecimal, and octal
formats, along with the associated N-Number.

hexicao supports output in a variety of common formats.

<!-- TABLE OF CONTENTS -->
<details closed="closed">
  <summary>
    <h2 style="display: inline-block">Table of Contents</h2>
  </summary>

- [Usage](#usage)
  - [Options](#options)
- [Examples](#examples)
- [Installation](#installation)
- [License](#license)

</details>

## Usage

```bash
hexicao [options] <N-NUMBER|ICAO>
```

### Options

| Short | Long         | Description                      |
| ----- | ------------ | -------------------------------- |
| `-c`  | `--csv`      | Output as comma separated values |
| `-h`  | `--help`     | Help                             |
| `-H`  | `--html`     | Output as HTML                   |
| `-j`  | `--json`     | Output as JSON                   |
| `-m`  | `--markdown` | Output as Markdown table         |
| `-p`  | `--plain`    | Output plain text                |
| `-t`  | `--text`     | Output as ASCII text table       |
| `-T`  | `--tsv`      | Output as tab separated values   |
| `-v`  | `--version`  | Version & Build information      |

## Examples

**ICAO as Hex:**

```bash
hexicao a02271
```

**ICAO as Octal:**

```bash
hexicao 52657353
```

**ICAO as Binary:**

```bash
hexicao 101010110101111011101011
```

**N-Number to ICAO:**

```bash
hexicao N83130
```

## Installation

Precompiled binaries are available for most popular platforms. Visit the
[Releases](https://github.com/pierow2k/hexicao/releases) page to download
the appropriate binary for your operating system and architecture.

## License

hexicao is distributed under the MIT License. See the
[LICENSE](LICENSE) file for more details.
