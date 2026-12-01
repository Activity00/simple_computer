package snake

import (
	"fmt"
	"simple_computer/cpu"
	"simple_computer/io"
)

const (
	directionAddress = 0x0200
	headXAddress     = 0x0201
	headYAddress     = 0x0202
	headIndexAddress = 0x0203
	headPosAddress   = 0x0204
	tailPosAddress   = 0x0205
	foodStateAddress = 0x0206
	inputAddress     = 0x0207
	delayAddress     = 0x0208

	bodyBase = 0x0300

	colorBackground = 0
	colorSnake      = 1
	colorHead       = 2
	colorFood       = 3

	initialHeadIndex = 5*io.FramebufferWidth + 5
	snakeLength      = 5
	moveDelayTicks   = 120
)

const (
	keyUp    = 1
	keyDown  = 2
	keyLeft  = 3
	keyRight = 4
)

type fixup struct {
	position int
	label    string
}

type assembler struct {
	code   []uint16
	labels map[string]uint16
	fixups []fixup
}

func newAssembler() *assembler { return &assembler{labels: make(map[string]uint16)} }

func (a *assembler) emit(op cpu.Opcode, operand uint16) {
	a.code = append(a.code, cpu.Encode(op, operand))
}

func (a *assembler) label(name string) { a.labels[name] = uint16(len(a.code)) }

func (a *assembler) jump(op cpu.Opcode, label string) {
	a.fixups = append(a.fixups, fixup{position: len(a.code), label: label})
	a.emit(op, 0)
}

func (a *assembler) set(address, value uint16) {
	a.emit(cpu.LDI, value)
	a.emit(cpu.STA, address)
}

func (a *assembler) drawIndex(index uint16, color uint16) {
	a.emit(cpu.LDI, index)
	a.emit(cpu.ADD, io.FramebufferBase)
	a.emit(cpu.TAX, 0)
	a.emit(cpu.LDI, color)
	a.emit(cpu.STAIndirect, 0)
}

func (a *assembler) drawStoredIndex(address, color uint16) {
	a.emit(cpu.LDA, address)
	a.emit(cpu.ADD, io.FramebufferBase)
	a.emit(cpu.TAX, 0)
	a.emit(cpu.LDI, color)
	a.emit(cpu.STAIndirect, 0)
}

func (a *assembler) finish() ([]uint16, error) {
	for _, item := range a.fixups {
		address, ok := a.labels[item.label]
		if !ok {
			return nil, fmt.Errorf("unknown snake label %q", item.label)
		}
		op, _ := cpu.Decode(a.code[item.position])
		a.code[item.position] = cpu.Encode(op, address)
	}
	return a.code, nil
}

// Program returns the machine code executed by the simulated CPU. It draws a
// fixed-length snake, wraps around the board, accepts WASD/arrow key codes,
// and moves food through three positions after it is eaten.
func Program() ([]uint16, error) {
	a := newAssembler()

	a.set(directionAddress, 0)
	a.set(headXAddress, 5)
	a.set(headYAddress, 5)
	a.set(headIndexAddress, initialHeadIndex)
	a.set(headPosAddress, 0)
	a.set(tailPosAddress, 1)
	a.set(foodStateAddress, 0)

	initialBody := []uint16{initialHeadIndex, initialHeadIndex - 1, initialHeadIndex - 2, initialHeadIndex - 3, initialHeadIndex - 4}
	for index, cell := range initialBody {
		a.set(bodyBase+uint16(index), cell)
		if index == 0 {
			a.drawIndex(cell, colorHead)
		} else {
			a.drawIndex(cell, colorSnake)
		}
	}
	a.drawIndex(200, colorFood)
	a.emit(cpu.LDI, 0)
	a.emit(cpu.OUT, io.VideoPresentAddress)

	a.label("loop")
	a.emit(cpu.IN, io.KeyboardAddress)
	a.emit(cpu.STA, inputAddress)
	a.emit(cpu.LDA, inputAddress)
	a.emit(cpu.SUB, keyUp)
	a.jump(cpu.JZ, "setUp")
	a.emit(cpu.LDA, inputAddress)
	a.emit(cpu.SUB, keyDown)
	a.jump(cpu.JZ, "setDown")
	a.emit(cpu.LDA, inputAddress)
	a.emit(cpu.SUB, keyLeft)
	a.jump(cpu.JZ, "setLeft")
	a.emit(cpu.LDA, inputAddress)
	a.emit(cpu.SUB, keyRight)
	a.jump(cpu.JZ, "setRight")
	a.jump(cpu.JMP, "eraseTail")

	a.label("setUp")
	a.set(directionAddress, 3)
	a.jump(cpu.JMP, "eraseTail")
	a.label("setDown")
	a.set(directionAddress, 1)
	a.jump(cpu.JMP, "eraseTail")
	a.label("setLeft")
	a.set(directionAddress, 2)
	a.jump(cpu.JMP, "eraseTail")
	a.label("setRight")
	a.set(directionAddress, 0)

	a.label("eraseTail")
	a.emit(cpu.LDA, tailPosAddress)
	a.emit(cpu.ADD, bodyBase)
	a.emit(cpu.TAX, 0)
	a.emit(cpu.LDAIndirect, 0)
	a.emit(cpu.ADD, io.FramebufferBase)
	a.emit(cpu.TAX, 0)
	a.emit(cpu.LDI, colorBackground)
	a.emit(cpu.STAIndirect, 0)

	a.emit(cpu.LDA, directionAddress)
	a.jump(cpu.JZ, "moveRight")
	a.emit(cpu.SUB, 1)
	a.jump(cpu.JZ, "moveDown")
	a.emit(cpu.SUB, 1)
	a.jump(cpu.JZ, "moveLeft")
	a.jump(cpu.JMP, "moveUp")

	a.label("moveRight")
	a.emit(cpu.LDA, headXAddress)
	a.emit(cpu.ADD, 1)
	a.emit(cpu.STA, headXAddress)
	a.emit(cpu.SUB, io.FramebufferWidth)
	a.jump(cpu.JZ, "wrapRight")
	a.emit(cpu.LDA, headIndexAddress)
	a.emit(cpu.ADD, 1)
	a.emit(cpu.STA, headIndexAddress)
	a.jump(cpu.JMP, "storeHead")
	a.label("wrapRight")
	a.set(headXAddress, 0)
	a.emit(cpu.LDA, headIndexAddress)
	a.emit(cpu.SUB, io.FramebufferWidth-1)
	a.emit(cpu.STA, headIndexAddress)
	a.jump(cpu.JMP, "storeHead")

	a.label("moveDown")
	a.emit(cpu.LDA, headYAddress)
	a.emit(cpu.ADD, 1)
	a.emit(cpu.STA, headYAddress)
	a.emit(cpu.SUB, io.FramebufferHeight)
	a.jump(cpu.JZ, "wrapDown")
	a.emit(cpu.LDA, headIndexAddress)
	a.emit(cpu.ADD, io.FramebufferWidth)
	a.emit(cpu.STA, headIndexAddress)
	a.jump(cpu.JMP, "storeHead")
	a.label("wrapDown")
	a.set(headYAddress, 0)
	a.emit(cpu.LDA, headIndexAddress)
	a.emit(cpu.ADD, (io.FramebufferHeight-1)*io.FramebufferWidth)
	a.emit(cpu.STA, headIndexAddress)
	a.jump(cpu.JMP, "storeHead")

	a.label("moveLeft")
	a.emit(cpu.LDA, headXAddress)
	a.jump(cpu.JZ, "wrapLeft")
	a.emit(cpu.SUB, 1)
	a.emit(cpu.STA, headXAddress)
	a.emit(cpu.LDA, headIndexAddress)
	a.emit(cpu.SUB, 1)
	a.emit(cpu.STA, headIndexAddress)
	a.jump(cpu.JMP, "storeHead")
	a.label("wrapLeft")
	a.set(headXAddress, io.FramebufferWidth-1)
	a.emit(cpu.LDA, headIndexAddress)
	a.emit(cpu.ADD, io.FramebufferWidth-1)
	a.emit(cpu.STA, headIndexAddress)
	a.jump(cpu.JMP, "storeHead")

	a.label("moveUp")
	a.emit(cpu.LDA, headYAddress)
	a.jump(cpu.JZ, "wrapUp")
	a.emit(cpu.SUB, 1)
	a.emit(cpu.STA, headYAddress)
	a.emit(cpu.LDA, headIndexAddress)
	a.emit(cpu.SUB, io.FramebufferWidth)
	a.emit(cpu.STA, headIndexAddress)
	a.jump(cpu.JMP, "storeHead")
	a.label("wrapUp")
	a.set(headYAddress, io.FramebufferHeight-1)
	a.emit(cpu.LDA, headIndexAddress)
	a.emit(cpu.ADD, (io.FramebufferHeight-1)*io.FramebufferWidth)
	a.emit(cpu.STA, headIndexAddress)

	a.label("storeHead")
	a.emit(cpu.LDA, headPosAddress)
	a.emit(cpu.ADD, bodyBase)
	a.emit(cpu.TAX, 0)
	a.emit(cpu.LDA, headIndexAddress)
	a.emit(cpu.STAIndirect, 0)
	a.drawStoredIndex(headIndexAddress, colorHead)

	a.emit(cpu.LDA, headPosAddress)
	a.emit(cpu.ADD, 1)
	a.emit(cpu.STA, headPosAddress)
	a.emit(cpu.SUB, snakeLength)
	a.jump(cpu.JZ, "resetHeadPos")
	a.jump(cpu.JMP, "advanceTailPos")
	a.label("resetHeadPos")
	a.set(headPosAddress, 0)

	a.label("advanceTailPos")
	a.emit(cpu.LDA, tailPosAddress)
	a.emit(cpu.ADD, 1)
	a.emit(cpu.STA, tailPosAddress)
	a.emit(cpu.SUB, snakeLength)
	a.jump(cpu.JZ, "resetTailPos")
	a.jump(cpu.JMP, "checkFoodState")
	a.label("resetTailPos")
	a.set(tailPosAddress, 0)

	a.label("checkFoodState")
	a.emit(cpu.LDA, foodStateAddress)
	a.jump(cpu.JZ, "checkFood0")
	a.emit(cpu.SUB, 1)
	a.jump(cpu.JZ, "checkFood1")
	a.jump(cpu.JMP, "checkFood2")

	a.label("checkFood0")
	a.emit(cpu.LDA, headIndexAddress)
	a.emit(cpu.SUB, 200)
	a.jump(cpu.JZ, "eatFood0")
	a.jump(cpu.JMP, "present")
	a.label("eatFood0")
	a.set(foodStateAddress, 1)
	a.drawIndex(400, colorFood)
	a.jump(cpu.JMP, "present")

	a.label("checkFood1")
	a.emit(cpu.LDA, headIndexAddress)
	a.emit(cpu.SUB, 400)
	a.jump(cpu.JZ, "eatFood1")
	a.jump(cpu.JMP, "present")
	a.label("eatFood1")
	a.set(foodStateAddress, 2)
	a.drawIndex(600, colorFood)
	a.jump(cpu.JMP, "present")

	a.label("checkFood2")
	a.emit(cpu.LDA, headIndexAddress)
	a.emit(cpu.SUB, 600)
	a.jump(cpu.JZ, "eatFood2")
	a.jump(cpu.JMP, "present")
	a.label("eatFood2")
	a.set(foodStateAddress, 0)
	a.drawIndex(200, colorFood)

	a.label("present")
	a.emit(cpu.LDI, 0)
	a.emit(cpu.OUT, io.VideoPresentAddress)
	a.set(delayAddress, moveDelayTicks)
	a.label("delay")
	a.emit(cpu.LDA, delayAddress)
	a.emit(cpu.SUB, 1)
	a.emit(cpu.STA, delayAddress)
	a.jump(cpu.JNZ, "delay")
	a.jump(cpu.JMP, "loop")

	return a.finish()
}
