package cline

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/adapter"
)

// protocol decodes each isolated Cline invocation.
type protocol struct {
	req  service.RunRequest
	text bool
}

// Start delivers instructions and input without interpolating shell code.
func (p *protocol) Start() (adapter.Output, error) {
	prompt := strings.TrimSpace(p.req.Instructions.Platform + "\n\n" + p.req.Prompt)
	return adapter.Output{Writes: [][]byte{[]byte(prompt)}, CloseInput: true}, nil
}

// Send lets the runner signal the process on cancellation.
func (*protocol) Send(adapter.Input) (adapter.Output, error) {
	return adapter.Output{}, adapter.ErrInputUnsupported
}

// Decode ignores diagnostic and nested agent records.
func (p *protocol) Decode(line []byte) (adapter.Output, error) {
	var m struct {
		Type, FinishReason, Text string
		Event                    struct{ Type, ContentType, Text, ParentAgentID string }
		AggregateUsage           struct{ InputTokens, OutputTokens, CacheReadTokens, CacheWriteTokens int64 }
	}
	if err := json.Unmarshal(line, &m); err != nil {
		return adapter.Output{}, err
	}
	var out adapter.Output
	switch m.Type {
	case "agent_event":
		e := m.Event
		if e.ParentAgentID != "" || e.ContentType != "text" || e.Type != "content_end" {
			break
		}
		p.text = true
		out.Events = []adapter.Event{p.message(e.Text)}
	case "run_result":
		if m.FinishReason != "completed" {
			out.Events = []adapter.Event{{Kind: adapter.EventFailed, Message: "Cline stopped before completing the turn. Check the selected model and provider keys."}}
			break
		}
		u := m.AggregateUsage
		usage := &service.Usage{Model: p.req.Model, InputTokens: u.InputTokens, OutputTokens: u.OutputTokens, CacheReadTokens: u.CacheReadTokens, CacheWriteTokens: u.CacheWriteTokens}
		if !p.text && m.Text != "" {
			out.Events = []adapter.Event{p.message(m.Text)}
		}
		out.Events = append(out.Events, adapter.Event{Kind: adapter.EventTurnCompleted, Usage: usage})
	}
	return out, nil
}

// message forwards each completed assistant block once.
func (p *protocol) message(text string) adapter.Event {
	return adapter.Event{Kind: adapter.EventContent, Content: &service.Event{Provider: service.ProviderCline, T: time.Now().UnixMilli(), ConversationID: p.req.ConversationID, Type: service.EventAssistantTextDelta, ItemKind: service.ItemMessage, Text: text}}
}
