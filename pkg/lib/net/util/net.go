package util

import (
	"errors"
	"minus_screen_report/pkg/lib/app"
	"minus_screen_report/pkg/lib/config"
	"minus_screen_report/pkg/lib/log"
	"minus_screen_report/pkg/lib/util/rand"
	"net"
	"strconv"
	"sync"
)

func ListenRandom(from, to int) (net.Listener, int, error) {
	return ListenHostRandom("", from, to)
}

func ListenHostRandom(host string, from, to int) (net.Listener, int, error) {
	if from > to {
		from, to = to, from
	}
	r := rand.In(from, to)
	for p := r; p <= to; p++ {
		l, e := net.Listen("tcp", host+":"+strconv.Itoa(p))
		if e == nil {
			return l, p, nil
		}
	}
	for p := r - 1; p >= from; p-- {
		l, e := net.Listen("tcp", host+":"+strconv.Itoa(p))
		if e == nil {
			return l, p, nil
		}
	}
	return nil, 0, errors.New("no valid port")
}

//

type PortsListener struct {
	ports  *[]int
	config string
	m      map[int]net.Listener
	l      sync.Mutex
	h      func(conn net.Conn)
	once   sync.Once
}

func ListenPorts(ports ...int) *PortsListener {
	return &PortsListener{
		ports: &ports,
		m:     map[int]net.Listener{},
	}
}

func ListenPortsFromConfig(key string, ports ...int) *PortsListener {
	return &PortsListener{
		ports:  config.Ints(key, ports, ""),
		config: key,
		m:      map[int]net.Listener{},
	}
}

func (pl *PortsListener) Handle(h func(conn net.Conn)) {
	pl.once.Do(func() {
		pl.h = h
		pl.listenPorts()
		if pl.config != "" {
			config.OnReload(pl.listenPorts)
		}
	})
}

func (pl *PortsListener) listenPorts() {
	pl.l.Lock()
	defer pl.l.Unlock()
	pm := map[int]bool{}
	for _, port := range *pl.ports {
		if pm[port] {
			continue
		}
		pm[port] = true
		if _, ok := pl.m[port]; ok {
			continue
		}
		l, err := pl.listenPort(port)
		if err != nil {
			log.Err(err)
			continue
		}
		pl.m[port] = l
		// log.Info("open port", port)
	}
	for port, l := range pl.m {
		if !pm[port] {
			delete(pl.m, port)
			l.Close()
			// log.Info("close port", port)
		}
	}
}

func (pl *PortsListener) listenPort(port int) (net.Listener, error) {
	l, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		return nil, err
	}
	app.Async(func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				log.Err(err)
				return
			}
			pl.h(conn)
		}
	})
	return l, nil
}
