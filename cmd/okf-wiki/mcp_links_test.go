package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agync/okf-wiki/internal/wiki"
)

func toolText(t *testing.T, resp *rpcResponse) string {
	t.Helper()
	if resp == nil || resp.Error != nil {
		t.Fatalf("response = %+v", resp)
	}
	result := resp.Result.(map[string]any)
	text := result["content"].([]any)[0].(map[string]any)["text"].(string)
	if result["isError"] != false {
		t.Fatalf("tool error: %s", text)
	}
	return text
}

const linkSearchCall = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"search_wiki","arguments":{"query":"install","limit":1}}}`

// postSearch sends a search over the HTTP handler with the given headers, the
// way a proxy in front of serve --mcp would deliver it.
func postSearch(t *testing.T, s *mcpServer, headers map[string]string) wiki.SearchResponse {
	t.Helper()
	server := httptest.NewServer(s.httpHandler())
	defer server.Close()
	req, err := http.NewRequest(http.MethodPost, server.URL, strings.NewReader(linkSearchCall))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var envelope rpcResponse
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	var search wiki.SearchResponse
	if err := json.Unmarshal([]byte(toolText(t, &envelope)), &search); err != nil {
		t.Fatal(err)
	}
	if len(search.Results) == 0 {
		t.Fatal("search returned no results")
	}
	return search
}

func assertRelative(t *testing.T, search wiki.SearchResponse) {
	t.Helper()
	got := search.Results[0]
	if got.URL != "/wiki/index.html#install" || got.MarkdownURL != "/wiki/index.md" {
		t.Errorf("urls = %q, %q; want the render paths", got.URL, got.MarkdownURL)
	}
	if !strings.Contains(search.URLNote, "read_page") || !strings.Contains(search.URLNote, "host") {
		t.Errorf("relative urls carry no note naming read_page and the missing host: %q", search.URLNote)
	}
}

// With no public URL and no trusted proxy, a path stays a path, and the
// response says it has no host so a model does not invent one.
func TestMCPRelativeLinksCarryNote(t *testing.T) {
	s, err := newLocalMCPServer(renderTestWiki(t), "/wiki/", "", false)
	if err != nil {
		t.Fatal(err)
	}
	var search wiki.SearchResponse
	if err := json.Unmarshal([]byte(toolText(t, s.handle([]byte(linkSearchCall)))), &search); err != nil {
		t.Fatal(err)
	}
	assertRelative(t, search)

	var ctx wiki.ContextResponse
	line := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"context_for","arguments":{"query":"install","maxTokens":200}}}`
	if err := json.Unmarshal([]byte(toolText(t, s.handle([]byte(line)))), &ctx); err != nil {
		t.Fatal(err)
	}
	if len(ctx.Results) == 0 || !strings.Contains(ctx.URLNote, "read_page") {
		t.Errorf("context_for with relative urls = %+v", ctx)
	}

	var sim wiki.SimilarResponse
	line = `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"suggest_pages","arguments":{"text":"the install guide starts here"}}}`
	if err := json.Unmarshal([]byte(toolText(t, s.handle([]byte(line)))), &sim); err != nil {
		t.Fatal(err)
	}
	if len(sim.Candidates) == 0 || !strings.Contains(sim.URLNote, "read_page") {
		t.Errorf("suggest_pages with relative urls = %+v", sim)
	}

	for _, line := range []string{
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"neighbors","arguments":{"pageId":"page:index"}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"path","arguments":{"from":"page:index","to":"page:index"}}}`,
	} {
		var graph struct {
			URLNote string `json:"urlNote"`
		}
		if err := json.Unmarshal([]byte(toolText(t, s.handle([]byte(line)))), &graph); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(graph.URLNote, "read_page") {
			t.Errorf("graph tool with relative urls has no note: %s", line)
		}
	}
}

// A configured public URL is where the render base is published. Every link
// resolves against it, and no note is needed.
func TestMCPPublicURLMakesLinksAbsolute(t *testing.T) {
	s, err := newLocalMCPServer(renderTestWiki(t), "/wiki/", "https://docs.example.com/handbook", false)
	if err != nil {
		t.Fatal(err)
	}
	var search wiki.SearchResponse
	if err := json.Unmarshal([]byte(toolText(t, s.handle([]byte(linkSearchCall)))), &search); err != nil {
		t.Fatal(err)
	}
	got := search.Results[0]
	if got.URL != "https://docs.example.com/handbook/index.html#install" ||
		got.MarkdownURL != "https://docs.example.com/handbook/index.md" {
		t.Errorf("urls = %q, %q", got.URL, got.MarkdownURL)
	}
	if search.URLNote != "" {
		t.Errorf("absolute urls carry a note: %q", search.URLNote)
	}
	var page wiki.PageContent
	line := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"read_page","arguments":{"pageId":"page:index"}}}`
	if err := json.Unmarshal([]byte(toolText(t, s.handle([]byte(line)))), &page); err != nil {
		t.Fatal(err)
	}
	if page.URL != "https://docs.example.com/handbook/index.html" {
		t.Errorf("read_page url = %q", page.URL)
	}
	var graph wiki.NeighborsResponse
	line = `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"neighbors","arguments":{"pageId":"page:index"}}}`
	if err := json.Unmarshal([]byte(toolText(t, s.handle([]byte(line)))), &graph); err != nil {
		t.Fatal(err)
	}
	if graph.Center.URL != "https://docs.example.com/handbook/index.html" || graph.URLNote != "" {
		t.Errorf("neighbors center = %q, note %q", graph.Center.URL, graph.URLNote)
	}

	// A configured URL wins over forwarded headers, even when they are trusted.
	s, err = newLocalMCPServer(renderTestWiki(t), "/wiki/", "https://docs.example.com/handbook", true)
	if err != nil {
		t.Fatal(err)
	}
	search = postSearch(t, s, map[string]string{"X-Forwarded-Host": "proxy.example.net", "X-Forwarded-Proto": "http"})
	if got := search.Results[0].URL; got != "https://docs.example.com/handbook/index.html#install" {
		t.Errorf("forwarded headers overrode the configured url: %q", got)
	}
}

func TestMCPPublicURLValidation(t *testing.T) {
	out := renderTestWiki(t)
	for _, bad := range []string{"docs.example.com/wiki/", "ftp://docs.example.com/", "https://user:pw@docs.example.com/", "https:///wiki/"} {
		if _, err := newLocalMCPServer(out, "/wiki/", bad, false); err == nil {
			t.Errorf("public url %q was accepted", bad)
		}
	}
	if _, _, err := buildMCPSources(out, "/wiki/", "https://docs.example.com/", []string{"docs=https://docs.example.com/wiki/"}, nil); err == nil {
		t.Error("a public url was accepted with remote sources, which carry their own")
	}
}

// Forwarded headers name the host a person reached, but any client can send
// them. They count only when the operator says a proxy sets them.
func TestMCPForwardedLinks(t *testing.T) {
	out := renderTestWiki(t)
	cases := []struct {
		name    string
		trust   bool
		headers map[string]string
		want    string
	}{
		{
			name:  "x-forwarded with trust",
			trust: true,
			headers: map[string]string{
				"X-Forwarded-Host": "docs.example.com", "X-Forwarded-Proto": "https", "X-Forwarded-Prefix": "/team/",
			},
			want: "https://docs.example.com/team/wiki/index.html#install",
		},
		{
			name:    "first of a proxy chain",
			trust:   true,
			headers: map[string]string{"X-Forwarded-Host": "docs.example.com:8443, inner.local", "X-Forwarded-Proto": "https, http"},
			want:    "https://docs.example.com:8443/wiki/index.html#install",
		},
		{
			name:    "rfc 7239 with trust",
			trust:   true,
			headers: map[string]string{"Forwarded": `for=192.0.2.1;proto=https;host="docs.example.com", for=10.0.0.1`},
			want:    "https://docs.example.com/wiki/index.html#install",
		},
		{
			name:  "x-forwarded wins over a client's rfc 7239",
			trust: true,
			headers: map[string]string{
				"Forwarded":        `proto=https;host=evil.example`,
				"X-Forwarded-Host": "docs.example.com", "X-Forwarded-Proto": "https",
			},
			want: "https://docs.example.com/wiki/index.html#install",
		},
		{
			name:    "forwarded without trust",
			headers: map[string]string{"X-Forwarded-Host": "docs.example.com", "X-Forwarded-Proto": "https"},
		},
		{
			name:    "trust without a forwarded host",
			trust:   true,
			headers: map[string]string{"X-Forwarded-Proto": "https"},
		},
		{
			name:    "trust without a forwarded proto",
			trust:   true,
			headers: map[string]string{"X-Forwarded-Host": "docs.example.com"},
		},
		{
			name:    "host with a path",
			trust:   true,
			headers: map[string]string{"X-Forwarded-Host": "evil.example/x", "X-Forwarded-Proto": "https"},
		},
		{
			name:  "ipv6 host with a port",
			trust: true,
			headers: map[string]string{
				"X-Forwarded-Host": "[2001:db8::1]:8443", "X-Forwarded-Proto": "https",
			},
			want: "https://[2001:db8::1]:8443/wiki/index.html#install",
		},
		{
			name:  "encoded dot segment in the prefix",
			trust: true,
			headers: map[string]string{
				"X-Forwarded-Host": "docs.example.com", "X-Forwarded-Proto": "https", "X-Forwarded-Prefix": "/%2e%2e/x",
			},
		},
		{
			name:    "host with credentials",
			trust:   true,
			headers: map[string]string{"X-Forwarded-Host": "user@evil.example", "X-Forwarded-Proto": "https"},
		},
		{
			name:    "unknown scheme",
			trust:   true,
			headers: map[string]string{"X-Forwarded-Host": "docs.example.com", "X-Forwarded-Proto": "javascript"},
		},
		{
			name:  "prefix that climbs",
			trust: true,
			headers: map[string]string{
				"X-Forwarded-Host": "docs.example.com", "X-Forwarded-Proto": "https", "X-Forwarded-Prefix": "/a/../../b",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := newLocalMCPServer(out, "/wiki/", "", tc.trust)
			if err != nil {
				t.Fatal(err)
			}
			search := postSearch(t, s, tc.headers)
			if tc.want == "" {
				assertRelative(t, search)
				return
			}
			if got := search.Results[0].URL; got != tc.want {
				t.Errorf("url = %q, want %q", got, tc.want)
			}
			if search.URLNote != "" {
				t.Errorf("absolute urls carry a note: %q", search.URLNote)
			}
		})
	}
}

// The discovery tools say how to read a hit, so a model reaches for read_page
// rather than fetching a link.
func TestMCPDescriptionsNameTheReadTools(t *testing.T) {
	for _, tool := range []map[string]any{mcpSearchTool(), mcpContextTool()} {
		desc := tool["description"].(string)
		for _, want := range []string{"read_page", "read_section", "pageId"} {
			if !strings.Contains(desc, want) {
				t.Errorf("%s description does not name %s: %q", tool["name"], want, desc)
			}
		}
	}
}
