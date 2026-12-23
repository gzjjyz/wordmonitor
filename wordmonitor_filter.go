package wordmonitor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const (
	filterProjectNormal = "mmoarpg_normal"
	filterProjectChat   = "mmoarpg_chat"
	filterTimeout       = 3 * time.Second
)

// FilterMonitor 自建敏感词过滤服务，接口文档见 filter接口对接.md
type FilterMonitor struct {
	url string
}

type filterReq struct {
	Words     []string `json:"words"`
	Project   string   `json:"project"`
	CheckOnly bool     `json:"check_only"`
	DenyEmoji bool     `json:"deny_emoji,omitempty"`
}

type filterResp struct {
	Words []string `json:"words"`
}

type filterErrResp struct {
	Error string `json:"error"`
}

func NewFilterMonitor(sensitiveAddr string) *FilterMonitor {
	return &FilterMonitor{
		url: sensitiveAddr,
	}
}

func (m *FilterMonitor) check(project, content string, denyEmoji bool) (Ret, error) {
	if content == "" {
		return Success, nil
	}

	ctx, cancelFunc := context.WithTimeout(context.Background(), filterTimeout)
	defer cancelFunc()

	resp, err := GetRestyClient().R().
		SetContext(ctx).
		SetHeader("Content-Type", "application/json").
		SetBody(&filterReq{
			Words:     []string{content},
			Project:   project,
			CheckOnly: true,
			DenyEmoji: denyEmoji,
		}).
		Post(m.url)
	if err != nil {
		return Failed, err
	}

	if resp.StatusCode() != http.StatusOK {
		var errResp filterErrResp
		if err := json.Unmarshal(resp.Body(), &errResp); err == nil && errResp.Error != "" {
			return Failed, fmt.Errorf("filter check failed, status=%d error=%s", resp.StatusCode(), errResp.Error)
		}
		return Failed, fmt.Errorf("filter check failed, status=%d body=%s", resp.StatusCode(), resp.String())
	}

	var ret filterResp
	if err = json.Unmarshal(resp.Body(), &ret); err != nil {
		return Failed, fmt.Errorf("filter check failed, status=%d body=%s err=%v", resp.StatusCode(), resp.String(), err)
	}
	if len(ret.Words) > 0 && ret.Words[0] == "" {
		return Failed, nil
	}
	return Success, nil
}

func (m *FilterMonitor) CheckName(data *CommonData) (Ret, error) {
	return m.check(filterProjectNormal, data.Content, true)
}

func (m *FilterMonitor) CheckChat(data *CommonData) (Ret, error) {
	return m.check(filterProjectChat, data.Content, false)
}

func (m *FilterMonitor) SetNameBusinessId(string) {}

func (m *FilterMonitor) SetChatBusinessId(string) {}

func (m *FilterMonitor) ClearCache() {}
