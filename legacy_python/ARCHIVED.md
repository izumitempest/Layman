# Archived Python toolchain

This directory contains the **original Python/Nuitka** implementation of Layman. It is **not maintained**.

Use the Go toolchain at the repository root:

```bash
go build -o layman .
./layman run script.dvn
```

Release builds in `.github/workflows/release.yml` compile the Go project, not `main.py`.
