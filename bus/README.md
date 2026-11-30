# 总线

`bus.Bus` 模拟一条 16 位系统总线。CPU 通过地址、数据和读写方向访问 RAM 或内存映射 I/O。

![总线架构](../docs/imgs/system-overview.svg)

## 三类信号

| 信号 | 在模型中的表现 | 作用 |
| --- | --- | --- |
| 地址 | `Read(address)` 或 `Write(address, value)` 的 `address` | 选择目标设备 |
| 数据 | `uint16` | 传输一个 16 位字 |
| 控制 | `IsRead()` 和设备的读写方法 | 表示传输方向 |

## 设备映射

RAM 先覆盖整个地址空间，显示器和键盘再注册自己的地址。总线从最后一个映射开始查找，所以 I/O 设备可以覆盖 RAM 的对应地址。

```go
systemBus := bus.NewBus(16)
ram := memory.NewMemory64K(systemBus)
_ = systemBus.MapDevice(0x0FF0, 0x0FF0, display)
```

完整的地址表和读写过程见 [总线与内存映射](../docs/总线与内存映射.md)。
