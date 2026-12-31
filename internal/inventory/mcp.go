package inventory

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

const toolDescription = "a static crypto inventory of the project, made by a scanner: one finding per detected cryptographic call, with file, lines, algorithm, whether the application reaches it, and its post-quantum status."

type rpcRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type toolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

func (f File) tools() []toolDef {
	search := map[string]any{
		"algorithm":    str("Algorithm name, matched case-insensitively as a substring of the algorithm, family or hash, ignoring '-', '_' and spaces (sha1 matches SHA-1)."),
		"file":         str("Substring of the file path (case-sensitive)."),
		"primitive":    str("Cryptographic primitive, for example block-cipher, hash, mac, signature, key-agree, kem, pke, drbg."),
		"asset_type":   str("Asset type: algorithm, certificate, protocol, related-crypto-material."),
		"origin":       str("project or dependency."),
		"component":    str("Dependency component (package URL) of a dependency finding."),
		"reachability": str("reachable, unreachable or unknown."),
		"pqc_status":   str("Post-quantum status as the scanner reports it."),
		"limit":        map[string]any{"type": "integer", "description": "Page size, default 50, at most 200.", "minimum": 1, "maximum": 200},
		"offset":       map[string]any{"type": "integer", "description": "Number of matches to skip.", "minimum": 0},
	}
	description := toolDescription
	if f.Coverage != nil {
		description = "a partial static inventory. " + f.Coverage.guidance()
		search["ecosystem"] = str("Optional dependency ecosystem (go, java, python, node, rust, csharp or ruby). Omit to include all origins and ecosystems.")
		search["limit"].(map[string]any)["description"] = "Maximum records, default 50, up to 200. Pages also have a byte budget. Continue at next_offset until it is absent. Use inventory_get for a full record."
	}
	return []toolDef{
		{"inventory_summary", "Counts of the findings by asset type, primitive, algorithm, origin, component, reachability and post-quantum status. The inventory is " + description,
			map[string]any{"type": "object", "properties": map[string]any{}}},
		{"inventory_search", "List the findings that match every given filter. The inventory is " + description,
			map[string]any{"type": "object", "properties": search}},
		{"inventory_get", "Return one finding in full, with its call chain. The inventory is " + description,
			map[string]any{"type": "object", "properties": map[string]any{"id": map[string]any{"type": "integer", "description": "Finding id from inventory_search."}}, "required": []string{"id"}}},
	}
}

// Serve answers Model Context Protocol requests on in, one JSON message per
// line, and writes replies to out, until in ends. It reads and writes nothing else.
func Serve(f File, in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	enc := json.NewEncoder(out)
	reply := func(id json.RawMessage, result any, e *rpcError) error {
		return enc.Encode(rpcResponse{JSONRPC: "2.0", ID: id, Result: result, Error: e})
	}
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal(line, &req); err != nil {
			if err := reply(json.RawMessage("null"), nil, &rpcError{-32700, "parse error"}); err != nil {
				return err
			}
			continue
		}
		if len(req.ID) == 0 {
			continue // a notification gets no reply
		}
		var err error
		switch req.Method {
		case "initialize":
			var p struct {
				ProtocolVersion string `json:"protocolVersion"`
			}
			_ = json.Unmarshal(req.Params, &p)
			err = reply(req.ID, map[string]any{
				"protocolVersion": p.ProtocolVersion,
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "inventory", "version": "1"},
			}, nil)
		case "ping":
			err = reply(req.ID, map[string]any{}, nil)
		case "tools/list":
			err = reply(req.ID, map[string]any{"tools": f.tools()}, nil)
		case "tools/call":
			err = reply(req.ID, f.call(req.Params), nil)
		default:
			err = reply(req.ID, nil, &rpcError{-32601, "method not found: " + req.Method})
		}
		if err != nil {
			return err
		}
	}
	return sc.Err()
}

func textResult(v any, isError bool) map[string]any {
	var text string
	if s, ok := v.(string); ok {
		text = s
	} else {
		b, err := json.Marshal(v)
		if err != nil {
			text, isError = err.Error(), true
		} else {
			text = string(b)
		}
	}
	r := map[string]any{"content": []map[string]any{{"type": "text", "text": text}}}
	if isError {
		r["isError"] = true
	}
	return r
}

func decodeArgs(raw json.RawMessage, v any) error {
	if len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		raw = []byte("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func (f File) call(params json.RawMessage) map[string]any {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return textResult("bad params: "+err.Error(), true)
	}
	switch p.Name {
	case "inventory_summary":
		var none struct{}
		if err := decodeArgs(p.Arguments, &none); err != nil {
			return textResult("bad arguments: "+err.Error(), true)
		}
		return f.withCoverage(map[string]any{"tool": f.Tool.Name, "version": f.Tool.Version, "summary": f.Summary()})
	case "inventory_search":
		if f.Coverage != nil {
			return f.coverageSearch(p.Arguments)
		}
		var q Query
		if err := decodeArgs(p.Arguments, &q); err != nil {
			return textResult("bad arguments: "+err.Error(), true)
		}
		matches, total := f.Select(q)
		return textResult(map[string]any{"total": total, "offset": max(q.Offset, 0), "findings": matches}, false)
	case "inventory_get":
		var a struct {
			ID *int `json:"id"`
		}
		if err := decodeArgs(p.Arguments, &a); err != nil {
			return textResult("bad arguments: "+err.Error(), true)
		}
		if a.ID == nil {
			return textResult("bad arguments: id is required", true)
		}
		if *a.ID < 1 || *a.ID > len(f.Findings) {
			return textResult(fmt.Sprintf("no finding with id %d", *a.ID), true)
		}
		return textResult(f.Findings[*a.ID-1], false)
	}
	return textResult(fmt.Sprintf("unknown tool %q", p.Name), true)
}
