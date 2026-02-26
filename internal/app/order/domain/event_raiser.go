package domain

type EventRaiser interface {
	Raise(event DomainEvent)
	Events() []DomainEvent
}

type eventRaiser struct {
	events []DomainEvent
}

func NewEventRaiser() EventRaiser {
	return &eventRaiser{events: make([]DomainEvent, 0, 4)}
}

func (e *eventRaiser) Raise(event DomainEvent) {
	if event == nil {
		return
	}
	e.events = append(e.events, event)
}

func (e *eventRaiser) Events() []DomainEvent {
	if e == nil {
		return nil
	}
	return e.events
}
