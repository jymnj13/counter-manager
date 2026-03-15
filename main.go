package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Counter 计数器结构体
type Counter struct {
	value int
}

// Increment 增加计数
func (c *Counter) Increment() {
	c.value++
}

// Decrement 减少计数（取消）
func (c *Counter) Decrement() {
	c.value--
}

// Reset 清零
func (c *Counter) Reset() {
	c.value = 0
}

// Value 获取当前值
func (c *Counter) Value() int {
	return c.value
}

// ─── ANSI 颜色常量 ───────────────────────────────────────────────────────────

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
	colorBold   = "\033[1m"
	bgBlue      = "\033[44m"
)

// printHeader 打印标题栏
func printHeader() {
	fmt.Println()
	fmt.Println(colorCyan + colorBold + "╔══════════════════════════════════════════════╗" + colorReset)
	fmt.Println(colorCyan + colorBold + "║          计 数 器 管 理 系 统                ║" + colorReset)
	fmt.Println(colorCyan + colorBold + "╚══════════════════════════════════════════════╝" + colorReset)
	fmt.Println()
}

// printStatus 打印当前计数状态
func printStatus(c *Counter) {
	val := c.Value()
	color := colorGreen
	if val < 0 {
		color = colorRed
	} else if val == 0 {
		color = colorCyan
	}
	fmt.Println(colorBlue + "┌─────────────────────────────────────────────┐" + colorReset)
	fmt.Printf(colorBlue+"│"+colorReset+" 当前计数:  "+color+colorBold+"%8d"+colorReset+"                         "+colorBlue+"│"+colorReset+"\n", val)
	fmt.Println(colorBlue + "└─────────────────────────────────────────────┘" + colorReset)
	fmt.Println()
}

// printMenu 打印操作菜单
func printMenu() {
	fmt.Println(colorYellow + colorBold + "  操 作 菜 单" + colorReset)
	fmt.Println(colorYellow + "  ─────────────────────────────────────────────" + colorReset)
	fmt.Println(colorGreen  + "  [1] ➕ 增 加  " + colorReset + "─ 计数 +1")
	fmt.Println(colorRed    + "  [2] ➖ 取 消  " + colorReset + "─ 计数 -1")
	fmt.Println(colorCyan   + "  [3] 🔄 清 零  " + colorReset + "─ 计数归零")
	fmt.Println(colorWhite  + "  [0] ✖  退 出  " + colorReset + "─ 退出程序")
	fmt.Println(colorYellow + "  ─────────────────────────────────────────────" + colorReset)
	fmt.Println()
}

// clearScreen 清屏
func clearScreen() {
	fmt.Print("\033[2J\033[H")
}

func main() {
	counter := &Counter{}
	reader := bufio.NewReader(os.Stdin)
	lastMsg := ""
	lastMsgColor := colorGreen

	for {
		clearScreen()
		printHeader()
		printStatus(counter)
		printMenu()

		// 显示上次操作的消息提示
		if lastMsg != "" {
			fmt.Println(lastMsgColor + "  ✔  " + lastMsg + colorReset)
			fmt.Println()
		}

		fmt.Print(colorBold + "  请输入操作编号: " + colorReset)
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "读取输入失败:", err)
			os.Exit(1)
		}

		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			counter.Increment()
			lastMsg = fmt.Sprintf("计数已增加，当前值: %d", counter.Value())
			lastMsgColor = colorGreen
		case "2":
			counter.Decrement()
			lastMsg = fmt.Sprintf("计数已减少（取消），当前值: %d", counter.Value())
			lastMsgColor = colorYellow
		case "3":
			counter.Reset()
			lastMsg = "计数已清零"
			lastMsgColor = colorCyan
		case "0", "q", "Q":
			clearScreen()
			fmt.Println(colorCyan + colorBold + "\n  感谢使用计数器管理系统，再见！" + colorReset)
			fmt.Printf(colorWhite+"  最终计数: %d\n\n"+colorReset, counter.Value())
			os.Exit(0)
		default:
			lastMsg = fmt.Sprintf("无效输入 \"%s\"，请输入 0-3 之间的数字", choice)
			lastMsgColor = colorRed
		}
	}
}
