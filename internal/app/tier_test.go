package app

import (
	"errors"
	"testing"
)

func TestParseTierPayload(t *testing.T) {
	// 2026-12-02 Ultra 号实际返回（略去前缀行）。
	body := `)]}'

123
[["wrb.fr","jSf9Qc","[6,[[241920,0,2,[[1796709877,411443000]],null,null,241920],[12000,0,1,[[1796198677,411282000]],null,null,12000]],false]",null,null,null,"generic"]]
`
	if got, err := parseTierPayload(body); err != nil || got != 6 {
		t.Fatalf("got %d, %v", got, err)
	}
	if _, err := parseTierPayload(`[["wrb.fr","jSf9Qc",null,null,null,null,"generic"]]`); err == nil {
		t.Fatal("空 payload 应报错")
	}

	wsBody := `)]}'

246
[["wrb.fr","jSf9Qc",null,null,null,[7,null,[["type.googleapis.com/assistant.boq.bard.application.BardErrorInfo",[1007,null,"You don't have permission for this action. (1007)"]]]],"generic"]]
`
	if got, err := parseTierPayload(wsBody); err != nil || got != tierWorkspace {
		t.Fatalf("Workspace 1007 got %d, %v; want %d", got, err, tierWorkspace)
	}
}

func TestAccountTierCachesAndRetries(t *testing.T) {
	old := fetchTierFn
	defer func() { fetchTierFn = old }()
	tierMu.Lock()
	tierCache = map[string]tierEntry{}
	tierMu.Unlock()

	calls := 0
	fetchTierFn = func(_, _, _, _ string, _ int) (int, error) { calls++; return 6, nil }
	for i := 0; i < 3; i++ {
		if got := accountTier("SAPISID=a", "a", "x", "", 0); got != 6 {
			t.Fatalf("tier = %d", got)
		}
	}
	if calls != 1 {
		t.Fatalf("应只查一次，查了 %d 次", calls)
	}
	if !paidAccount("SAPISID=a", "a", "x", "", 0) {
		t.Fatal("档位 6 应判付费")
	}

	// 查失败：按未知（0）处理，不当付费号。
	fetchTierFn = func(_, _, _, _ string, _ int) (int, error) { return 0, errors.New("boom") }
	if paidAccount("SAPISID=b", "b", "x", "", 0) {
		t.Fatal("查不到档位不应判付费")
	}
	// 免费号。
	fetchTierFn = func(_, _, _, _ string, _ int) (int, error) { return 1, nil }
	if paidAccount("SAPISID=c", "c", "x", "", 0) {
		t.Fatal("档位 1 不应判付费")
	}
	// 没 cookie / 没 XSRF 不发请求。
	fetchTierFn = func(_, _, _, _ string, _ int) (int, error) { t.Fatal("不该查"); return 0, nil }
	if accountTier("", "", "x", "", 0) != 0 || accountTier("SAPISID=d", "d", "", "", 0) != 0 {
		t.Fatal("缺 cookie 或 XSRF 应返回 0")
	}

	// Workspace 账号（jSf9Qc 1007）缓存为 tierWorkspace，不视为付费个人号。
	wsCalls := 0
	fetchTierFn = func(_, _, _, _ string, _ int) (int, error) { wsCalls++; return tierWorkspace, nil }
	for i := 0; i < 2; i++ {
		if !workspaceAccount("SAPISID=ws", "ws", "x", "", 0) {
			t.Fatal("Workspace 账号应识别为 workspaceAccount=true")
		}
	}
	if wsCalls != 1 {
		t.Fatalf("Workspace 账号应缓存，实际查询 %d 次", wsCalls)
	}
	if paidAccount("SAPISID=ws", "ws", "x", "", 0) {
		t.Fatal("Workspace 账号不应判为个人付费号 paidAccount")
	}
}
