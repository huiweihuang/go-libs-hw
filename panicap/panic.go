package panicap

import (
	"net"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
)

// 判断错误是否是连接已关闭错误
func IsBrokenPipeError(err interface{}) bool {
	if err == nil {
		return false
	}
	var brokenPipe bool
	if ne, ok := err.(*net.OpError); ok {
		if se, ok := ne.Err.(*os.SyscallError); ok {
			if strings.Contains(strings.ToLower(se.Error()), "broken pipe") || strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
				brokenPipe = true
			}
		}
	}
	return brokenPipe
}

/**
 * StackMessage 获取调用堆栈信息，堆栈信息中不包含该函数的信息；stackSkipCount指定移除的调用帧数
*/
func StackMessage(stackSkipCount uint) string {
	stacks := debug.Stack()
	pc, file, _, ok := runtime.Caller(0)
	if !ok && stackSkipCount <= 0 {
		return string(stacks)
	}

	var removeTo int = -1
	lines := strings.Split(string(stacks), "\n")
	if ok {
		// 查找该函数栈信息
		ff := runtime.FuncForPC(pc)
		currentFuncName := ff.Name()

		isMatchedFunc := false
		for i, l := range lines {
			l = strings.TrimSpace(l)
			if isMatchedFunc {
				if strings.HasPrefix(l, file) {
					removeTo = i
					break
				}
			} else if strings.HasPrefix(l, currentFuncName) {
				isMatchedFunc = true
			}
		}
	} else {
		removeTo = 0
	}
	if removeTo >= 0 {
		fIndex := removeTo + 1 + int(stackSkipCount) * 2
		lSize := len(lines)
		if fIndex > lSize {
			return ""
		}
		return strings.Join(lines[fIndex:], "\n")
	}
	return string(stacks)
}
