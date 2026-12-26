package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/fstest"
	"time"
)

type safeBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (b *safeBuffer) Write(content []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.buffer.Write(content)
}

func (b *safeBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.buffer.String()
}

func TestMain(m *testing.M) {
	kind, port, isFake := strings.Cut(strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe"), "-")
	if !isFake {
		os.Exit(m.Run())
	}
	os.Exit(fakeProgram(kind, port))
}

func fakeProgram(kind string, port string) int {
	record := func(text string) {
		file, err := os.OpenFile(filepath.Join(filepath.Dir(os.Args[0]), "record"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err == nil {
			_, _ = fmt.Fprintf(file, "%s %s %s\n", kind, port, text)
			_ = file.Close()
		}
	}
	record("started" + strings.Join(os.Args[1:], " "))
	switch kind {
	case "fine":
		time.Sleep(200 * time.Millisecond)
		record("finished")
		return 0
	case "refuse":
		fmt.Println("something is missing")
		return 1
	case "crash":
		return 3
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, os.Interrupt)
	listener, err := net.Listen("tcp4", "127.0.0.1:"+port)
	if err != nil {
		return 4
	}
	defer func() { _ = listener.Close() }()
	if kind == "stubborn" {
		<-signals
		record("asked to stop")
		time.Sleep(time.Hour)
	}
	if kind == "crashonce" {
		if content, _ := os.ReadFile(filepath.Join(filepath.Dir(os.Args[0]), "record")); strings.Count(string(content), "crashonce "+port+" started") == 1 {
			time.Sleep(300 * time.Millisecond)
			return 5
		}
	}
	<-signals
	record("stopped")
	return 0
}

func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	return listener.Addr().(*net.TCPAddr).Port
}

func newTestLauncher(t *testing.T, checks []string, kinds ...string) (*launcher, *safeBuffer) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	output, files := &safeBuffer{}, fstest.MapFS{}
	l := &launcher{programs: files, directory: t.TempDir(), lockPort: freePort(t), restartDelay: 20 * time.Millisecond, stopTimeout: 5 * time.Second, output: output, checks: checks}
	for _, name := range checks {
		files[l.fileName(name)] = &fstest.MapFile{Data: content}
	}
	for _, kind := range kinds {
		port := freePort(t)
		name := kind + "-" + strconv.Itoa(port)
		files[l.fileName(name)] = &fstest.MapFile{Data: content}
		l.services = append(l.services, Service{Name: name, Port: port})
	}
	return l, output
}

func records(l *launcher) string {
	content, _ := os.ReadFile(filepath.Join(l.directory, "programs", "record"))
	return string(content)
}

func waitFor(t *testing.T, what string, isTrue func() bool) {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if isTrue() {
			return
		}
	}
	t.Fatalf("%s never happened", what)
}

func startInBackground(l *launcher) (stop func() error) {
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() { result <- l.start(ctx) }()
	return func() error {
		cancel()
		return <-result
	}
}

func TestStartsInOrderAndStopsInReverse(t *testing.T) {
	t.Parallel()
	l, output := newTestLauncher(t, []string{"fine-1", "fine-2"}, "serve", "serve")
	stop := startInBackground(l)
	waitFor(t, "running", func() bool { return strings.Contains(output.String(), "is running") })
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	first, second := strings.Replace(l.services[0].Name, "-", " ", 1), strings.Replace(l.services[1].Name, "-", " ", 1)
	want := []string{"fine 1 started", "fine 1 finished", "fine 2 started", "fine 2 finished", first + " started", second + " started"}
	if stopping := strings.Contains(records(l), "stopped"); stopping {
		want = append(want, second+" stopped", first+" stopped")
	}
	if got := strings.TrimSpace(records(l)); got != strings.Join(want, "\n") {
		t.Errorf("got\n%s", got)
	}
	for _, service := range l.services {
		if listener, err := l.listen(service.Port); err != nil {
			t.Errorf("%s still runs", service.Name)
		} else {
			_ = listener.Close()
		}
	}
}

func TestNothingStartsAfterAFailedCheck(t *testing.T) {
	t.Parallel()
	l, output := newTestLauncher(t, []string{"refuse-1", "fine-2"}, "serve")
	if err := l.start(t.Context()); err == nil || !strings.Contains(output.String(), "something is missing") || records(l) != "refuse 1 started\n" {
		t.Errorf("got %v, %q and %q", err, output, records(l))
	}
}

func TestCrashedServiceComesBack(t *testing.T) {
	t.Parallel()
	l, output := newTestLauncher(t, nil, "crashonce")
	stop := startInBackground(l)
	waitFor(t, "a second start", func() bool { return strings.Count(records(l), "started") == 2 })
	waitFor(t, "running again", func() bool {
		connection, err := net.Dial("tcp4", fmt.Sprintf("127.0.0.1:%d", l.services[0].Port))
		if err == nil {
			_ = connection.Close()
		}
		return err == nil
	})
	if err := stop(); err != nil || !strings.Contains(output.String(), "is running") {
		t.Errorf("got %v and %q", err, output)
	}
	if content, _ := os.ReadFile(filepath.Join(l.logDirectory(), "agenticIntelligence.log")); !strings.Contains(string(content), "stopped by itself") {
		t.Errorf("got log %q", content)
	}
}

func TestEndlessCrashesStopEverything(t *testing.T) {
	t.Parallel()
	l, _ := newTestLauncher(t, nil, "serve", "crash")
	err := l.start(t.Context())
	if err == nil || !strings.Contains(err.Error(), l.logDirectory()) || strings.Count(records(l), "crash") != maxQuickCrashes {
		t.Errorf("got %v and %q", err, records(l))
	}
	if listener, err := l.listen(l.services[0].Port); err != nil {
		t.Error("the other service still runs")
	} else {
		_ = listener.Close()
	}
}

func TestStubbornServiceIsKilled(t *testing.T) {
	t.Parallel()
	l, output := newTestLauncher(t, nil, "stubborn")
	l.stopTimeout = 300 * time.Millisecond
	stop := startInBackground(l)
	waitFor(t, "running", func() bool { return strings.Contains(output.String(), "is running") })
	if err := stop(); err != nil {
		t.Error(err)
	}
	if listener, err := l.listen(l.services[0].Port); err != nil {
		t.Error("it still runs")
	} else {
		_ = listener.Close()
	}
}

func TestStartingTwice(t *testing.T) {
	t.Parallel()
	l, output := newTestLauncher(t, []string{"fine-1"}, "serve")
	stop := startInBackground(l)
	waitFor(t, "running", func() bool { return strings.Contains(output.String(), "is running") })
	before := records(l)
	if err := l.start(t.Context()); err == nil || !strings.Contains(err.Error(), "already running") || records(l) != before {
		t.Errorf("got %v", err)
	}
	if err := stop(); err != nil {
		t.Error(err)
	}
}

func TestUsedPort(t *testing.T) {
	t.Parallel()
	l, _ := newTestLauncher(t, []string{"fine-1"}, "serve")
	listener, err := l.listen(l.services[0].Port)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	if err := l.start(t.Context()); err == nil || !strings.Contains(err.Error(), "used by another program") || records(l) != "" {
		t.Errorf("got %v and %q", err, records(l))
	}
}

func TestInstall(t *testing.T) {
	t.Parallel()
	l := &launcher{directory: t.TempDir()}
	l.programs = fstest.MapFS{l.fileName("a"): {Data: []byte("new")}}
	if err := l.install("missing"); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Errorf("got %v", err)
	}
	if err := l.install("a"); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(l.path("a"))
	if err != nil {
		t.Fatal(err)
	}
	if err := l.install("a"); err != nil {
		t.Fatal(err)
	}
	if after, err := os.Stat(l.path("a")); err != nil || !os.SameFile(before, after) {
		t.Errorf("an unchanged program was written again: %v", err)
	}
	block := strings.Repeat("x", 64<<10)
	for _, contents := range [][2]string{{"new", "old"}, {"new", ""}, {"new", "newer"}, {"newer", "new"}, {block, block + "y"}, {block + "y", block}, {block + block + "a", block + block + "b"}, {block, block}} {
		l.programs = fstest.MapFS{l.fileName("a"): {Data: []byte(contents[0])}}
		if err := os.WriteFile(l.path("a"), []byte(contents[1]), 0o600); err != nil {
			t.Fatal(err)
		}
		if isInstalled, err := l.isInstalled("a"); err != nil || isInstalled != (contents[0] == contents[1]) {
			t.Errorf("%d and %d bytes: got %t and %v", len(contents[0]), len(contents[1]), isInstalled, err)
		}
		if err := l.install("a"); err != nil {
			t.Fatal(err)
		}
		if content, err := os.ReadFile(l.path("a")); err != nil || string(content) != contents[0] {
			t.Errorf("got %d bytes and %v, want %d", len(content), err, len(contents[0]))
		}
	}
	if files, _ := os.ReadDir(filepath.Dir(l.path("a"))); len(files) != 1 {
		t.Errorf("got %d files", len(files))
	}
}

func TestUnknownCommand(t *testing.T) {
	t.Parallel()
	if err := run(t.Context(), []string{"delete"}); err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("got %v", err)
	}
}
