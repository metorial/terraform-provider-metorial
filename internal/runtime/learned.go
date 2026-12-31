package runtime

import (
	"strings"
	"sync"

	"github.com/metorial/terraform-provider-metorial/internal/client"
)

// Shared is what the provider gives to its resources and data sources. Terraform configures the
// provider once for the plan and once more for the apply.
type Shared struct {
	client  *client.Client
	learned learned
}

func NewShared(client *client.Client) *Shared { return &Shared{client: client} }

// learned has the texts that weren't known during plan and that this run of Terraform found out.
type learned struct {
	mutex sync.Mutex
	texts map[string]bool
}

// shortestPart: shorter texts are only compared as a whole, because they are in everything.
const shortestPart = 8

func (l *learned) add(planned, result any) {
	planned, result = unwrap(planned), unwrap(result)
	switch planned := planned.(type) {
	case unknown:
		l.addAll(result)
	case object:
		for name, value := range planned {
			l.add(value, asObject(result)[name])
		}
	case []any:
		others := asList(result)
		for i, value := range planned {
			if i < len(others) {
				l.add(value, others[i])
			}
		}
	}
}

func (l *learned) addAll(value any) {
	switch value := unwrap(value).(type) {
	case string:
		if value == "" {
			return
		}
		l.mutex.Lock()
		defer l.mutex.Unlock()
		if l.texts == nil {
			l.texts = map[string]bool{}
		}
		l.texts[value] = true
	case object:
		for _, field := range value {
			l.addAll(field)
		}
	case []any:
		for _, element := range value {
			l.addAll(element)
		}
	}
}

// has says that something in the value was only found out in this run.
func (l *learned) has(value any) bool {
	switch value := unwrap(value).(type) {
	case string:
		l.mutex.Lock()
		defer l.mutex.Unlock()
		if l.texts[value] {
			return true
		}
		for text := range l.texts {
			if len(text) >= shortestPart && strings.Contains(value, text) {
				return true
			}
		}
	case object:
		for name, field := range value {
			if l.has(name) || l.has(field) {
				return true
			}
		}
	case []any:
		for _, element := range value {
			if l.has(element) {
				return true
			}
		}
	}
	return false
}
