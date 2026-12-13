# Advent of Code 2026

Solutions for [Advent of Code 2026](https://adventofcode.com/), implemented across TypeScript, Python, Go, and Rust.

## Repository Structure

Each puzzle lives in its own `day_XX/` directory alongside its `input.txt`:

| Day | Languages & Files |
| --- | --- |
| [day_01](./day_01) | TypeScript (`index.ts`), Go (`main.go`), Rust (`src/main.rs`) |
| [day_02](./day_02) | Python (`main.py`, `main_2.py`), Go (`main.go`), Rust (`src/main.rs`) |

## Running Solutions

Solutions read `input.txt` relative to the working directory, so run commands from inside the target `day_XX/` directory:

```bash
cd day_01
```

- **TypeScript (Bun):**
  ```bash
  bun run index.ts
  ```
- **Python:**
  ```bash
  python3 main.py
  # For puzzles with a separate part 2 script:
  python3 main_2.py
  ```
- **Go:**
  ```bash
  go run main.go
  ```
- **Rust:**
  ```bash
  cargo run
  ```
