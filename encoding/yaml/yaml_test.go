package yaml

import (
	"strconv"
	"strings"
	"testing"
)

// textRange 实现了encoding.TextUnmarshaler, 用于校验default标签按文本解析
type textRange struct {
	values []int
}

func (this *textRange) UnmarshalText(text []byte) error {
	for _, v := range strings.Split(strings.TrimSpace(string(text)), ",") {
		number, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return err
		}
		this.values = append(this.values, number)
	}
	return nil
}

func (this textRange) Size() int {
	return len(this.values)
}

type inner struct {
	Periods int `yaml:"periods" default:"89"`
}

type rule struct {
	Score  float64  `yaml:"score" default:"80"`
	Ignore []string `yaml:"ignore_codes" default:"[\"sh68\",\"bj\"]"`
}

type item struct {
	ID      int       `yaml:"id"`
	Total   int       `yaml:"total" default:"3"`
	Session textRange `yaml:"time" default:"0930,1456"`
	Rules   rule      `yaml:"rules"`
}

type job struct {
	Enable  bool   `yaml:"enable" default:"true"`
	Trigger string `yaml:"trigger" default:"@every 1s"`
}

type conf struct {
	TopN    int            `yaml:"top_n" default:"3"`
	Change  float64        `yaml:"change_rate" default:"0.01"`
	Items   []item         `yaml:"items"`
	Crontab map[string]job `yaml:"crontab"`
	Inner   inner          `yaml:"inner"`
}

// TestUnmarshal 校验yaml中default标签的用法
func TestUnmarshal(t *testing.T) {
	text := `
top_n: 5
change_rate: 0
items:
  - id: 1
    total: 0
  - id: 117
crontab:
  realtime_kline:
    enable: false
  sell_117:
    trigger: '@every 1s'
`
	var v conf
	if err := Unmarshal([]byte(text), &v); err != nil {
		t.Fatal(err)
	}
	// yaml中显式配置的值, 以yaml为准
	if v.TopN != 5 {
		t.Errorf("top_n, 期望5, 实际%d", v.TopN)
	}
	// yaml中显式配置的零值, 不被default标签覆盖
	if v.Change != 0 {
		t.Errorf("change_rate, 期望0, 实际%f", v.Change)
	}
	if v.Items[0].Total != 0 {
		t.Errorf("items[0].total, 期望0, 实际%d", v.Items[0].Total)
	}
	// 没有出现的字段, 取default标签的值
	if v.Items[1].Total != 3 {
		t.Errorf("items[1].total, 期望3, 实际%d", v.Items[1].Total)
	}
	// 嵌套结构, 逐层取default标签的值
	if v.Inner.Periods != 89 {
		t.Errorf("inner.periods, 期望89, 实际%d", v.Inner.Periods)
	}
	if v.Items[1].Rules.Score != 80 {
		t.Errorf("items[1].rules.score, 期望80, 实际%f", v.Items[1].Rules.Score)
	}
	// 实现了encoding.TextUnmarshaler的类型, default标签按文本解析
	if v.Items[1].Session.Size() != 2 {
		t.Errorf("items[1].time, 期望2项, 实际%d", v.Items[1].Session.Size())
	}
	// json格式的default标签
	if len(v.Items[1].Rules.Ignore) != 2 {
		t.Errorf("items[1].rules.ignore_codes, 期望2项, 实际%d", len(v.Items[1].Rules.Ignore))
	}
	// map的值, 显式配置的false不被覆盖, 没有配置的字段取default标签的值
	if v.Crontab["realtime_kline"].Enable {
		t.Errorf("crontab.realtime_kline.enable, 期望false")
	}
	if !v.Crontab["sell_117"].Enable {
		t.Errorf("crontab.sell_117.enable, 期望true")
	}
	if v.Crontab["sell_117"].Trigger != "@every 1s" {
		t.Errorf("crontab.sell_117.trigger, 期望@every 1s, 实际%s", v.Crontab["sell_117"].Trigger)
	}
}
