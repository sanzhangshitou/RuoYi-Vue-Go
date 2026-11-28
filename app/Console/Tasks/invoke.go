// Package tasks invokeTarget 调用目标解析与执行（对应 Java 版 JobInvokeUtil、ScheduleUtils.whiteList）。
package tasks

import (
	"errors"
	"strconv"
	"strings"
)

// ErrInvalidInvokeTarget 目标不在任务注册表内（Go 等价语义：
// Java 通过 Spring 容器与白名单包校验，Go 以注册表为准）
var ErrInvalidInvokeTarget = errors.New("运行目标字符串不合法")

// InvokeTarget 执行调用目标（对应 JobInvokeUtil.invokeMethod）。
// 格式："ryTask.ryNoParams"、"ryTask.ryParams('ry')"、"ryTask.ryMultipleParams('ry', true, 2000L, 316.50D, 100)"。
func InvokeTarget(invokeTarget string) error {
	key, args, err := parseInvokeTarget(invokeTarget)
	if err != nil {
		return err
	}
	fn, ok := registry[key]
	if !ok {
		return ErrInvalidInvokeTarget
	}
	return fn(args...)
}

// WhiteList 目标字符串白名单校验（对应 ScheduleUtils.whiteList）。
// Java：取 "(" 前的部分，点多于 1 个按完整类名做包名前缀白名单检查（JOB_WHITELIST_STR），
// 否则按 Spring Bean 的包名检查（且排除 JOB_ERROR_STR）；Go 等价：仅允许注册表内的 "bean.method"，
// 完整类名形式（点多于 1 个，Java 通过反射 new 实例执行）在 Go 中不支持，一律视为不在白名单内。
func WhiteList(invokeTarget string) bool {
	packageName := substringBefore(invokeTarget, "(")
	if strings.Count(packageName, ".") > 1 {
		return false
	}
	key, _, err := parseInvokeTarget(invokeTarget)
	if err != nil {
		return false
	}
	_, ok := registry[key]
	return ok
}

// parseInvokeTarget 解析出注册表键与参数列表（对应 JobInvokeUtil.getBeanName/getMethodName/getMethodParams）
func parseInvokeTarget(invokeTarget string) (string, []any, error) {
	beforeParen := substringBefore(invokeTarget, "(")
	idx := strings.LastIndex(beforeParen, ".")
	if idx <= 0 || idx == len(beforeParen)-1 {
		return "", nil, ErrInvalidInvokeTarget
	}
	beanName := beforeParen[:idx]
	methodName := beforeParen[idx+1:]
	key := beanName + "." + methodName

	args, err := parseMethodParams(invokeTarget)
	if err != nil {
		return "", nil, err
	}
	return key, args, nil
}

// parseMethodParams 解析调用目标括号内的参数（对应 JobInvokeUtil.getMethodParams）：
// 以'或"开头为字符串；true/false 为布尔；以L结尾为长整型；以D结尾为浮点型；其他归类为整形。
func parseMethodParams(invokeTarget string) ([]any, error) {
	body := substringBetweenLast(invokeTarget)
	if strings.TrimSpace(body) == "" {
		return nil, nil
	}
	var args []any
	for _, part := range splitParams(body) {
		arg, err := parseOneParam(part)
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
	}
	return args, nil
}

// splitParams 按引号外逗号分割参数（对应 Java 正则 ",(?=([^\"']*[\"'][^\"']*[\"'])*[^\"']*$)"）
func splitParams(body string) []string {
	var parts []string
	var sb strings.Builder
	var quote byte
	for i := 0; i < len(body); i++ {
		c := body[i]
		if quote != 0 {
			sb.WriteByte(c)
			if c == quote {
				quote = 0
			}
		} else if c == '\'' || c == '"' {
			quote = c
			sb.WriteByte(c)
		} else if c == ',' {
			parts = append(parts, sb.String())
			sb.Reset()
		} else {
			sb.WriteByte(c)
		}
	}
	parts = append(parts, sb.String())
	return parts
}

// parseOneParam 单个参数类型归类（对应 JobInvokeUtil.getMethodParams 循环）
func parseOneParam(str string) (any, error) {
	str = strings.TrimSpace(str)
	// String 字符串类型，以 ' 或 " 开头
	if strings.HasPrefix(str, "'") || strings.HasPrefix(str, "\"") {
		if len(str) < 2 {
			return nil, errors.New("调用目标字符串参数不合法")
		}
		return str[1 : len(str)-1], nil
	}
	// boolean 布尔类型，等于 true 或者 false
	switch strings.ToLower(str) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	// long 长整型，以 L 结尾
	if strings.HasSuffix(str, "L") {
		v, err := strconv.ParseInt(str[:len(str)-1], 10, 64)
		if err != nil {
			return nil, errors.New("调用目标字符串参数不合法")
		}
		return v, nil
	}
	// double 浮点类型，以 D 结尾
	if strings.HasSuffix(str, "D") {
		v, err := strconv.ParseFloat(str[:len(str)-1], 64)
		if err != nil {
			return nil, errors.New("调用目标字符串参数不合法")
		}
		return v, nil
	}
	// 其他类型归类为整形
	v, err := strconv.Atoi(str)
	if err != nil {
		return nil, errors.New("调用目标字符串参数不合法")
	}
	return v, nil
}

// substringBefore 对应 StringUtils.substringBefore：不含分隔符时返回原串
func substringBefore(s, sep string) string {
	if i := strings.Index(s, sep); i >= 0 {
		return s[:i]
	}
	return s
}

// substringBetweenLast 对应 StringUtils.substringBetweenLast：
// 取最后一个 "(" 与其后最后一个 ")" 之间的内容
func substringBetweenLast(s string) string {
	open := strings.LastIndex(s, "(")
	if open < 0 {
		return ""
	}
	rest := s[open+1:]
	if close := strings.LastIndex(rest, ")"); close >= 0 {
		return rest[:close]
	}
	return rest
}
