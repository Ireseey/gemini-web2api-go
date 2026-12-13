package app

import "testing"

func TestApplyNoHangSlots(t *testing.T) {
	cases := []struct {
		mode                      int
		signedIn, paid, workspace bool
		tw                        int
		want49                    interface{}
		want91, want98            interface{}
	}{
		{1, true, true, false, thinkingNormal, 40, nil, nil},   // 付费号 Hydrogen
		{6, true, true, false, thinkingNormal, 40, nil, nil},   // 付费号 mode 6（Auto）
		{1, true, true, false, 2, nil, nil, nil},               // 付费号 Hydrogen High 不补，保住 High
		{1, true, false, false, thinkingNormal, nil, nil, nil}, // 免费号不补
		{6, true, false, false, thinkingNormal, nil, nil, nil},
		{1, false, false, false, thinkingNormal, nil, nil, nil}, // 匿名不补（带 40 会回空响应）
		{3, true, false, false, thinkingNormal, 40, nil, nil},   // 个人付费 Neon 补 40
		{3, true, false, false, 2, 40, nil, nil},                // 个人付费 Neon 思考档照补 40
		{3, false, false, false, thinkingNormal, nil, nil, nil},
		{8, false, false, false, thinkingNormal, 40, 1, 1}, // 个人付费 mode 8 照旧全套

		// Workspace 账号：绝不发 inner[49]=40（否则报 1061），mode 3/8 发 inner[49]=0。
		{1, true, false, true, thinkingNormal, nil, nil, nil},
		{6, true, false, true, thinkingNormal, nil, nil, nil},
		{3, true, false, true, thinkingNormal, 0, nil, nil},
		{3, true, false, true, 2, 0, nil, nil},
		{8, true, false, true, thinkingNormal, 0, 1, 1},
	}
	for _, c := range cases {
		inner := make([]interface{}, innerSlots)
		applyNoHangSlots(inner, c.mode, c.signedIn, c.paid, c.workspace, c.tw)
		if inner[49] != c.want49 {
			t.Errorf("mode=%d signedIn=%v paid=%v ws=%v tw=%d: inner[49]=%v，期望 %v",
				c.mode, c.signedIn, c.paid, c.workspace, c.tw, inner[49], c.want49)
		}
		if c.want91 != nil && inner[91] != c.want91 {
			t.Errorf("mode=%d ws=%v: inner[91]=%v，期望 %v", c.mode, c.workspace, inner[91], c.want91)
		}
		if c.want98 != nil && inner[98] != c.want98 {
			t.Errorf("mode=%d ws=%v: inner[98]=%v，期望 %v", c.mode, c.workspace, inner[98], c.want98)
		}
	}
}
