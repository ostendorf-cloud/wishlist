// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"

	"github.com/ostendorf-cloud/govue/mcpauth"

	"github.com/ostendorf-cloud/wishlist/internal/store"
)

// tool is one entry of the tool table. resultType is the type the tool sends,
// which is what views_test.go walks: like the owner API's route table, it is
// the one place that names what leaves the server.
type tool struct {
	name        string
	description string
	scope       mcpauth.Scope
	// writes is true when the tool changes data. Such a tool records its own
	// audit row inside the transaction of the change.
	writes      bool
	destructive bool
	schema      json.RawMessage
	resultType  reflect.Type
	// argsType is the type of the arguments, which holds no owner id.
	argsType reflect.Type
	run      func(ctx context.Context, c *call, raw json.RawMessage) (result any, subject string, err error)
}

// call is what a tool run knows about its caller. ownerID is the owner id of
// the authenticated token, set by callTool from the token and by nothing else.
type call struct {
	ownerID int64
	token   mcpauth.Token
	tool    string
	server  *Server
}

// audit is the hook a change passes to the store: it records the row in the
// transaction of the change.
func (c *call) audit() store.AuditFunc {
	hook := mcpauth.Audit(recorder{tokens: c.server.tokens}, c.token)
	return func(ctx context.Context, subject string) error {
		return hook(ctx, c.tool, subject)
	}
}

// refusal is an error a tool returns for a call that did not happen because of
// what the caller sent: it is shown to the caller as a result, with a stable
// key and no text. Any other error is a fault of the server and is shown as
// failed.
type refusal struct {
	key      string
	problems []Problem
}

func (r *refusal) Error() string { return "refused: " + r.key }

const (
	keyInvalid    = "invalid"
	keyNotFound   = "not_found"
	keyScope      = "insufficient_scope"
	keyFailed     = "failed"
	problemNoList = "list_id"
	problemNoItem = "item_id"
)

func invalid(problems ...Problem) *refusal { return &refusal{key: keyInvalid, problems: problems} }

// typed builds the table entry of a tool from a function over typed
// arguments and a typed result. The types are the whole contract: they are
// what the schema test and the blindness walk read.
func typed[A, R any](t tool, run func(ctx context.Context, c *call, a A) (R, string, error)) tool {
	t.resultType = reflect.TypeFor[R]()
	t.argsType = reflect.TypeFor[A]()
	t.run = func(ctx context.Context, c *call, raw json.RawMessage) (any, string, error) {
		var a A
		if err := decodeArgs(raw, &a); err != nil {
			return nil, "", invalid(Problem{Field: "arguments", Code: "invalid"})
		}
		return run(ctx, c, a)
	}
	return t
}

// decodeArgs is strict like the owner API: an unknown field, a second value
// or a wrong type is refused. Absent arguments are an empty object.
func decodeArgs(raw json.RawMessage, into any) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		raw = []byte("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("trailing data")
	}
	return nil
}

type toolDescription struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
	Annotations toolHints       `json:"annotations"`
}

type toolHints struct {
	ReadOnly    bool `json:"readOnlyHint"`
	Destructive bool `json:"destructiveHint"`
	Idempotent  bool `json:"idempotentHint"`
	OpenWorld   bool `json:"openWorldHint"`
}

// describe lists the tools the scope of the token in ctx allows. It is the
// protocol free half of tools/list: sdk.go wraps it.
func (s *Server) describe(ctx context.Context) []toolDescription {
	held, _ := mcpauth.FromContext(ctx)
	out := make([]toolDescription, 0, len(s.tools))
	for _, t := range s.tools {
		if !s.guard.Allows(held, t.scope) {
			continue
		}
		out = append(out, toolDescription{
			Name:        t.name,
			Description: t.description,
			InputSchema: t.schema,
			Annotations: toolHints{ReadOnly: !t.writes, Destructive: t.destructive},
		})
	}
	return out
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// toolResult is the result of tools/call: the typed value as JSON text, and
// the same value as structured content.
type toolResult struct {
	Content           []toolContent `json:"content"`
	StructuredContent any           `json:"structuredContent"`
	IsError           bool          `json:"isError"`
}

func newToolResult(v any, isError bool) toolResult {
	text, err := json.Marshal(v)
	if err != nil {
		text = []byte(`{"error":"failed","problems":[]}`)
		v, isError = ErrorResult{Error: keyFailed, Problems: []Problem{}}, true
	}
	return toolResult{Content: []toolContent{{Type: "text", Text: string(text)}}, StructuredContent: v, IsError: isError}
}

func errorResult(key string, problems []Problem) toolResult {
	if problems == nil {
		problems = []Problem{}
	}
	return newToolResult(ErrorResult{Error: key, Problems: problems}, true)
}

var (
	// errNoToken is a wiring fault: the guard sets the token before a tool runs.
	errNoToken = errors.New("mcp call without a token")
	// errUnknownTool is a call that names no tool. It is a protocol error, not
	// a tool result.
	errUnknownTool = errors.New("unknown tool")
)

// invoke runs one tool for the token in ctx. It is the protocol free half of
// tools/call: sdk.go wraps it. It records one audit row for every call that
// names a tool: a change records it itself inside its transaction, every
// other outcome is recorded here. A refusal or a failure is a toolResult with
// IsError set, not an error. Only errNoToken, errUnknownTool and a bad token
// owner come back as errors.
func (s *Server) invoke(ctx context.Context, name string, args json.RawMessage) (toolResult, error) {
	token, ok := mcpauth.FromContext(ctx)
	if !ok {
		return toolResult{}, errNoToken
	}
	// The owner is the owner of the token. This is the only place it is set.
	ownerID, err := parseID(token.Owner)
	if err != nil {
		return toolResult{}, fmt.Errorf("token owner: %w", err)
	}

	t := s.find(name)
	if t == nil {
		s.record(ctx, token, "unknown", "", outcomeRefused)
		return toolResult{}, errUnknownTool
	}
	if !s.guard.Allows(token, t.scope) {
		s.record(ctx, token, t.name, "", outcomeRefused)
		return errorResult(keyScope, nil), nil
	}

	c := &call{ownerID: ownerID, token: token, tool: t.name, server: s}
	result, subject, err := t.run(ctx, c, args)
	var ref *refusal
	switch {
	case errors.As(err, &ref):
		s.record(ctx, token, t.name, subject, outcomeRefused)
		return errorResult(ref.key, ref.problems), nil
	case err != nil:
		s.logger.ErrorContext(ctx, "mcp tool failed", "tool", t.name, "error", err)
		s.record(ctx, token, t.name, subject, outcomeFailed)
		return errorResult(keyFailed, nil), nil
	}
	if !t.writes {
		if err := s.tokens.RecordAudit(ctx, auditRow(token, t.name, subject, outcomeOK)); err != nil {
			// A read that cannot be recorded is not answered.
			s.logger.ErrorContext(ctx, "mcp audit failed", "tool", t.name, "error", err)
			return errorResult(keyFailed, nil), nil
		}
	}
	return newToolResult(result, false), nil
}

func (s *Server) find(name string) *tool {
	for i := range s.tools {
		if s.tools[i].name == name {
			return &s.tools[i]
		}
	}
	return nil
}

func auditRow(token mcpauth.Token, tool, subject, outcome string) store.MCPAudit {
	id, _ := parseID(token.ID) // a token the guard accepted has a row id
	return store.MCPAudit{TokenID: id, Tool: tool, Subject: subject, Outcome: outcome}
}

// record writes the audit row of a call that did not change anything. A
// failure is logged: the call has already been refused or has failed.
func (s *Server) record(ctx context.Context, token mcpauth.Token, tool, subject, outcome string) {
	if err := s.tokens.RecordAudit(ctx, auditRow(token, tool, subject, outcome)); err != nil {
		s.logger.ErrorContext(ctx, "mcp audit failed", "tool", tool, "error", err)
	}
}
