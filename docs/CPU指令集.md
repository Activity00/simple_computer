# CPU 指令集

每条指令是一个 16 位字。

![取指译码执行](imgs/fetch-decode-execute.svg)

```text
15            12 11                         0
+---------------+----------------------------+
|   opcode 4bit |      operand 12bit         |
+---------------+----------------------------+
```

`cpu.Encode` 负责把操作码和操作数拼成机器码，`cpu.Decode` 在 CPU 内部把它们拆开。12 位操作数可以表示 `0x000` 到 `0xFFF`，因此示例程序把显示寄存器放在 `0x0FF0`。

## 指令表

| 操作码 | 汇编形式 | 行为 |
| ---: | --- | --- |
| `0x0` | `NOP` | 什么也不做 |
| `0x1` | `LDI value` | 把立即数装入 `A` |
| `0x2` | `ADD value` | `A = A + value` |
| `0x3` | `STA address` | 把 `A` 写入内存 |
| `0x4` | `LDA address` | 从内存读入 `A` |
| `0x5` | `JMP address` | 无条件跳转 |
| `0x6` | `JZ address` | `Z=1` 时跳转 |
| `0x7` | `OUT address` | 把 `A` 写入设备 |
| `0x8` | `IN address` | 从设备读入 `A` |
| `0x9` | `HLT` | 停机 |
| `0xA` | `SUB value` | `A = A - value` |
| `0xB` | `XOR value` | `A = A XOR value` |
| `0xC` | `TAX` | `X = A` |
| `0xD` | `LDAIndirect` | `A = memory[X]` |
| `0xE` | `STAIndirect` | `memory[X] = A` |
| `0xF` | `JNZ address` | `Z=0` 时跳转 |

## 取指—译码—执行

`CPU.Step` 的顺序是固定的。

1. 读取 `PC` 指向的 16 位字。
2. `Decode` 取出最高 4 位操作码和低 12 位操作数。
3. `PC` 先加一，为顺序执行准备下一地址。
4. 执行操作码。跳转指令可以覆盖刚刚加一后的 `PC`。
5. 根据 `A == 0` 更新零标志 `Z`。
6. 记录一条 `Trace`，便于文档和测试检查状态变化。

为了支持动态像素地址和蛇身数组，CPU 还有一个 `X` 索引寄存器。`TAX` 把累加器复制到 `X`，随后 `LDAIndirect` 和 `STAIndirect` 可以访问 `memory[X]`。

## 一段机器码

下面的程序把 `2 + 3` 写入地址 `0x0200`。

```go
[]uint16{
    cpu.Encode(cpu.LDI, 2),
    cpu.Encode(cpu.ADD, 3),
    cpu.Encode(cpu.STA, 0x0200),
    cpu.Encode(cpu.HLT, 0),
}
```

这个例子完整经过了取指、算术运算、总线写入和停机四个阶段。
