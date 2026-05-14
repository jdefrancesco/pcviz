# pcviz

`pcviz` is a Linux page-cache visualizer written in Go using Bubble Tea.

It provides a real-time TUI for exploring:

- page residency in the Linux page cache
- page-aligned file mappings
- live mmap-backed hex inspection
- cache population behavior
- byte-level page mutation visualization foundations

The project was inspired by exploit research tooling and low-level Linux VM instrumentation visualizations.



---

# Architecture

`pcviz` currently uses:

| Component | Purpose |
|---|---|
| `mmap()` | Map target file into memory |
| `mincore()` | Query page-cache residency |
| Bubble Tea | Interactive TUI |
| Lip Gloss | Terminal styling/layout |
| Hex renderer | Page inspection |
| Go syscall layer | Linux VM interaction |

---

# Build

## Requirements

- Linux
- Go 1.22+
- Terminal with UTF-8 support

---

## Install Dependencies

```bash
go mod tidy
```

---

## Build

```bash
go build -o pcviz
```

Or build statically:

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o pcviz
```

---

# Usage

```bash
./pcviz /path/to/file
```

Example:

```bash
./pcviz /bin/bash
```

---

# Controls

| Key | Action |
|---|---|
| `h` / `←` | Move left |
| `l` / `→` | Move right |
| `j` / `↓` | Move down |
| `k` / `↑` | Move up |
| `r` | Touch/fault selected page |
| `q` | Quit |

---

# Testing Cache Behavior

## Drop Page Cache

```bash
sudo sh -c 'sync; echo 3 > /proc/sys/vm/drop_caches'
```

Then launch `pcviz` and observe residency changes.

---

## Populate Cache

```bash
cat /bin/bash > /dev/null
```

You should see additional pages become resident.

---

# How It Works

## mmap()

The target file is mapped read-only into userspace memory.

```c
mmap(fd, PROT_READ, MAP_SHARED)
```

This allows direct inspection of cached file-backed pages.

---

## mincore()

`mincore()` returns residency information for each page in the mapped range.

```c
mincore(addr, length, vec)
```

Each byte in `vec` corresponds to one page.

Bit 0 indicates whether the page is resident.



