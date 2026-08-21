package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"goprep/internal/progress"
	"goprep/internal/workspace"
)

type server struct {
	ws     *workspace.Workspace
	cache  *progressCache
	testMu sync.Mutex
}

func main() {
	addr := flagAddr()
	ws, err := workspace.Open(workspace.Config{})
	if err != nil {
		log.Fatal(err)
	}

	s := &server{
		ws:    ws,
		cache: newProgressCache(ws.Root),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/progress", s.handleProgress)
	mux.HandleFunc("/api/progress/refresh", s.handleProgressRefresh)
	mux.HandleFunc("/api/tasks", s.handleTasks)
	mux.HandleFunc("/api/tasks/", s.handleTask)
	mux.HandleFunc("/api/topics/", s.handleTopic)
	mux.HandleFunc("/api/theory/", s.handleTheory)
	mux.HandleFunc("/api/test/stream", s.handleTestStream)

	static := staticHandler()
	mux.Handle("/", static)

	httpServer := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("goprep web UI listening on %s", addr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

func flagAddr() string {
	addr := ":8080"
	if len(os.Args) > 1 {
		for i, arg := range os.Args {
			if arg == "--addr" && i+1 < len(os.Args) {
				addr = os.Args[i+1]
			}
		}
	}
	if env := os.Getenv("GOPREP_ADDR"); env != "" {
		addr = env
	}
	return addr
}

func (s *server) collectTasks(topic string) ([]*progress.Task, error) {
	tasks, err := progress.CollectTasks(s.ws.Root, topic)
	if err != nil {
		return nil, err
	}
	s.cache.apply(tasks)
	return tasks, nil
}

func (s *server) handleProgress(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}

	tasks, err := s.collectTasks("")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	topics, total := progress.Summarize(tasks)
	writeJSON(w, map[string]any{
		"topics":     topics,
		"total":      total,
		"stale":      s.cache.stale(),
		"updated_at": s.cache.updatedAtUTC(),
	})
}

func (s *server) handleTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}

	topic := r.URL.Query().Get("topic")
	tasks, err := s.collectTasks(topic)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	filtered := progress.FilterTasks(
		tasks,
		topic,
		r.URL.Query().Get("level"),
		r.URL.Query().Get("type"),
		"",
	)

	statusFilter := r.URL.Query().Get("status")
	if statusFilter != "" {
		stale := s.cache.stale()
		var byStatus []*progress.Task
		for _, t := range filtered {
			st := "unknown"
			if !stale {
				st = progress.Status(t)
			}
			if st == statusFilter {
				byStatus = append(byStatus, t)
			}
		}
		filtered = byStatus
	}

	type taskView struct {
		Topic  string `json:"topic"`
		Number int    `json:"number"`
		Name   string `json:"name"`
		Level  string `json:"level"`
		Type   string `json:"type"`
		Status string `json:"status"`
		File   string `json:"file"`
	}

	out := make([]taskView, 0, len(filtered))
	stale := s.cache.stale()
	for _, t := range filtered {
		status := "unknown"
		if !stale {
			status = progress.Status(t)
		}
		out = append(out, taskView{
			Topic:  t.Topic,
			Number: t.Number,
			Name:   t.Name,
			Level:  t.Level,
			Type:   t.Type,
			Status: status,
			File:   filepath.Base(t.File),
		})
	}
	writeJSON(w, out)
}

func (s *server) handleTask(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		writeError(w, http.StatusNotFound, fmt.Errorf("task not found"))
		return
	}
	topic := parts[0]
	number, err := strconv.Atoi(parts[1])
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	switch {
	case len(parts) == 2 && r.Method == http.MethodGet:
		s.getTask(w, topic, number)
	case len(parts) == 2 && r.Method == http.MethodPut:
		s.putTask(w, r, topic, number)
	case len(parts) == 3 && parts[2] == "test" && r.Method == http.MethodPost:
		s.runTaskTest(w, r, topic, number)
	case len(parts) == 3 && parts[2] == "reset" && r.Method == http.MethodPost:
		s.resetTask(w, topic, number)
	case len(parts) == 3 && parts[2] == "solution" && r.Method == http.MethodGet:
		s.getSolution(w, topic, number)
	default:
		methodNotAllowed(w)
	}
}

func (s *server) getTask(w http.ResponseWriter, topic string, number int) {
	tasks, err := s.collectTasks(topic)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	task := progress.TaskByNumber(tasks, topic, number)
	if task == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("task not found"))
		return
	}

	filename := filepath.Base(task.File)
	content, err := s.ws.ReadFile(topic, filename)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	description, err := progress.ParseDescription(task.File)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	var hint string
	if readme, err := s.ws.ReadTopicREADME(topic); err == nil {
		hint = workspace.HintForTask(readme, number, task.Name)
	}

	taskStatus := "unknown"
	if !s.cache.stale() {
		taskStatus = progress.Status(task)
	}

	writeJSON(w, map[string]any{
		"topic":       topic,
		"number":      number,
		"name":        task.Name,
		"level":       task.Level,
		"type":        task.Type,
		"status":      taskStatus,
		"description": description,
		"hint":        hint,
		"filename":    filename,
		"content":     string(content),
	})
}

func (s *server) putTask(w http.ResponseWriter, r *http.Request, topic string, number int) {
	tasks, err := progress.CollectTasks(s.ws.Root, topic)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	task := progress.TaskByNumber(tasks, topic, number)
	if task == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("task not found"))
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req struct {
		Content string `json:"content"`
		Format  *bool  `json:"format"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	filename := filepath.Base(task.File)
	write := s.ws.WriteFile
	if req.Format != nil && !*req.Format {
		write = s.ws.WriteFileRaw
	}
	if err := write(topic, filename, []byte(req.Content)); err != nil {
		var ge *workspace.GofmtError
		if errors.As(err, &ge) {
			writeJSON(w, gofmtSaveResponse(ge))
			return
		}
		writeAPIError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, map[string]string{"status": "saved"})
}

func (s *server) getSolution(w http.ResponseWriter, topic string, number int) {
	tasks, err := s.collectTasks(topic)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	task := progress.TaskByNumber(tasks, topic, number)
	if task == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("task not found"))
		return
	}

	filename := filepath.Base(task.File)
	content, err := s.ws.ReadSolution(topic, filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeError(w, http.StatusNotFound, fmt.Errorf("solution not found"))
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, map[string]any{
		"topic":    topic,
		"number":   number,
		"filename": filename,
		"content":  string(content),
	})
}

func (s *server) resetTask(w http.ResponseWriter, topic string, number int) {
	tasks, err := progress.CollectTasks(s.ws.Root, topic)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	task := progress.TaskByNumber(tasks, topic, number)
	if task == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("task not found"))
		return
	}

	filename := filepath.Base(task.File)
	if err := s.ws.ResetFile(topic, filename); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.cache.markUnsolved(topic, number)
	if err := s.cache.save(); err != nil {
		log.Printf("cache save: %v", err)
	}

	content, err := s.ws.ReadFile(topic, filename)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, map[string]any{
		"status":  "reset",
		"content": string(content),
	})
}

func (s *server) runTaskTest(w http.ResponseWriter, r *http.Request, topic string, number int) {
	opts, err := parseTestRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	opts.Topic = topic
	opts.Run = fmt.Sprintf("Test%02d_", number)
	s.streamTests(w, opts, false)
}

func (s *server) handleTopic(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/topics/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		writeError(w, http.StatusNotFound, fmt.Errorf("topic not found"))
		return
	}
	topic := parts[0]
	action := parts[1]

	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}

	opts, err := parseTestRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	opts.Topic = topic

	switch action {
	case "test":
		s.streamTests(w, opts, false)
	case "test-race":
		opts.Race = true
		s.streamTests(w, opts, false)
	default:
		writeError(w, http.StatusNotFound, fmt.Errorf("unknown action"))
	}
}

func (s *server) handleTheory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	topic := strings.TrimPrefix(r.URL.Path, "/api/theory/")
	if topic == "" || strings.Contains(topic, "/") {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid topic"))
		return
	}

	content, err := s.ws.ReadTheory(topic)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Write(content)
}

type testRequest struct {
	Topic  string `json:"topic"`
	Number int    `json:"number"`
	Race   bool   `json:"race"`
	Reveal bool   `json:"reveal"`
}

func parseTestRequest(r *http.Request) (progress.RunOpts, error) {
	opts := progress.RunOpts{}
	if r.Body == nil {
		return opts, nil
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		return opts, err
	}
	if len(body) == 0 {
		return opts, nil
	}
	var req testRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return opts, err
	}
	opts.Topic = req.Topic
	opts.Race = req.Race
	opts.Reveal = req.Reveal
	if req.Number > 0 {
		opts.Run = fmt.Sprintf("Test%02d_", req.Number)
	}
	return opts, nil
}

func (s *server) handleProgressRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	opts := progress.RunOpts{}
	s.streamTests(w, opts, true)
}

func (s *server) handleTestStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	opts, err := parseTestRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.streamTests(w, opts, false)
}

func (s *server) streamTests(w http.ResponseWriter, opts progress.RunOpts, refreshAll bool) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("streaming not supported"))
		return
	}

	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	s.testMu.Lock()
	defer s.testMu.Unlock()

	results, err := progress.RunTestsStream(s.ws.Root, opts, func(e progress.TestEvent) {
		_ = json.NewEncoder(w).Encode(e)
		flusher.Flush()
	})
	if err != nil {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"Action": "error",
			"Output": err.Error(),
		})
		flusher.Flush()
		return
	}

	// After single-task run, merge only that task's results into the topic cache.
	if refreshAll || opts.Topic == "" {
		s.cache.replace(results)
	} else {
		s.cache.mergeTopicResults(opts.Topic, results[opts.Topic])
	}
	if err := s.cache.save(); err != nil {
		log.Printf("cache save: %v", err)
	}

	_ = json.NewEncoder(w).Encode(map[string]string{"Action": "done"})
	flusher.Flush()
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		log.Printf("encode: %v", err)
	}
}

func writeError(w http.ResponseWriter, code int, err error) {
	writeAPIError(w, code, err)
}

func gofmtSaveResponse(ge *workspace.GofmtError) map[string]any {
	payload := map[string]any{
		"status": "saved",
		"gofmt":  ge.Error(),
	}
	if ge.Line > 0 {
		payload["line"] = ge.Line
		payload["column"] = ge.Column
	}
	if ge.Detail != "" {
		payload["detail"] = ge.Detail
	}
	return payload
}

func writeAPIError(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	payload := map[string]any{"error": err.Error()}
	_ = json.NewEncoder(w).Encode(payload)
}

func methodNotAllowed(w http.ResponseWriter) {
	w.WriteHeader(http.StatusMethodNotAllowed)
}
