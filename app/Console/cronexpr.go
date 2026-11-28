// Package console 定时任务调度（对应 Java 版 ruoyi-quartz 模块：Scheduler、
// ScheduleUtils、CronUtils、AbstractQuartzJob、RyTask 的 Go 等价实现）。
//
// 说明：本仓库未引入 robfig/cron/v3 依赖（go.mod 受管制不可修改），此处按
// org.quartz.CronExpression 语义自研 Quartz 风格 cron 解析器：
// 支持 6/7 字段（秒 分 时 日 月 周 [年]）、*、?、数字、范围、步进、列表、
// 月/周英文缩写、日字段 L（月末）、周字段 L/nL（月末周/最后一个周n）；
// W（最近工作日）与 #（第n个周x）暂不支持（解析时视为不合法）。
package console

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Quartz 名称缩写（大小写不敏感，对应 org.quartz.CronExpression 支持的月份/星期缩写）
var (
	monthNames = map[string]int{
		"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6,
		"jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
	}
	weekNames = map[string]int{
		"sun": 1, "mon": 2, "tue": 3, "wed": 4, "thu": 5, "fri": 6, "sat": 7,
	}
)

// Quartz 年份范围
const (
	minYear = 1970
	maxYear = 2299
)

// cronSchedule 解析后的调度计划（对应 org.quartz.CronExpression）
type cronSchedule struct {
	second, minute, hour uint64 // 位图：第 i 位为 1 表示值 i 命中
	dom, month, dow      uint64
	domSpecified         bool         // 日字段是否明确指定（非 * 与 ?）
	dowSpecified         bool         // 周字段是否明确指定（非 * 与 ?）
	lastDayOfMonth       bool         // 日字段 L：每月最后一天
	lastDaysOfWeek       map[int]bool // 周字段 nL：每月最后一个周 n
	years                map[int]bool // 年字段命中集合（nil 表示不限制年份）
	expr                 string
}

// ParseCron 解析 Quartz cron 表达式（对应 new CronExpression(expr)）
func ParseCron(expr string) (*cronSchedule, error) {
	fields := strings.Fields(strings.TrimSpace(expr))
	if len(fields) < 6 || len(fields) > 7 {
		return nil, fmt.Errorf("cron 表达式字段数量不合法: %q", expr)
	}
	cs := &cronSchedule{expr: expr, lastDaysOfWeek: map[int]bool{}}

	sec, err := parseCronField(fields[0], 0, 59, nil, false, false)
	if err != nil {
		return nil, err
	}
	cs.second = sec.bits

	min, err := parseCronField(fields[1], 0, 59, nil, false, false)
	if err != nil {
		return nil, err
	}
	cs.minute = min.bits

	hour, err := parseCronField(fields[2], 0, 23, nil, false, false)
	if err != nil {
		return nil, err
	}
	cs.hour = hour.bits

	dom, err := parseCronField(fields[3], 1, 31, nil, true, false)
	if err != nil {
		return nil, err
	}
	cs.dom = dom.bits
	cs.domSpecified = dom.specified
	for _, sp := range dom.specials {
		if sp != "L" {
			return nil, fmt.Errorf("cron 日字段 %q 不合法", sp)
		}
		cs.lastDayOfMonth = true
	}

	month, err := parseCronField(fields[4], 1, 12, monthNames, false, false)
	if err != nil {
		return nil, err
	}
	cs.month = month.bits

	dow, err := parseCronField(fields[5], 1, 7, weekNames, true, true)
	if err != nil {
		return nil, err
	}
	cs.dow = dow.bits
	cs.dowSpecified = dow.specified
	for _, sp := range dow.specials {
		if sp == "L" {
			// Quartz：周字段 L 表示周六（7）
			cs.dow |= 1 << 7
			continue
		}
		// nL：每月最后一个周 n
		n := int(sp[0] - '0')
		if n < 1 || n > 7 {
			return nil, fmt.Errorf("cron 周字段 %q 不合法", sp)
		}
		cs.lastDaysOfWeek[n] = true
	}

	// Quartz 校验：日字段与周字段必须有一个为 "?"（不允许同时指定非 ? 值）
	if fields[3] != "?" && fields[5] != "?" {
		return nil, fmt.Errorf("cron 表达式不允许同时指定日与周: %q", expr)
	}

	if len(fields) == 7 {
		years, err := parseYearField(fields[6])
		if err != nil {
			return nil, err
		}
		cs.years = years
	}
	return cs, nil
}

// CronIsValid 校验 cron 表达式是否有效（对应 CronUtils.isValid）
func CronIsValid(expr string) bool {
	_, err := ParseCron(expr)
	return err == nil
}

// CronNextTime 返回下一个执行时间（对应 CronUtils.getNextExecution）
// 表达式无效时返回错误（对应 Java 抛出的 IllegalArgumentException）
func CronNextTime(expr string) (time.Time, error) {
	cs, err := ParseCron(expr)
	if err != nil {
		return time.Time{}, err
	}
	next, ok := cs.Next(time.Now())
	if !ok {
		return time.Time{}, fmt.Errorf("cron 表达式 %q 在未来没有可执行时间", expr)
	}
	return next, nil
}

// cronField 单字段解析结果
type cronField struct {
	bits      uint64
	specified bool
	specials  []string // L / nL 特殊项
}

// parseCronField 解析单个字段：允许逗号列表（对应 org.quartz.CronExpression.buildExpression）
func parseCronField(field string, min, max int, names map[string]int, allowQuestion, isDow bool) (*cronField, error) {
	result := &cronField{}
	for _, item := range strings.Split(field, ",") {
		if item == "" {
			return nil, fmt.Errorf("cron 字段 %q 存在空项", field)
		}
		if item == "*" {
			continue // 未指定（占位）
		}
		if item == "?" {
			if !allowQuestion {
				return nil, fmt.Errorf("cron 字段 %q 不允许使用 '?'", field)
			}
			continue
		}
		// L / nL 特殊项（仅日字段 L、周字段 L 与 nL）
		if item == "L" || (isDow && len(item) == 2 && item[1] == 'L' && item[0] >= '1' && item[0] <= '7') {
			result.specials = append(result.specials, item)
			result.specified = true
			continue
		}
		result.specified = true
		bits, err := parseCronItem(item, min, max, names)
		if err != nil {
			return nil, err
		}
		result.bits |= bits
	}
	if !result.specified && len(result.specials) == 0 {
		// * 或 ?：整段命中
		for v := min; v <= max; v++ {
			result.bits |= 1 << uint(v)
		}
	}
	return result, nil
}

// parseCronItem 解析单个字段项：数字、名称缩写、范围 a-b、步进 a/b（Quartz 语义 a 至字段最大值）
func parseCronItem(item string, min, max int, names map[string]int) (uint64, error) {
	// 步进
	if i := strings.IndexByte(item, '/'); i >= 0 {
		base, stepStr := item[:i], item[i+1:]
		step, err := strconv.Atoi(stepStr)
		if err != nil || step <= 0 {
			return 0, fmt.Errorf("cron 步进 %q 不合法", item)
		}
		start, end := min, max
		if base != "*" {
			if j := strings.IndexByte(base, '-'); j >= 0 {
				s, err := parseCronValue(base[:j], min, max, names)
				if err != nil {
					return 0, err
				}
				e, err := parseCronValue(base[j+1:], min, max, names)
				if err != nil {
					return 0, err
				}
				start, end = s, e
			} else {
				v, err := parseCronValue(base, min, max, names)
				if err != nil {
					return 0, err
				}
				// Quartz：a/b 即从 a 开始至字段最大值，步长 b
				start, end = v, max
			}
		}
		if start > end {
			return 0, fmt.Errorf("cron 范围 %q 不合法", item)
		}
		var bits uint64
		for v := start; v <= end; v += step {
			bits |= 1 << uint(v)
		}
		return bits, nil
	}
	// 范围 a-b
	if j := strings.IndexByte(item, '-'); j >= 0 {
		s, err := parseCronValue(item[:j], min, max, names)
		if err != nil {
			return 0, err
		}
		e, err := parseCronValue(item[j+1:], min, max, names)
		if err != nil {
			return 0, err
		}
		if s > e {
			return 0, fmt.Errorf("cron 范围 %q 不合法", item)
		}
		var bits uint64
		for v := s; v <= e; v++ {
			bits |= 1 << uint(v)
		}
		return bits, nil
	}
	// 单值
	v, err := parseCronValue(item, min, max, names)
	if err != nil {
		return 0, err
	}
	return 1 << uint(v), nil
}

// parseCronValue 解析单个值：数字或英文缩写名称
func parseCronValue(s string, min, max int, names map[string]int) (int, error) {
	if v, err := strconv.Atoi(s); err == nil {
		if v < min || v > max {
			return 0, fmt.Errorf("cron 值 %q 超出范围 [%d,%d]", s, min, max)
		}
		return v, nil
	}
	if names != nil {
		if v, ok := names[strings.ToLower(s)]; ok {
			return v, nil
		}
	}
	return 0, fmt.Errorf("cron 值 %q 不合法", s)
}

// parseYearField 解析年字段（第 7 字段，可省略）：支持 *、数字、范围、步进、列表
func parseYearField(field string) (map[int]bool, error) {
	if field == "*" || field == "?" || field == "" {
		return nil, nil
	}
	years := map[int]bool{}
	for _, item := range strings.Split(field, ",") {
		if item == "" {
			return nil, fmt.Errorf("cron 年字段 %q 存在空项", field)
		}
		if i := strings.IndexByte(item, '/'); i >= 0 {
			base, stepStr := item[:i], item[i+1:]
			step, err := strconv.Atoi(stepStr)
			if err != nil || step <= 0 {
				return nil, fmt.Errorf("cron 年字段步进 %q 不合法", item)
			}
			start, end := minYear, maxYear
			if base != "*" {
				if j := strings.IndexByte(base, '-'); j >= 0 {
					s, err := strconv.Atoi(base[:j])
					if err != nil {
						return nil, fmt.Errorf("cron 年字段 %q 不合法", item)
					}
					e, err := strconv.Atoi(base[j+1:])
					if err != nil {
						return nil, fmt.Errorf("cron 年字段 %q 不合法", item)
					}
					start, end = s, e
				} else {
					s, err := strconv.Atoi(base)
					if err != nil {
						return nil, fmt.Errorf("cron 年字段 %q 不合法", item)
					}
					start, end = s, maxYear
				}
			}
			for v := start; v <= end; v += step {
				years[v] = true
			}
			continue
		}
		if j := strings.IndexByte(item, '-'); j >= 0 {
			s, err := strconv.Atoi(item[:j])
			if err != nil {
				return nil, fmt.Errorf("cron 年字段 %q 不合法", item)
			}
			e, err := strconv.Atoi(item[j+1:])
			if err != nil {
				return nil, fmt.Errorf("cron 年字段 %q 不合法", item)
			}
			for v := s; v <= e; v++ {
				years[v] = true
			}
			continue
		}
		v, err := strconv.Atoi(item)
		if err != nil {
			return nil, fmt.Errorf("cron 年字段 %q 不合法", item)
		}
		years[v] = true
	}
	return years, nil
}

// Next 计算给定时间之后的下一次执行时间（对应 org.quartz.CronExpression.getNextValidTimeAfter）。
// ok 为 false 表示表达式在未来没有执行时间（如指定年份已过期，对应 Java 返回 null）。
func (cs *cronSchedule) Next(after time.Time) (time.Time, bool) {
	// 与 Quartz 一致按系统本地时区计算，从下一秒开始逐级推进
	t := after.Truncate(time.Second).Add(time.Second)
	limit := t.AddDate(5, 0, 0) // 搜索上限，避免无效表达式死循环（Quartz 同样限定最大年份）
	for t.Before(limit) {
		if cs.years != nil && !cs.years[t.Year()] {
			t = time.Date(t.Year()+1, 1, 1, 0, 0, 0, 0, t.Location())
			continue
		}
		if cs.month&(1<<uint(t.Month())) == 0 {
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
			continue
		}
		if !cs.dayMatches(t) {
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
			continue
		}
		if cs.hour&(1<<uint(t.Hour())) == 0 {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, t.Location())
			continue
		}
		if cs.minute&(1<<uint(t.Minute())) == 0 {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute()+1, 0, 0, t.Location())
			continue
		}
		if cs.second&(1<<uint(t.Second())) == 0 {
			t = t.Add(time.Second)
			continue
		}
		return t, true
	}
	return time.Time{}, false
}

// dayMatches 日匹配（Quartz 日/周联合语义：两者都指定时取并集，否则取交集）
func (cs *cronSchedule) dayMatches(t time.Time) bool {
	domMatch := cs.dom&(1<<uint(t.Day())) != 0
	if cs.lastDayOfMonth && t.Day() == lastDayOfMonth(t.Year(), t.Month()) {
		domMatch = true
	}
	// Go: Sunday=0..Saturday=6；Quartz: SUN=1..SAT=7
	quartzDow := int(t.Weekday()) + 1
	dowMatch := cs.dow&(1<<uint(quartzDow)) != 0
	if cs.lastDaysOfWeek[quartzDow] && t.Day()+7 > lastDayOfMonth(t.Year(), t.Month()) {
		// nL：该月最后一个周 n（本月最后 7 天内命中）
		dowMatch = true
	}
	if cs.domSpecified && cs.dowSpecified {
		return domMatch || dowMatch
	}
	return domMatch && dowMatch
}

// lastDayOfMonth 当月最后一天
func lastDayOfMonth(year int, month time.Month) int {
	// 下月第 0 天即当月最后一天
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local).Day()
}
