package https

import (
	"crypto/tls"
	"fmt"
	"minus_screen_report/pkg/lib/app"
	"minus_screen_report/pkg/lib/log"
	"net"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	certLoader CertLoader
	server     *http.Server
}

func NewHttpsServer(loader CertLoader) *Server {
	s := &Server{certLoader: loader}
	s.server = &http.Server{
		TLSConfig: &tls.Config{GetCertificate: loader.GetCertificate},
	}
	return s
}

func (s *Server) Server() *http.Server { return s.server }

func (s *Server) loadCert() error {
	if err := s.certLoader.Load(); err != nil {
		return err
	}
	app.Async(func() {
		for {
			time.Sleep(s.certLoader.Interval())
			if err := s.certLoader.Load(); err != nil {
				log.Err(err)
			}
		}
	})
	return nil
}

func (s *Server) ListenAndServeTLS(addr string) error {
	if err := s.loadCert(); err != nil {
		return err
	}
	s.server.Addr = addr
	return s.server.ListenAndServeTLS("", "")
}

func (s *Server) ServeTLS(l net.Listener) error {
	if err := s.loadCert(); err != nil {
		return err
	}
	return s.server.ServeTLS(l, "", "")
}

func ListenAndServeTLS(addr string, certFile string, keyFile string) error {
	return NewHttpsServer(&fileCertLoader{certFile: certFile, keyFile: keyFile}).ListenAndServeTLS(addr)
}

func ServeTLS(l net.Listener, certFile string, keyFile string) error {
	return NewHttpsServer(&fileCertLoader{certFile: certFile, keyFile: keyFile}).ServeTLS(l)
}

//

type CertLoader interface {
	Load() error
	Interval() time.Duration
	GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error)
}

//

type fileCertLoader struct {
	certFile string
	keyFile  string
	tlsCert  *tls.Certificate
}

func NewFileCertLoader(certFile, keyFile string) CertLoader {
	return &fileCertLoader{certFile: certFile, keyFile: keyFile}
}

func (l *fileCertLoader) Load() error {
	cert, err := tls.LoadX509KeyPair(l.certFile, l.keyFile)
	if err != nil {
		return err
	}
	l.tlsCert = &cert
	return nil
}

func (l *fileCertLoader) Interval() time.Duration {
	return time.Minute
}

func (l *fileCertLoader) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return l.tlsCert, nil
}

//

type domainsCertLoader struct {
	domains map[string]*domainCert
}

func NewDomainsCertLoader(domains []*DomainCert) CertLoader {
	l := &domainsCertLoader{domains: map[string]*domainCert{}}
	for _, d := range domains {
		l.domains[d.Domain] = &domainCert{domain: d.Domain, certFile: d.CertFile, keyFile: d.KeyFile}
	}
	return l
}

type DomainCert struct {
	Domain   string
	CertFile string
	KeyFile  string
}

type domainCert struct {
	domain   string
	certFile string
	keyFile  string
	tlsCert  *tls.Certificate
}

func (l *domainsCertLoader) Load() error {
	for _, domain := range l.domains {
		if err := domain.load(); err != nil {
			log.Err(domain.domain, err)
		}
	}
	return nil
}

func (d *domainCert) load() error {
	cert, err := tls.LoadX509KeyPair(d.certFile, d.keyFile)
	if err != nil {
		return err
	}
	d.tlsCert = &cert
	return nil
}

func (l *domainsCertLoader) GetCertificate(info *tls.ClientHelloInfo) (*tls.Certificate, error) {
	domain := info.ServerName
	for strings.Contains(domain, ".") {
		if d := l.domains[domain]; d != nil {
			return d.tlsCert, nil
		}
		domain = domain[strings.Index(domain, ".")+1:]
	}
	return nil, fmt.Errorf("no certificate for domain %s", info.ServerName)
}

func (l *domainsCertLoader) Interval() time.Duration {
	return time.Minute
}
