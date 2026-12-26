package main

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"time"
)

//go:embed binaries/*
var programs embed.FS

const (
	website         = "http://127.0.0.1:12837"
	lockPort        = 12838
	startTimeout    = time.Minute
	stopTimeout     = 10 * time.Second
	healthyAfter    = time.Minute
	restartDelay    = time.Second
	maxQuickCrashes = 5
	maxLogBytes     = 10 << 20
)

type Service struct {
	Name string
	Port int
}

type launcher struct {
	programs     fs.FS
	directory    string
	checks       []string
	services     []Service
	lockPort     int
	restartDelay time.Duration
	stopTimeout  time.Duration
	output       io.Writer
}

type runningService struct {
	Service
	mutex   sync.Mutex
	process *os.Process
	stop    chan struct{}
	stopped chan struct{}
}

func main() {
	signals := []os.Signal{os.Interrupt, syscall.SIGTERM}
	if !signal.Ignored(syscall.SIGHUP) {
		signals = append(signals, syscall.SIGHUP)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), signals...)
	err := run(ctx, os.Args[1:])
	cancel()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "agenticIntelligence: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, arguments []string) error {
	homeDirectory, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find home directory: %w", err)
	}
	binaries, err := fs.Sub(programs, "binaries")
	if err != nil {
		return err
	}
	l := &launcher{
		programs:  binaries,
		directory: filepath.Join(homeDirectory, "agenticIntelligence"),
		checks:    []string{"preRequisites", "hookRegistration"},
		services: []Service{
			{"externalFacingServer", 12834},
			{"analysisWing", 12835},
			{"intelligenceWing", 12836},
			{"uiLayer", 12837},
		},
		lockPort:     lockPort,
		restartDelay: restartDelay,
		stopTimeout:  stopTimeout,
		output:       os.Stdout,
	}
	switch {
	case len(arguments) == 0:
		return l.start(ctx)
	case len(arguments) == 1 && arguments[0] == "remove":
		return l.remove(ctx)
	}
	return fmt.Errorf("unknown command %q: run it without a command to start, or with \"remove\" to take the hooks out of your AI agent", arguments[0])
}

func (l *launcher) start(ctx context.Context) error {
	lock, err := l.listen(l.lockPort)
	if err != nil {
		return fmt.Errorf("it is already running, open %s", website)
	}
	defer func() { _ = lock.Close() }()
	for _, service := range l.services {
		listener, err := l.listen(service.Port)
		if err != nil {
			return fmt.Errorf("port %d is used by another program. Close that program and try again", service.Port)
		}
		_ = listener.Close()
	}

	names := slices.Clone(l.checks)
	for _, service := range l.services {
		names = append(names, service.Name)
	}
	for _, name := range names {
		if err := l.install(name); err != nil {
			return err
		}
	}
	for _, name := range l.checks {
		if err := l.runOnce(ctx, name); err != nil {
			return err
		}
	}

	failures := make(chan error, len(l.services))
	running := make([]*runningService, 0, len(l.services))
	defer func() { l.stopAll(running) }()
	for _, service := range l.services {
		started := &runningService{Service: service, stop: make(chan struct{}), stopped: make(chan struct{})}
		running = append(running, started)
		go l.supervise(started, failures)
		if err := l.waitUntilReady(ctx, service, failures); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
	}

	l.print("agenticIntelligence is running. Open %s", website)
	l.print("Press Ctrl+C to stop it.")
	select {
	case <-ctx.Done():
		l.print("Stopping...")
		return nil
	case err := <-failures:
		return err
	}
}

func (l *launcher) remove(ctx context.Context) error {
	if err := l.install("hookRegistration"); err != nil {
		return err
	}
	return l.runOnce(ctx, "hookRegistration", "remove")
}

func (l *launcher) listen(port int) (net.Listener, error) {
	return net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
}

func (l *launcher) fileName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func (l *launcher) path(name string) string {
	return filepath.Join(l.directory, "programs", l.fileName(name))
}

func (l *launcher) install(name string) error {
	path := l.path(name)
	isInstalled, err := l.isInstalled(name)
	if err != nil {
		return fmt.Errorf("this build is incomplete, build it again: %w", err)
	}
	if isInstalled {
		return os.Chmod(path, 0o700)
	}
	program, err := l.programs.Open(l.fileName(name))
	if err != nil {
		return fmt.Errorf("this build is incomplete, build it again: %w", err)
	}
	defer func() { _ = program.Close() }()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create the programs folder: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), name+".*.tmp")
	if err != nil {
		return fmt.Errorf("install a program: %w", err)
	}
	defer func() { _ = os.Remove(temporary.Name()) }()
	_, writeErr := io.Copy(temporary, program)
	if err := errors.Join(writeErr, temporary.Close()); err != nil {
		return fmt.Errorf("install a program: %w", err)
	}
	if err := os.Chmod(temporary.Name(), 0o700); err != nil {
		return fmt.Errorf("install a program: %w", err)
	}
	if err := os.Rename(temporary.Name(), path); err != nil {
		return fmt.Errorf("install a program: %w", err)
	}
	return nil
}

func (l *launcher) isInstalled(name string) (bool, error) {
	program, err := l.programs.Open(l.fileName(name))
	if err != nil {
		return false, err
	}
	defer func() { _ = program.Close() }()
	installed, err := os.Open(l.path(name))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer func() { _ = installed.Close() }()

	wanted, found := make([]byte, 64<<10), make([]byte, 64<<10)
	for {
		wantedLength, wantedErr := io.ReadFull(program, wanted)
		foundLength, foundErr := io.ReadFull(installed, found)
		if !bytes.Equal(wanted[:wantedLength], found[:foundLength]) {
			return false, nil
		}
		if wantedErr != nil || foundErr != nil {
			return wantedErr != nil && foundErr != nil, nil
		}
	}
}

func (l *launcher) runOnce(ctx context.Context, name string, arguments ...string) error {
	command := exec.CommandContext(ctx, l.path(name), arguments...)
	command.Stdout, command.Stderr = l.output, l.output
	if err := command.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return fmt.Errorf("it was not started, see the message above")
		}
		return fmt.Errorf("run %s: %w", name, err)
	}
	return nil
}

func (l *launcher) supervise(service *runningService, failures chan<- error) {
	defer close(service.stopped)
	for quickCrashes := 0; ; {
		started := time.Now()
		err := l.runService(service)
		if time.Since(started) > healthyAfter {
			quickCrashes = 0
		}
		quickCrashes++
		select {
		case <-service.stop:
			return
		case <-time.After(l.restartDelay * time.Duration(quickCrashes)):
		}
		l.log("%s stopped by itself (%v), attempt %d of %d", service.Name, err, quickCrashes, maxQuickCrashes)
		if quickCrashes >= maxQuickCrashes {
			failures <- fmt.Errorf("a part of it keeps failing, so everything was stopped. The details are in %s", l.logDirectory())
			return
		}
	}
}

func (l *launcher) runService(service *runningService) error {
	output, err := l.openLog(service.Name)
	if err != nil {
		return err
	}
	defer func() { _ = output.Close() }()
	command := exec.Command(l.path(service.Name))
	command.Stdout, command.Stderr = output, output

	service.mutex.Lock()
	select {
	case <-service.stop:
		service.mutex.Unlock()
		return nil
	default:
	}
	err = command.Start()
	service.process = command.Process
	service.mutex.Unlock()
	if err != nil {
		return err
	}
	return command.Wait()
}

func (l *launcher) waitUntilReady(ctx context.Context, service Service, failures <-chan error) error {
	timeout := time.After(startTimeout)
	for {
		connection, err := net.DialTimeout("tcp4", fmt.Sprintf("127.0.0.1:%d", service.Port), time.Second)
		if err == nil {
			return connection.Close()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-failures:
			return err
		case <-timeout:
			return fmt.Errorf("a part of it did not start in time. The details are in %s", l.logDirectory())
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func (l *launcher) stopAll(services []*runningService) {
	for _, service := range services {
		close(service.stop)
	}
	for _, service := range slices.Backward(services) {
		service.mutex.Lock()
		process := service.process
		service.mutex.Unlock()
		if process != nil {
			_ = process.Signal(syscall.SIGTERM)
		}
		select {
		case <-service.stopped:
		case <-time.After(l.stopTimeout):
			if process != nil {
				_ = process.Kill()
			}
			<-service.stopped
		}
	}
}

func (l *launcher) logDirectory() string {
	return filepath.Join(l.directory, "logs")
}

func (l *launcher) openLog(name string) (*os.File, error) {
	path := filepath.Join(l.logDirectory(), name+".log")
	if err := os.MkdirAll(l.logDirectory(), 0o700); err != nil {
		return nil, fmt.Errorf("create the logs folder: %w", err)
	}
	if info, err := os.Stat(path); err == nil && info.Size() > maxLogBytes {
		if err := os.Rename(path, path+".old"); err != nil {
			return nil, fmt.Errorf("move the old log: %w", err)
		}
	}
	return os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
}

func (l *launcher) log(format string, arguments ...any) {
	file, err := l.openLog("agenticIntelligence")
	if err != nil {
		return
	}
	defer func() { _ = file.Close() }()
	log.New(file, "", log.LstdFlags).Printf(format, arguments...)
}

func (l *launcher) print(format string, arguments ...any) {
	_, _ = fmt.Fprintf(l.output, format+"\n", arguments...)
}
