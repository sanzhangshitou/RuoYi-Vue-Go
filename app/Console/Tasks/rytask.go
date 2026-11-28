// Package tasks 定时任务注册表与执行（对应 Java 版 com.ruoyi.quartz.task 包）。
// Go 无反射调用 Spring Bean 的机制，任务以注册表（白名单）方式暴露：
// 仅注册表内的 "bean.method" 可被 invokeTarget 调用。
package tasks

import (
	"fmt"
)

// TaskFunc 任务执行函数（对应 Job Bean 的方法；参数为 invokeTarget 括号内解析出的值列表，
// 类型为 string/bool/int64/float64/int，对应 JobInvokeUtil.getMethodParams 的类型归类）
type TaskFunc func(args ...any) error

// registry 任务注册表：key 为 "bean.method"（对应 Spring 容器中 bean 名 + 方法名）。
// 仅允许调用注册表内的目标（对应 ScheduleUtils.whiteList 白名单校验）。
var registry = map[string]TaskFunc{
	"ryTask.ryNoParams":       RyNoParams,
	"ryTask.ryParams":         RyParams,
	"ryTask.ryMultipleParams": RyMultipleParams,
}

// RyNoParams 执行无参方法（对应 RyTask.ryNoParams）
func RyNoParams(args ...any) error {
	if len(args) != 0 {
		return fmt.Errorf("ryNoParams 方法参数数量不匹配")
	}
	fmt.Println("执行无参方法")
	return nil
}

// RyParams 执行有参方法（对应 RyTask.ryParams）
func RyParams(args ...any) error {
	if len(args) != 1 {
		return fmt.Errorf("ryParams 方法参数数量不匹配")
	}
	s, ok := args[0].(string)
	if !ok {
		return fmt.Errorf("ryParams 方法参数类型不匹配")
	}
	fmt.Println("执行有参方法：" + s)
	return nil
}

// RyMultipleParams 执行多参方法（对应 RyTask.ryMultipleParams）
// 参数依次为：字符串类型、布尔类型、长整型、浮点型、整形
func RyMultipleParams(args ...any) error {
	if len(args) != 5 {
		return fmt.Errorf("ryMultipleParams 方法参数数量不匹配")
	}
	s, b := args[0], args[1]
	l, d, i := args[2], args[3], args[4]
	fmt.Printf("执行多参方法： 字符串类型%v，布尔类型%v，长整型%v，浮点型%v，整形%v\n", s, b, l, d, i)
	return nil
}
