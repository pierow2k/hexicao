% hexicao(1) Version {{version}}| General Commands Manual <!-- markdownlint-disable MD041 -->
%
% {{version}}

# NAME

**hexicao** - Convert a 24-bit ICAO identifier into commonly used formats

# SYNOPSIS

| **hexicao** \[options\] \<**N-NUMBER**|**ICAO**\>

# DESCRIPTION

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

# OPTIONS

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

# EXAMPLES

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

# BUGS

Report issues at the project tracker: https://github.com/pierow2k/hexicao/issues

# COPYRIGHT

Copyright (C) {{copyright_date}} Pierow2K.

# LICENSE

hexicao is distributed under the MIT License.  
See the `LICENSE` file for details.
