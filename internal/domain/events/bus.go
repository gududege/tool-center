package events

// Handler is an event handler
type Handler func(event DomainEvent)

// Bus is the event bus interface
type Bus interface {
	Publish(event DomainEvent)
	Subscribe(topic string, handler Handler) func()
	PublishAsync(event DomainEvent)
}
