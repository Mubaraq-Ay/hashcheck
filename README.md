# Hashcheck

Hashcheck is a Go command-line tool that calculates SHA-256 hashes, saves them to checksum files, and compares files by their hashes. It uses only the Go standard library.

## Install

With Go 1.27.1 or later, open PowerShell or Git Bash in the project folder and run:

```powershell
go install .
```

Run `go install .` again after pulling changes to update an existing installation.

Go installs `hashcheck.exe` in `GOBIN`. If `go env GOBIN` prints a blank line, the executable goes in the `bin` folder under `go env GOPATH`, usually `%USERPROFILE%\go\bin`.

### PowerShell

Add that directory to your Windows user `Path` and open a new PowerShell window. Verify that PowerShell can find the command:

```powershell
Get-Command hashcheck
```

### Git Bash

If `hashcheck` is already on your Windows user `Path`, open a new Git Bash window. Otherwise, add these lines to `~/.bashrc`:

```bash
go_bin="$(go env GOBIN)"
if [ -z "$go_bin" ]; then
    go_bin="$(go env GOPATH)/bin"
fi
export PATH="$PATH:$(cygpath -u "$go_bin")"
```

`cygpath -u` converts the Windows path to a path Git Bash can use. Load the changes and verify that Git Bash can find Hashcheck:

```bash
source ~/.bashrc
command -v hashcheck
```

If a new Git Bash window doesn't load `~/.bashrc`, add `source ~/.bashrc` to `~/.bash_profile`.

### Installation troubleshooting

If Go reports `error obtaining VCS status` during installation, run `go install -buildvcs=false .` to build without embedding Git metadata.

## Usage

The same commands work in PowerShell and Git Bash. Print a file's SHA-256 hash as 64 hexadecimal characters:

```powershell
hashcheck report.pdf
```

Compare two files:

```powershell
hashcheck compare report.pdf copy.pdf
```

The comparison prints `Files match.` if the hashes are equal or `Files differ.` if they differ. Quote paths that contain spaces.

### Save a checksum

Save a checksum alongside its source file:

```powershell
hashcheck save report.pdf
```

This creates `report.pdf.sha256` with the hash on one line and prints the checksum file's path. If the checksum file already exists, the command exits with an error and preserves it.

To check the file later, run `hashcheck report.pdf` and compare the output with the saved hash in `report.pdf.sha256`.
