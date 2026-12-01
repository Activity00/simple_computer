# A Working Computer Model

[中文](README.md) | English

This project implements a small 16-bit computer in Go. It separates digital circuits, the system bus, memory, the CPU, and I/O devices into readable modules, then connects them to execute machine code.

The project answers one question: **starting from power-on, how does an instruction travel through memory, the CPU, and the bus before producing output on a display?**

![System overview](docs/imgs/system-overview.svg)

## Quick start

You need Go `1.26` or later. The `go.mod` file targets the Go version available in the development environment.

```bash
go test ./...
go run .
```

Start the browser-based visual display and Snake:

```bash
go run ./cmd/snake
```

Then open `http://localhost:8080`. If the port is busy, choose another one:

```bash
go run ./cmd/snake -addr :18080
```

The program prints:

```text
output: "HELLO, COMPUTER!\n"
steps: 35
transfers: 52
registers: PC=0x0023 A=0x000A Z=false
```

## Module map

| Directory | Purpose |
| --- | --- |
| `circuit` | Basic digital components such as wires, AND, OR, NOT, and XOR gates |
| `bus` | 16-bit address/data bus, device mapping, and bus requests |
| `memory` | 64K words of 16-bit RAM |
| `cpu` | Fetch, decode, execute cycle, and registers |
| `io` | Keyboard input, character display, and memory-mapped framebuffer |
| `computer` | Connects all components into a complete computer |
| `programs/snake` | Machine-code generator for Snake running on the simulated CPU |
| `cmd/snake` | Browser canvas host and keyboard HTTP interface |
| `main.go` | Powers on the computer and prints the execution result |

## Suggested learning path

1. Read [Digital Circuit Basics](docs/数字电路基础.md) to see how Boolean values are combined by logic gates.
2. Read [Bus and Memory Mapping](docs/总线与内存映射.md) to follow a read or write transfer.
3. Read [CPU Instruction Set](docs/CPU指令集.md) to understand the 16-bit machine-code layout.
4. Read [How the Computer Runs](docs/电脑是如何运行的.md) to connect power-on, fetch, execution, and output.
5. Modify `computer.DemoProgram` or add a test and observe how the instruction stream changes the result.

## Design choices

This is an educational model focused on a complete, observable data path. The CPU has an accumulator `A`, an index register `X`, a program counter `PC`, and a zero flag `Z`. Each instruction occupies one 16-bit word. The top 4 bits hold the opcode, and the lower 12 bits hold an immediate value or address. `X` works with indirect addressing instructions for dynamic pixel addresses and the Snake body array.

The display receives characters at address `0x0FF0`. When the CPU executes `OUT 0x0FF0`, the bus sends the low 8 bits of the accumulator to the display adapter. The keyboard is mapped to `0x0FE0` and returns the next queued key code when read.

More explanations and diagrams are available in [`docs/`](docs/README.md).

The browser version does not draw the snake in host-side game logic. The simulated CPU writes colors to the 32×24 framebuffer at `0x0800–0x09FF` and writes a present signal to `0x0FF1`; the host page only displays that framebuffer and sends keyboard values into the keyboard queue.

The Snake moves approximately every `250 ms`. Each movement cycle reads the keyboard port once before checking the direction value, so the arrow keys and `W/A/S/D` controls work consistently.

## Extending the model

The implementation is intentionally small so that each step can be inspected. Natural next steps include adding a stack and `CALL/RET`, Snake growth and collision detection, timer interrupts, an assembler, and a ROM boot sequence.
