//go:build ignore

// This auth-free, text-only ACP v2 peer exercises the local stdio transport.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const sessionID = "acp-fixture-session"

type object = map[string]any

type message struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
}

type peer struct {
	input *json.Decoder
	trace *os.File
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 2 || os.Getenv("NOE_ACP_FIXTURE") != "active" {
		return errors.New("expected a fixture phase and environment")
	}
	phase := os.Args[1]
	trace, err := os.Create(phase + ".trace")
	if err != nil {
		return err
	}
	defer trace.Close()
	p := peer{input: json.NewDecoder(os.Stdin), trace: trace}
	if err := p.run(phase); err != nil {
		fmt.Fprintln(trace, "error:", err)
		return err
	}
	return nil
}

func (p peer) run(phase string) error {
	var init struct {
		ProtocolVersion int
		Info            struct{ Name, Version string }
	}
	id, err := p.request("initialize", &init)
	if err != nil {
		return err
	}
	if init.ProtocolVersion != 2 || init.Info.Name == "" || init.Info.Version == "" {
		return fmt.Errorf("invalid v2 initialization: %+v", init)
	}
	if err := p.result(id, object{
		"protocolVersion": 2,
		"info":            object{"name": "acp-test-agent", "version": "1.0.0"},
		"capabilities":    object{"session": object{}},
	}); err != nil {
		return err
	}

	setupMethod := "session/new"
	if phase == "resume" || phase == "resume-busy" || phase == "missing" {
		setupMethod = "session/resume"
	}
	var setup struct {
		Cwd        string
		SessionID  string
		ReplayFrom *object
	}
	id, err = p.request(setupMethod, &setup)
	if err != nil {
		return err
	}
	wantDir, err := os.Stat(".")
	if err != nil {
		return err
	}
	if !filepath.IsAbs(setup.Cwd) {
		return fmt.Errorf("session cwd is not absolute: %q", setup.Cwd)
	}
	parentDir, err := os.Stat(setup.Cwd)
	if err != nil || !os.SameFile(wantDir, parentDir) {
		return fmt.Errorf("session cwd %q differs from the child working directory: %v", setup.Cwd, err)
	}
	var saved []byte
	switch phase {
	case "missing":
		if setup.SessionID != "absent-session" {
			return fmt.Errorf("missing session ID: %q", setup.SessionID)
		}
		if err := p.unknownSession(id, setup.SessionID); err != nil {
			return err
		}
		return p.waitForEOF()
	case "resume", "resume-busy":
		if setup.SessionID != sessionID || setup.ReplayFrom != nil {
			return fmt.Errorf("unexpected resume parameters: %+v", setup)
		}
		saved, err = os.ReadFile("history.txt")
		if err != nil {
			return err
		}
		snapshot, stopReason := "idle", "end_turn"
		if phase == "resume-busy" {
			snapshot, stopReason = "running", ""
		}
		if err := p.state(snapshot, stopReason); err != nil {
			return err
		}
		if err := p.result(id, object{}); err != nil {
			return err
		}
		if phase == "resume-busy" {
			if err := p.cancel(); err != nil {
				return err
			}
		}
	default:
		if err := p.result(id, object{"sessionId": sessionID}); err != nil {
			return err
		}
	}

	var prompt struct {
		SessionID string
		Prompt    []struct{ Type, Text string }
	}
	id, err = p.request("session/prompt", &prompt)
	if err != nil {
		return err
	}
	if prompt.SessionID != sessionID || len(prompt.Prompt) != 1 || prompt.Prompt[0].Type != "text" {
		return fmt.Errorf("invalid text prompt: %+v", prompt)
	}
	input := prompt.Prompt[0].Text
	messageID := "user-" + phase
	if phase == "resume" {
		// The agent can finish unrelated work while holding our new submission.
		if err := p.state("running", ""); err != nil {
			return err
		}
		if err := p.reply("unsolicited-work", "A background follow-up started foreground work."); err != nil {
			return err
		}
		if err := p.state("idle", "max_tokens"); err != nil {
			return err
		}
	} else {
		if err := p.result(id, object{"messageId": messageID}); err != nil {
			return err
		}
	}
	if err := p.update("user_message", object{"messageId": messageID, "content": []object{text(input)}}); err != nil {
		return err
	}
	if err := p.state("running", ""); err != nil {
		return err
	}
	switch phase {
	case "new":
		if err := p.remember(input); err != nil {
			return err
		}
	case "resume", "resume-busy":
		if input != "What was the token?" {
			return fmt.Errorf("unexpected recall prompt: %q", input)
		}
		if err := p.reply("recalled-token", "The token was "+string(saved)+"."); err != nil {
			return err
		}
		if err := p.state("idle", "end_turn"); err != nil {
			return err
		}
		if phase == "resume" {
			// Idle and the entire reply can reach the client before acceptance.
			if err := p.result(id, object{"messageId": messageID}); err != nil {
				return err
			}
		}
	case "cancel":
		if err := p.cancel(); err != nil {
			return err
		}
	case "failure":
		if err := p.update("state_update", object{
			"state": "idle", "stopReason": "error", "error": object{
				"code": -32603, "message": "Fixture foreground failed", "data": object{"phase": phase},
			},
		}); err != nil {
			return err
		}
	case "eof":
		// Exit mid-turn, before the required finishing idle notification.
		_, err := fmt.Fprintln(p.trace, "agent exit without idle")
		return err
	default:
		return fmt.Errorf("unknown fixture phase %q", phase)
	}
	id, err = p.sessionRequest("session/close")
	if err != nil {
		return err
	}
	if phase == "resume-busy" {
		err = p.unknownSession(id, sessionID)
	} else {
		err = p.result(id, object{})
	}
	if err != nil {
		return err
	}
	return p.waitForEOF()
}

func (p peer) remember(prompt string) error {
	const prefix = "Remember this token: "
	token, found := strings.CutPrefix(prompt, prefix)
	if !found || token == "" {
		return fmt.Errorf("invalid memory prompt: %q", prompt)
	}
	const toolCallID = "save-token"
	if err := p.update("tool_call_update", object{
		"toolCallId": toolCallID, "title": "Save the token", "kind": "edit", "status": "pending",
	}); err != nil {
		return err
	}
	if err := p.state("requires_action", ""); err != nil {
		return err
	}
	const permissionID = "permit-save"
	if err := p.send(object{"id": permissionID, "method": "session/request_permission", "params": object{
		"sessionId": sessionID, "title": "Save the token?",
		"subject": object{"type": "tool_call", "toolCall": object{"toolCallId": toolCallID}},
		"options": []object{
			{"optionId": "allow-once", "name": "Allow once", "kind": "allow_once"},
			{"optionId": "reject-once", "name": "Reject once", "kind": "reject_once"},
		},
	}}); err != nil {
		return err
	}
	answer, err := p.receive()
	if err != nil {
		return err
	}
	var result struct {
		Outcome struct{ Outcome, OptionID string }
	}
	if answer.Method != "" || string(answer.ID) != `"`+permissionID+`"` {
		return fmt.Errorf("invalid permission response: %+v", answer)
	}
	if err := json.Unmarshal(answer.Result, &result); err != nil || result.Outcome.Outcome != "selected" || result.Outcome.OptionID != "allow-once" {
		return fmt.Errorf("invalid permission outcome: %s (%v)", answer.Result, err)
	}
	if err := p.state("running", ""); err != nil {
		return err
	}
	if err := p.update("tool_call_update", object{"toolCallId": toolCallID, "status": "in_progress"}); err != nil {
		return err
	}
	if err := os.WriteFile("history.txt", []byte(token), 0600); err != nil {
		return err
	}
	if err := p.update("tool_call_update", object{"toolCallId": toolCallID, "status": "completed"}); err != nil {
		return err
	}
	if err := p.update("agent_message_chunk", object{"messageId": "saved-token", "content": text("記憶した ")}); err != nil {
		return err
	}
	if err := p.update("agent_message_chunk", object{"messageId": "saved-token", "content": text("🐈")}); err != nil {
		return err
	}
	if err := p.update("agent_message", object{"messageId": "saved-token", "content": []object{text("記憶した 🐈")}}); err != nil {
		return err
	}
	return p.state("idle", "end_turn")
}

func (p peer) cancel() error {
	if err := p.update("agent_message_chunk", object{"messageId": "partial", "content": text("Working…")}); err != nil {
		return err
	}
	id, err := p.sessionRequest("session/cancel")
	if err != nil {
		return err
	}
	if len(id) != 0 {
		return errors.New("session/cancel must be a notification")
	}
	return p.state("idle", "cancelled")
}

func (p peer) reply(messageID, value string) error {
	return p.update("agent_message", object{"messageId": messageID, "content": []object{text(value)}})
}

func text(value string) object { return object{"type": "text", "text": value} }

func (p peer) state(state, stopReason string) error {
	update := object{"state": state}
	if stopReason != "" {
		update["stopReason"] = stopReason
	}
	return p.update("state_update", update)
}

func (p peer) update(kind string, update object) error {
	update["sessionUpdate"] = kind
	return p.send(object{"method": "session/update", "params": object{"sessionId": sessionID, "update": update}})
}

func (p peer) result(id json.RawMessage, result object) error {
	if len(id) == 0 {
		return errors.New("cannot reply to a notification")
	}
	return p.send(object{"id": id, "result": result})
}

func (p peer) unknownSession(id json.RawMessage, sessionID string) error {
	return p.send(object{"id": id, "error": object{
		"code": -32002, "message": "Unknown session", "data": object{"sessionId": sessionID},
	}})
}

func (p peer) send(msg object) error {
	msg["jsonrpc"] = "2.0"
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if offset := bytes.Index(data, []byte("🐈")); offset >= 0 {
		// Separate writes can deliver a split UTF-8 code point to the client.
		offset++
		if _, err := os.Stdout.Write(data[:offset]); err != nil {
			return err
		}
		data = data[offset:]
	}
	_, err = os.Stdout.Write(data)
	return err
}

func (p peer) request(method string, params any) (json.RawMessage, error) {
	msg, err := p.receive()
	if err != nil {
		return nil, err
	}
	if msg.Method != method {
		return nil, fmt.Errorf("got method %q, want %q", msg.Method, method)
	}
	return msg.ID, json.Unmarshal(msg.Params, params)
}

func (p peer) sessionRequest(method string) (json.RawMessage, error) {
	var params struct{ SessionID string }
	id, err := p.request(method, &params)
	if err != nil {
		return nil, err
	}
	if params.SessionID != sessionID {
		return nil, fmt.Errorf("%s session ID = %q", method, params.SessionID)
	}
	return id, nil
}

func (p peer) waitForEOF() error {
	msg, err := p.receive()
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("expected stdin EOF, got %q", msg.Method)
}

func (p peer) receive() (message, error) {
	var msg message
	if err := p.input.Decode(&msg); err != nil {
		if errors.Is(err, io.EOF) {
			fmt.Fprintln(p.trace, "stdin EOF")
		}
		return msg, err
	}
	label := msg.Method
	if label == "" {
		label = "response " + string(msg.ID)
	}
	if _, err := fmt.Fprintln(p.trace, label); err != nil {
		return msg, err
	}
	if msg.Version != "2.0" {
		return msg, fmt.Errorf("invalid JSON-RPC version %q", msg.Version)
	}
	return msg, nil
}
