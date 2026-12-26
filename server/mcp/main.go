package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	_ "modernc.org/sqlite"

	"nonlegacy-garment-3d/server/internal/ai"
	"nonlegacy-garment-3d/server/internal/config"
	"nonlegacy-garment-3d/server/internal/model"
)

func main() {
	transport := flag.String("transport", "stdio", "stdio or streamable-http")
	database := flag.String("db", "../data/nonlegacy.db", "existing museum database")
	withTime := flag.Bool("time", false, "enable the reference MCP time server through uvx")
	flag.Parse()

	path, err := filepath.Abs(*database)
	if err != nil {
		log.Fatal(err)
	}
	uri := url.URL{Path: filepath.ToSlash(path)}
	db, err := sql.Open("sqlite", "file:"+uri.EscapedPath()+"?mode=ro")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}
	catalog := ai.NewService(&config.Config{}, db, model.NewGarmentStore(db), model.NewAnnotationStore(db), "")
	server := mcp.NewServer(&mcp.Implementation{Name: "feiyi-huashang", Version: "1.0.0"}, nil)
	audit := slog.New(slog.NewJSONHandler(os.Stderr, nil)).With("transport", *transport)
	server.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			started := time.Now()
			result, err := next(ctx, method, req)
			if method == "tools/call" || method == "tools/list" {
				name, status := "", "ok"
				if params, ok := req.GetParams().(*mcp.CallToolParamsRaw); ok {
					name = params.Name
				}
				if err != nil {
					status = "rejected"
				} else if call, ok := result.(*mcp.CallToolResult); ok && call.IsError {
					status = "error"
				}
				audit.Info(method, "tool", name, "status", status, "ms", time.Since(started).Milliseconds())
			}
			return result, err
		}
	})
	for _, spec := range ai.AgentTools() {
		fn := spec["function"].(map[string]any)
		name := fn["name"].(string)
		schema := fn["parameters"].(map[string]any)
		switch name {
		case "search_garments", "get_garment_detail", "get_annotations", "find_similar", "get_statistics":
		case "plan_tour":
			// An MCP client has no current web tour to adjust.
			schema["properties"].(map[string]any)["mode"] = map[string]any{"type": "string", "enum": []string{"start"}}
			fn["description"] = "根据可用时间和兴趣生成参观路线预览，mode 填 start。"
		default:
			continue
		}
		tool := &mcp.Tool{Name: name, Description: fn["description"].(string), InputSchema: schema, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}
		mcp.AddTool(server, tool, func(ctx context.Context, req *mcp.CallToolRequest, input map[string]any) (*mcp.CallToolResult, any, error) {
			args, err := json.Marshal(input)
			if err != nil {
				return nil, nil, err
			}
			result, err := catalog.CallCatalogTool(ctx, name, args)
			if err != nil {
				return nil, nil, errors.New("请核对查询参数与馆藏编号")
			}
			return nil, map[string]any{"result": result}, nil
		})
	}
	ctx := context.Background()
	if *withTime {
		session, err := connectClock(ctx, server)
		if err != nil {
			log.Fatal(err)
		}
		defer session.Close()
	}
	switch *transport {
	case "stdio":
		err = server.Run(ctx, &mcp.StdioTransport{})
	case "streamable-http":
		handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true})
		mux := http.NewServeMux()
		mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
			if r.Host != "127.0.0.1:8765" || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://127.0.0.1:8765") {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
			handler.ServeHTTP(w, r)
		})
		httpServer := &http.Server{Addr: "127.0.0.1:8765", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
		err = httpServer.ListenAndServe()
	default:
		log.Fatal("transport must be stdio or streamable-http")
	}
	if err != nil {
		log.Fatal(err)
	}
}

func connectClock(ctx context.Context, server *mcp.Server) (*mcp.ClientSession, error) {
	client := mcp.NewClient(&mcp.Implementation{Name: "feiyi-tour-clock", Version: "1.0.0"}, nil)
	cmd := exec.Command("uvx", "--quiet", "--from", "mcp-server-time==2026.12.25", "mcp-server-time", "--local-timezone=Asia/Shanghai")
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		return nil, err
	}
	list, err := session.ListTools(ctx, nil)
	if err == nil {
		for _, tool := range list.Tools {
			if tool.Name != "get_current_time" {
				continue
			}
			local := &mcp.Tool{Name: tool.Name, Description: "读取北京时间，供访客换算参观结束时间。", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}
			mcp.AddTool(server, local, func(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, any, error) {
				ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()
				result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: local.Name, Arguments: map[string]string{"timezone": "Asia/Shanghai"}})
				return result, nil, err
			})
			return session, nil
		}
		err = fmt.Errorf("time server does not advertise get_current_time")
	}
	session.Close()
	return nil, err
}
