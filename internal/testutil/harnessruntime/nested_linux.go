//go:build linux

package harnessruntime

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessschema"
	"github.com/JochiRaider/cartulary/internal/testutil/harnesssession"
	"golang.org/x/sys/unix"
)

const nestedContextKey = "CARTULARY_HARNESS_NESTED_LIFECYCLE"
const nestedSettlementBudget = 5 * time.Minute

// The registration handshake. Each side authenticates the other from kernel
// peer credentials before it sends anything, and a nested graph is registered
// only once both have spoken:
//
//	nested graph -> scope   nestedHello      the graph accepts this scope's owner
//	scope -> nested graph   nestedRegistered the graph is registered, or
//	                        nestedCancelled  the scope was cancelled first
//	scope -> nested graph   nestedCancelled  later: cancel now
//	nested graph -> scope   nestedSettled or nestedUnsettled, once, at the end
//
// A graph that rejects the scope's owner hangs up without a hello. It has
// acquired nothing, so the scope forgets it and records no error; before the
// hello existed the scope registered every authenticated peer at once, and
// whether such a hang-up became a scope error depended on timing (G106). Only
// a registered graph that fails to settle is an error.
const (
	nestedRegistered byte = 1
	nestedCancelled  byte = 2
	nestedSettled    byte = 3
	nestedUnsettled  byte = 4
	nestedHello      byte = 5
)

// nestedContextVersion names the handshake above. Both ends are the same
// binary; a graph of another build fails closed on the version.
const nestedContextVersion = 2

// nestedHandshakeBudget bounds each step of the handshake.
const nestedHandshakeBudget = time.Second

// nestedPeerLimit bounds the graphs a scope holds, registered or still
// shaking hands.
const nestedPeerLimit = 64

// An abstract socket is private invocation authority, not retained evidence or
// a second resource owner. Kernel peer credentials and exact launch ancestry
// bind registrations; the unpredictable endpoint is never sufficient proof.
type nestedContext struct {
	Version  int                         `json:"version"`
	Endpoint string                      `json:"endpoint"`
	Owner    harnesssession.ProcessProof `json:"owner"`
}
type nestedScope struct {
	listener *net.UnixListener
	context  nestedContext
	mu       sync.Mutex
	launch   harnesssession.ProcessProof
	bound    chan struct{}
	// peers are the registered graphs. pending are authenticated peers that
	// have not said hello: they hold nothing and are no part of settlement.
	peers       map[*net.UnixConn]bool
	pending     map[*net.UnixConn]bool
	cancelled   bool
	drained     chan struct{}
	drainedOnce sync.Once
	err         error
	wg          sync.WaitGroup
}

func newNestedScope() (*nestedScope, error) {
	owner, err := harnesssession.CaptureProcess(os.Getpid())
	if err != nil {
		return nil, err
	}
	endpoint := "@cartulary-nested-" + uuid()
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: endpoint, Net: "unix"})
	if err != nil {
		return nil, err
	}
	s := &nestedScope{listener: listener, context: nestedContext{nestedContextVersion, endpoint, owner}, bound: make(chan struct{}),
		peers: map[*net.UnixConn]bool{}, pending: map[*net.UnixConn]bool{}, drained: make(chan struct{})}
	s.wg.Add(1)
	go s.accept()
	return s, nil
}
func (s *nestedScope) environment() string                    { data, _ := json.Marshal(s.context); return string(data) }
func (s *nestedScope) bind(proof harnesssession.ProcessProof) { s.launch = proof; close(s.bound) }
func peerIdentity(c *net.UnixConn) (harnesssession.ProcessProof, error) {
	raw, err := c.SyscallConn()
	if err != nil {
		return harnesssession.ProcessProof{}, err
	}
	var cred *unix.Ucred
	var credentialErr error
	err = raw.Control(func(fd uintptr) {
		cred, credentialErr = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	})
	if err != nil || credentialErr != nil || cred == nil || int(cred.Uid) != os.Getuid() {
		return harnesssession.ProcessProof{}, errors.New("invalid nested peer")
	}
	return harnesssession.CaptureProcess(int(cred.Pid))
}
func (s *nestedScope) accept() {
	defer s.wg.Done()
	for {
		c, err := s.listener.AcceptUnix()
		if err != nil {
			return
		}
		// No peer data is consumed before authentication, and rejected peers
		// never acquire graph resources.
		<-s.bound
		peer, err := peerIdentity(c)
		s.mu.Lock()
		if err != nil || !harnesssession.DescendsFrom(peer.PID, s.launch) || len(s.peers)+len(s.pending) >= nestedPeerLimit {
			s.mu.Unlock()
			c.Close()
			continue
		}
		s.pending[c] = true
		s.wg.Add(1)
		s.mu.Unlock()
		// One silent peer must not hold up the others' registration.
		go s.register(c)
	}
}

// register completes one authenticated peer's handshake and then waits for
// its settlement. Registration cannot cross cancellation: the decision and
// the answer are made under the scope's lock.
func (s *nestedScope) register(c *net.UnixConn) {
	defer s.wg.Done()
	defer c.Close()
	var hello [1]byte
	c.SetReadDeadline(time.Now().Add(nestedHandshakeBudget))
	_, err := io.ReadFull(c, hello[:])
	s.mu.Lock()
	delete(s.pending, c)
	if err != nil || hello[0] != nestedHello {
		// The peer left, or never spoke, before it was registered: it holds
		// nothing of this scope and its departure is not a failure.
		s.mu.Unlock()
		return
	}
	c.SetReadDeadline(time.Time{})
	c.SetWriteDeadline(time.Now().Add(nestedHandshakeBudget))
	if s.cancelled {
		_, _ = c.Write([]byte{nestedCancelled})
		s.mu.Unlock()
		return
	}
	if _, err := c.Write([]byte{nestedRegistered}); err != nil {
		// The answer never reached the graph, so it never started.
		s.mu.Unlock()
		return
	}
	s.peers[c] = true
	s.mu.Unlock()
	var done [1]byte
	_, err = io.ReadFull(c, done[:])
	s.mu.Lock()
	if err != nil || done[0] != nestedSettled {
		s.err = errors.New("nested graph did not acknowledge settlement")
	}
	delete(s.peers, c)
	s.drainLocked()
	s.mu.Unlock()
}
func (s *nestedScope) drainLocked() {
	if s.cancelled && len(s.peers) == 0 {
		s.drainedOnce.Do(func() { close(s.drained) })
	}
}
func (s *nestedScope) cancel() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.cancelled {
		s.cancelled = true
		deadline := time.Now().Add(time.Second)
		for c := range s.peers {
			c.SetWriteDeadline(deadline)
			// A concurrent completed child may already have closed its write
			// side. Its acknowledgement reader determines settlement, not EPIPE.
			_, _ = c.Write([]byte{nestedCancelled})
		}
		s.drainLocked()
	}
	return s.drained
}
func (s *nestedScope) close() error {
	s.listener.Close()
	// Unblock accept even when spawning or capturing the launch failed.
	select {
	case <-s.bound:
	default:
		s.bind(harnesssession.ProcessProof{})
	}
	s.mu.Lock()
	for _, connections := range []map[*net.UnixConn]bool{s.peers, s.pending} {
		for c := range connections {
			c.Close()
		}
	}
	s.mu.Unlock()
	s.wg.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

// Registration happens before Prepare and any resource acquisition. The parent
// observes settlement only after Run's finalizers and terminal scan return.
// The inherited channel is consumed here; each launched unit gets a new scope.
func joinNested(ctx context.Context, value string) (context.Context, func(bool), error) {
	if value == "" {
		return ctx, func(bool) {}, nil
	}
	if len(value) > 4096 {
		return nil, nil, errors.New("invalid nested context")
	}
	if _, err := harnessschema.Decode([]byte(value)); err != nil {
		return nil, nil, errors.New("invalid nested context")
	}
	var binding nestedContext
	d := json.NewDecoder(strings.NewReader(value))
	d.DisallowUnknownFields()
	if err := d.Decode(&binding); err != nil || binding.Version != nestedContextVersion || !strings.HasPrefix(binding.Endpoint, "@cartulary-nested-") {
		return nil, nil, errors.New("invalid nested context")
	}
	if d.Decode(new(any)) != io.EOF {
		return nil, nil, errors.New("invalid nested context")
	}
	dialer := net.Dialer{Timeout: time.Second}
	connection, err := dialer.DialContext(ctx, "unix", binding.Endpoint)
	if err != nil {
		return nil, nil, err
	}
	c := connection.(*net.UnixConn)
	peer, err := peerIdentity(c)
	if err != nil || peer != binding.Owner {
		// Hanging up without a hello leaves nothing registered with the
		// scope that answered.
		c.Close()
		return nil, nil, errors.New("foreign nested owner")
	}
	c.SetWriteDeadline(time.Now().Add(nestedHandshakeBudget))
	if _, err = c.Write([]byte{nestedHello}); err != nil {
		c.Close()
		return nil, nil, errors.New("nested registration failed")
	}
	// The scope answers once it has authenticated this process, which it
	// does only after its launch is bound.
	c.SetReadDeadline(time.Now().Add(2 * nestedHandshakeBudget))
	var ack [1]byte
	if _, err = io.ReadFull(c, ack[:]); err != nil || (ack[0] != nestedRegistered && ack[0] != nestedCancelled) {
		c.Close()
		return nil, nil, errors.New("nested registration failed")
	}
	if ack[0] == nestedCancelled {
		c.Close()
		return nil, nil, context.Canceled
	}
	c.SetReadDeadline(time.Time{})
	child, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); var signal [1]byte; _, _ = io.ReadFull(c, signal[:]); cancel() }()
	return child, func(clean bool) {
		c.SetWriteDeadline(time.Now().Add(nestedHandshakeBudget))
		ack := nestedSettled
		if !clean {
			ack = nestedUnsettled
		}
		_, _ = c.Write([]byte{ack})
		c.Close()
		<-done
		cancel()
	}, nil
}
