// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
)

// This file is the only one that speaks JSON-RPC. It stands in for the
// official go-sdk (ADR 0002) until the owner adds that module: the SDK adapter
// replaces this file and calls Server.describe and Server.invoke, nothing else.

// Protocol versions the server speaks, newest first. A client that names an
// older one in initialize gets that one back.
var protocolVersions = []string{"2025-06-18", "2025-03-26"}

// JSON-RPC 2.0 error codes.
const (
	codeParse          = -32700
	codeInvalidRequest = -32600
	codeNoMethod       = -32601
	codeInvalidParams  = -32602
	codeInternal       = -32603
)

// instructions is what a client may show its model after initialize.
const instructions = "Tools for the signed in owner's own wish lists: read them, add an item, " +
	"change one or remove one. Nothing here shows or can show what a guest did."

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	// ID is nil for a notification. A null id is kept as the bytes "null".
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// serve answers one POST. The guard has authenticated the token by now.
func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	if v := r.Header.Get("MCP-Protocol-Version"); v != "" && !slices.Contains(protocolVersions, v) {
		writeRPC(w, http.StatusBadRequest, rpcResponse{Error: &rpcError{Code: codeInvalidRequest, Message: "unsupported protocol version"}, ID: json.RawMessage("null")})
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeRPC(w, http.StatusRequestEntityTooLarge, rpcResponse{Error: &rpcError{Code: codeInvalidRequest, Message: "request too large"}, ID: json.RawMessage("null")})
			return
		}
		writeRPC(w, http.StatusBadRequest, rpcResponse{Error: &rpcError{Code: codeParse, Message: "unreadable request"}, ID: json.RawMessage("null")})
		return
	}
	body = bytes.TrimSpace(body)
	if len(body) > 0 && body[0] == '[' {
		writeRPC(w, http.StatusBadRequest, rpcResponse{Error: &rpcError{Code: codeInvalidRequest, Message: "batches are not supported"}, ID: json.RawMessage("null")})
		return
	}
	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeRPC(w, http.StatusBadRequest, rpcResponse{Error: &rpcError{Code: codeParse, Message: "not JSON"}, ID: json.RawMessage("null")})
		return
	}
	if req.JSONRPC != "2.0" || req.Method == "" || !validID(req.ID) {
		writeRPC(w, http.StatusBadRequest, rpcResponse{Error: &rpcError{Code: codeInvalidRequest, Message: "not a JSON-RPC 2.0 request"}, ID: json.RawMessage("null")})
		return
	}
	if req.ID == nil {
		// A notification gets no answer. The transport says 202.
		w.WriteHeader(http.StatusAccepted)
		return
	}

	res, rerr := s.dispatch(r, req)
	resp := rpcResponse{JSONRPC: "2.0", ID: req.ID}
	if rerr != nil {
		resp.Error = rerr
	} else {
		resp.Result = res
	}
	writeRPC(w, http.StatusOK, resp)
}

// validID accepts an absent id (a notification), a string and a number.
func validID(id json.RawMessage) bool {
	if id == nil {
		return true
	}
	return len(id) > 0 && (id[0] == '"' || id[0] == '-' || (id[0] >= '0' && id[0] <= '9'))
}

func writeRPC(w http.ResponseWriter, status int, resp rpcResponse) {
	resp.JSONRPC = "2.0"
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp) // nothing to do when the client is gone
}

func (s *Server) dispatch(r *http.Request, req rpcRequest) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		return initialize(req.Params), nil
	case "ping":
		return struct{}{}, nil
	case "tools/list":
		return struct {
			Tools []toolDescription `json:"tools"`
		}{s.describe(r.Context())}, nil
	case "tools/call":
		return s.callTool(r, req.Params)
	}
	return nil, &rpcError{Code: codeNoMethod, Message: "method not found"}
}

// callTool maps tools/call onto invoke.
func (s *Server) callTool(r *http.Request, params json.RawMessage) (any, *rpcError) {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.Name == "" {
		return nil, &rpcError{Code: codeInvalidParams, Message: "tools/call needs a tool name"}
	}
	res, err := s.invoke(r.Context(), p.Name, p.Arguments)
	switch {
	case errors.Is(err, errUnknownTool):
		return nil, &rpcError{Code: codeInvalidParams, Message: "unknown tool"}
	case err != nil:
		s.logger.ErrorContext(r.Context(), "mcp call failed", "error", err)
		return nil, &rpcError{Code: codeInternal, Message: "internal error"}
	}
	return res, nil
}

type initializeResult struct {
	ProtocolVersion string         `json:"protocolVersion"`
	Capabilities    map[string]any `json:"capabilities"`
	ServerInfo      serverInfo     `json:"serverInfo"`
	Instructions    string         `json:"instructions"`
}

type serverInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func initialize(params json.RawMessage) initializeResult {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(params, &p) // an unreadable request gets the newest version
	version := protocolVersions[0]
	if slices.Contains(protocolVersions, p.ProtocolVersion) {
		version = p.ProtocolVersion
	}
	return initializeResult{
		ProtocolVersion: version,
		Capabilities:    map[string]any{"tools": map[string]any{"listChanged": false}},
		ServerInfo:      serverInfo{Name: "wishlist", Version: "1"},
		Instructions:    instructions,
	}
}
