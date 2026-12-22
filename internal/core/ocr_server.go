package core

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"
)

// OCRIdleTimeout is how long the recognition server stays up unused, so its
// memory goes back to the translation model.
const OCRIdleTimeout = 5 * time.Minute

// OCRServer runs the text recognition model beside the translation engine:
// started by the first image and stopped once idle.
type OCRServer struct {
	logPath string
	idle    time.Duration

	mu     sync.Mutex
	launch *ocrLaunch
	users  int
	timer  *time.Timer
	closed bool
}

// ocrLaunch is one server process. Its supervisor is not reused: every state
// it publishes belongs to this process.
type ocrLaunch struct {
	config     LaunchConfig // Port is the port actually bound
	supervisor *Supervisor
	settled    chan struct{} // closed once ready or failed

	mu     sync.Mutex
	failed error
}

// NewOCRServer prepares a server that logs to logPath; nothing starts yet.
func NewOCRServer(logPath string, idle time.Duration) *OCRServer {
	return &OCRServer{logPath: logPath, idle: idle}
}

// Acquire returns the endpoint of a ready server, starting it when needed.
// The caller calls release when its request is done.
func (s *OCRServer) Acquire(ctx context.Context, config LaunchConfig) (endpoint Endpoint, release func(), err error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return Endpoint{}, nil, errors.New("앱을 종료하는 중입니다.")
	}
	launch := s.launch
	if launch != nil {
		config.Port = launch.config.Port
		if launch.err() != nil || launch.config != config {
			launch.supervisor.Shutdown()
			launch = nil
		}
	}
	if launch == nil {
		if config.Port, err = freeLoopbackPort(); err != nil {
			s.launch = nil
			s.mu.Unlock()
			return Endpoint{}, nil, err
		}
		launch = startOCRLaunch(config, s.logPath)
		s.launch = launch
	}
	s.users++
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	s.mu.Unlock()

	var once sync.Once
	release = func() { once.Do(s.release) }
	select {
	case <-launch.settled:
	case <-ctx.Done():
		release()
		return Endpoint{}, nil, ctx.Err()
	}
	if err := launch.err(); err != nil {
		release()
		return Endpoint{}, nil, err
	}
	return config.Endpoint(), release, nil
}

func (s *OCRServer) release() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users--
	if s.users > 0 || s.closed {
		return
	}
	s.timer = time.AfterFunc(s.idle, s.stopIdle)
}

func (s *OCRServer) stopIdle() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.users == 0 {
		s.stopLocked()
	}
}

func (s *OCRServer) stopLocked() {
	if s.launch != nil {
		s.launch.supervisor.Shutdown()
		s.launch = nil
	}
}

// Shutdown stops the server for good and waits for its process to exit.
func (s *OCRServer) Shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	if s.timer != nil {
		s.timer.Stop()
	}
	s.stopLocked()
}

func startOCRLaunch(config LaunchConfig, logPath string) *ocrLaunch {
	launch := &ocrLaunch{config: config, supervisor: SpawnSupervisor(logPath), settled: make(chan struct{})}
	go launch.watch()
	launch.supervisor.Start(config)
	return launch
}

// watch drains the events, which the supervisor drops when nobody reads.
func (l *ocrLaunch) watch() {
	var once sync.Once
	settle := func() { once.Do(func() { close(l.settled) }) }
	for {
		select {
		case event := <-l.supervisor.Events():
			if event.State == nil {
				continue
			}
			switch event.State.Kind {
			case EngineReady:
				settle()
			case EngineFailed:
				l.fail(errors.New(event.State.Detail))
				settle()
			}
		case <-l.supervisor.done:
			l.fail(errors.New("글자 인식 모델이 중지되었습니다."))
			settle()
			return
		}
	}
}

func (l *ocrLaunch) fail(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.failed == nil {
		l.failed = err
	}
}

func (l *ocrLaunch) err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.failed
}

func freeLoopbackPort() (int, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}
