package clientpool

import (
	"io"
	"sync"
)

type Pool[Spec comparable, Client io.Closer] struct {
	mutex   sync.Mutex
	open    func(Spec) (Client, error)
	clients map[string]pooledClient[Spec, Client]
}

type pooledClient[Spec comparable, Client io.Closer] struct {
	spec   Spec
	client Client
}

func New[Spec comparable, Client io.Closer](open func(Spec) (Client, error)) *Pool[Spec, Client] {
	return &Pool[Spec, Client]{open: open, clients: map[string]pooledClient[Spec, Client]{}}
}

func (p *Pool[Spec, Client]) Get(computeProviderID string, spec Spec) (Client, error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	current, found := p.clients[computeProviderID]
	if found && current.spec == spec {
		return current.client, nil
	}
	client, err := p.open(spec)
	if err != nil {
		var none Client
		return none, err
	}
	if found {
		_ = current.client.Close()
	}
	p.clients[computeProviderID] = pooledClient[Spec, Client]{spec: spec, client: client}
	return client, nil
}
