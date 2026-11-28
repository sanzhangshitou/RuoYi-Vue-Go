package console

import (
	"testing"
	"time"
)

func TestParseCron(t *testing.T) {
	cases := []struct {
		expr  string
		valid bool
	}{
		{"0/10 * * * * ?", true},
		{"0/15 * * * * ?", true},
		{"0 0/5 * * * ?", true},
		{"0 0 0 1 1 ?", true},
		{"0 0 0 L * ?", true},
		{"0 0 0 ? * MON-FRI", true},
		{"0 0 0 ? * 6L", true},
		{"0 0 0 ? * L", true},
		{"0 0 0 1 1 ? 2026", true},
		{"0 0 0 1 1 ? 2020", true}, // 合法但已过期
		{"0 0 0 * JAN-DEC ?", true},
		{"0/10 * * * * ?", true},
		{"*/5 * * * * ?", true},
		{"0/10 * * * * *", false}, // Quartz 语义：日与周必须有一个为 ?
		{"0 0 12 ? * 1,3,5", true},
		{"0 0 0 1W * ?", false}, // W 暂不支持
		{"0 0 0 ? * 1#2", false},
		{"abc", false},
		{"* * * *", false},
		{"0 0 0 1 1 * *", false}, // 8 字段
		{"0 0 0 1 1 2", false},   // dom 与 dow 同时指定
	}
	for _, c := range cases {
		_, err := ParseCron(c.expr)
		if (err == nil) != c.valid {
			t.Errorf("ParseCron(%q) valid=%v, err=%v", c.expr, c.valid, err)
		}
	}
}

func TestNext(t *testing.T) {
	// 固定时区基准：2026-11-28 15:00:00（周六）
	base := time.Date(2026, 11, 28, 15, 0, 0, 0, time.Local)

	cases := []struct {
		expr   string
		expect time.Time
		ok     bool
	}{
		{"0/10 * * * * ?", base.Add(10 * time.Second), true},
		{"0 0/5 * * * ?", base.Add(5 * time.Minute), true},
		{"0 0 0 1 1 ?", time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local), true},
		{"0 0 0 L * ?", time.Date(2026, 11, 30, 0, 0, 0, 0, time.Local), true},
		// 周一：Quartz 2 = MON
		{"0 0 8 ? * 2", time.Date(2026, 11, 30, 8, 0, 0, 0, time.Local), true},
		// 当月最后一个周六（2026-11 最后一个周六是 28 号本身，从 15:00 起下一次是 12 月 26 日）
		{"0 0 0 ? * 7L", time.Date(2026, 12, 26, 0, 0, 0, 0, time.Local), true},
		// 工作日（周一）
		{"0 0 9 ? * MON-FRI", time.Date(2026, 11, 30, 9, 0, 0, 0, time.Local), true},
		// 已过期年份不再触发
		{"0 0 0 1 1 ? 2020", time.Time{}, false},
	}
	for _, c := range cases {
		cs, err := ParseCron(c.expr)
		if err != nil {
			t.Fatalf("parse %q: %v", c.expr, err)
		}
		got, ok := cs.Next(base)
		if ok != c.ok || (ok && !got.Equal(c.expect)) {
			t.Errorf("Next(%q) base=%s got=%s ok=%v, expect=%s ok=%v",
				c.expr, base.Format(time.DateTime), got.Format(time.DateTime), ok,
				c.expect.Format(time.DateTime), c.ok)
		}
	}

	// 连续触发验证：0/10 从 10s 开始依次 10s 递增
	cs, _ := ParseCron("0/10 * * * * ?")
	cur := base
	for i := 0; i < 5; i++ {
		next, ok := cs.Next(cur)
		if !ok {
			t.Fatal("expect next")
		}
		cur = next
	}
	if cur.Sub(base) != 50*time.Second {
		t.Errorf("5 次迭代后应为 base+50s，实际 %s", cur.Format(time.DateTime))
	}
}
